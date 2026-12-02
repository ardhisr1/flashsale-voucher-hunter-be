//go:build integration

package integration_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"goproject/application/usecase/catalog"
	"goproject/application/usecase/claim"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/infrastructure/repository/catalogrepo"
	"goproject/infrastructure/repository/claimrepo"
	"goproject/pkg/vouchercode"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE")
	if dsn == "" {
		t.Skip("DATABASE env var not set; skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to connect pgxpool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestBE1CatalogFiltersAndDetailIntegration(t *testing.T) {
	pool := openIntegrationPool(t)
	uc := catalog.UseCase{
		CatalogRepository: catalogrepo.CatalogRepositoryPGSQL{Pool: pool},
	}

	// Prefix category match: RETAIL -> RETAIL_FOOTWEAR (C-1004)
	resCat, err := uc.ListCampaigns(context.Background(), catalog.ListQuery{Category: "RETAIL"})
	if err != nil {
		t.Fatalf("ListCampaigns category failed: %v", err)
	}
	if len(resCat.Items) == 0 {
		t.Fatal("expected RETAIL prefix filter to match RETAIL_FOOTWEAR campaign C-1004")
	}

	// Location match via outlets.name ILIKE without schema migration
	resLoc, err := uc.ListCampaigns(context.Background(), catalog.ListQuery{Location: "Senayan"})
	if err != nil {
		t.Fatalf("ListCampaigns location failed: %v", err)
	}
	if len(resLoc.Items) == 0 {
		t.Fatal("expected location=Senayan to match outlets named Senayan City")
	}

	// Detail read
	detail, _, err := uc.GetCampaign(context.Background(), "C-1001")
	if err != nil {
		t.Fatalf("GetCampaign failed: %v", err)
	}
	if detail.ID != "C-1001" || len(detail.ParticipatingOutletIDs) == 0 {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestBE1ClaimIdempotencyAndConcurrencyIntegration(t *testing.T) {
	pool := openIntegrationPool(t)
	ctx := context.Background()

	hasher, err := vouchercode.NewHasher([]byte(vouchercode.DefaultDevHMACKey))
	if err != nil {
		t.Fatalf("hasher error: %v", err)
	}

	uc := claim.UseCase{
		ClaimRepository: claimrepo.ClaimRepositoryPGSQL{
			Pool:   pool,
			Hasher: hasher,
		},
	}

	// Seed an isolated test session for U-2005 (Sari Dewi, 0 vouchers in migration seed)
	const sessionToken = "integ-session-u2005"
	_, err = pool.Exec(ctx,
		`INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, 'U-2005', now() + interval '1 hour') ON CONFLICT (token) DO NOTHING`,
		sessionToken,
	)
	if err != nil {
		t.Fatalf("failed to seed test session: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM activities WHERE actor_id = 'U-2005'`)
		_, _ = pool.Exec(context.Background(), `DELETE FROM idempotencies WHERE actor_id = 'U-2005'`)
		_, _ = pool.Exec(context.Background(), `DELETE FROM vouchers WHERE customer_id = 'U-2005'`)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sessions WHERE token = $1`, sessionToken)
		_, _ = pool.Exec(context.Background(), `UPDATE campaigns SET issued_count = (SELECT COUNT(*) FROM vouchers WHERE campaign_id = 'C-1001') WHERE id = 'C-1001'`)
	})

	actor := &entity.Actor{UserID: "U-2005", Role: enum.RoleCustomer}
	idemKey := fmt.Sprintf("integ-u2005-c1001-%d", time.Now().UnixNano())

	// 1. Claim created (201)
	out, err := uc.ClaimVoucher(ctx, claim.Input{
		Actor:          actor,
		CampaignID:     "C-1001",
		IdempotencyKey: idemKey,
		RequestID:      "req-integ-1",
	})
	if err != nil {
		t.Fatalf("expected claim success, got: %v", err)
	}
	if out.Replayed {
		t.Fatal("expected Replayed=false on first claim")
	}

	// 2. Replay same key (200 CLAIM_REPLAYED)
	replayOut, err := uc.ClaimVoucher(ctx, claim.Input{
		Actor:          actor,
		CampaignID:     "C-1001",
		IdempotencyKey: idemKey,
		RequestID:      "req-integ-2",
	})
	if err != nil {
		t.Fatalf("expected replay success, got: %v", err)
	}
	if !replayOut.Replayed || replayOut.Voucher.ID != out.Voucher.ID {
		t.Fatalf("expected replayed voucher %s, got %+v", out.Voucher.ID, replayOut)
	}

	// 3. Same key with different campaign (409 IDEMPOTENCY_CONFLICT)
	_, err = uc.ClaimVoucher(ctx, claim.Input{
		Actor:          actor,
		CampaignID:     "C-1002",
		IdempotencyKey: idemKey,
		RequestID:      "req-integ-3",
	})
	if !errors.Is(err, domainerr.ErrIdempotencyConflict) {
		t.Fatalf("expected ErrIdempotencyConflict, got %v", err)
	}

	// 4. Parallel claim attempts with distinct keys by same customer -> only 1st already succeeded, concurrent others hit limit
	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for i := range 5 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, callErr := uc.ClaimVoucher(ctx, claim.Input{
				Actor:          actor,
				CampaignID:     "C-1001",
				IdempotencyKey: fmt.Sprintf("integ-u2005-parallel-%d-%d", idx, time.Now().UnixNano()),
				RequestID:      fmt.Sprintf("req-integ-p-%d", idx),
			})
			errs <- callErr
		}(i)
	}
	wg.Wait()
	close(errs)
	for callErr := range errs {
		if !errors.Is(callErr, domainerr.ErrClaimLimitReached) {
			t.Fatalf("expected ErrClaimLimitReached on concurrent duplicate customer claim, got %v", callErr)
		}
	}
}
