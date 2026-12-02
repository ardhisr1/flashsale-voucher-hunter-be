package claimrepo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/pkg/errs"
	"goproject/pkg/idempotency"
	"goproject/pkg/vouchercode"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	opClaimVoucher      = "CLAIM_VOUCHER"
	codeClaimCreated    = "CLAIM_CREATED"
	codeCampaignNotLive = "CAMPAIGN_NOT_LIVE"
	codeSoldOut         = "SOLD_OUT"
	codeClaimLimit      = "CLAIM_LIMIT_REACHED"
	voucherPrefix       = "FVH"
	vouchersTable       = "vouchers"
)

// PgxIface abstracts pgxpool.Pool for transactional claims and pgxmock testing.
type PgxIface interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type storedClaimSnapshot struct {
	Code    string          `json:"code"`
	Voucher *entity.Voucher `json:"voucher,omitempty"`
}

// ClaimRepositoryPGSQL implements atomic idempotent voucher claims using PostgreSQL.
type ClaimRepositoryPGSQL struct {
	Pool   PgxIface
	Hasher *vouchercode.Hasher
	Cipher *vouchercode.Cipher
}

func mapIdempotencyErr(err error) error {
	switch {
	case errors.Is(err, errs.ErrRequestInProgress):
		return domainerr.ErrRequestInProgress
	case errors.Is(err, errs.ErrIdempotencyConflict):
		return domainerr.ErrIdempotencyConflict
	default:
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
}

func mapRejectionCode(err error) string {
	switch {
	case errors.Is(err, domainerr.ErrCampaignNotLive):
		return codeCampaignNotLive
	case errors.Is(err, domainerr.ErrSoldOut):
		return codeSoldOut
	case errors.Is(err, domainerr.ErrClaimLimitReached):
		return codeClaimLimit
	default:
		return codeCampaignNotLive
	}
}

func replayStoredClaim(ctx context.Context, tx pgx.Tx, stored *idempotency.StoredOutcome) (repository.ClaimExecutionResult, error) {
	var snap storedClaimSnapshot
	if err := json.Unmarshal(stored.ResponseBody, &snap); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	var now time.Time
	_ = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now)
	if now.IsZero() {
		now = time.Now()
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if stored.ResponseStatus == http.StatusCreated && snap.Voucher != nil {
		return repository.ClaimExecutionResult{
			Voucher:    *snap.Voucher,
			Replayed:   true,
			ServerTime: now,
		}, nil
	}

	switch snap.Code {
	case codeCampaignNotLive:
		return repository.ClaimExecutionResult{}, domainerr.ErrCampaignNotLive
	case codeSoldOut:
		return repository.ClaimExecutionResult{}, domainerr.ErrSoldOut
	case codeClaimLimit:
		return repository.ClaimExecutionResult{}, domainerr.ErrClaimLimitReached
	default:
		return repository.ClaimExecutionResult{}, domainerr.ErrCampaignNotLive
	}
}

func insertActivity(ctx context.Context, tx pgx.Tx, act entity.Activity) error {
	const sql = `
		INSERT INTO activities (id, actor_id, merchant_id, outlet_id, action, resource_id, result_code, request_id, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := tx.Exec(ctx, sql,
		act.ID, act.ActorID, act.MerchantID, act.OutletID,
		act.Action, act.ResourceID, act.ResultCode, act.RequestID, act.OccurredAt,
	)
	return err
}

func (r ClaimRepositoryPGSQL) persistRejection(
	ctx context.Context,
	tx pgx.Tx,
	rowID string,
	params repository.ClaimParams,
	c entity.Campaign,
	now time.Time,
	domainErr error,
) error {
	rejCode := mapRejectionCode(domainErr)
	resID := c.ID
	if err := insertActivity(ctx, tx, entity.Activity{
		ID:         "ACT-" + uuid.NewString(),
		ActorID:    params.CustomerID,
		MerchantID: &c.MerchantID,
		Action:     opClaimVoucher,
		ResourceID: &resID,
		ResultCode: rejCode,
		RequestID:  params.RequestID,
		OccurredAt: now,
	}); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	body, err := json.Marshal(storedClaimSnapshot{Code: rejCode})
	if err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := idempotency.Complete(ctx, tx, rowID, idempotency.StoredOutcome{
		ResponseStatus: http.StatusConflict,
		ResponseBody:   body,
		ResourceID:     c.ID,
	}); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	return domainErr
}

func (r ClaimRepositoryPGSQL) generateVoucherCodes() (codeHash string, protected []byte, err error) {
	rawCode, err := vouchercode.GenerateCode(voucherPrefix)
	if err != nil {
		return "", nil, err
	}
	if r.Hasher == nil {
		return "", nil, errors.New("voucher hasher not configured")
	}
	codeHash = r.Hasher.Hash(rawCode)
	if r.Cipher != nil {
		protected, err = r.Cipher.Encrypt(rawCode)
		if err != nil {
			return "", nil, err
		}
	}
	return codeHash, protected, nil
}

func (r ClaimRepositoryPGSQL) issueAndPersistVoucher(
	ctx context.Context,
	tx pgx.Tx,
	rowID string,
	params repository.ClaimParams,
	c entity.Campaign,
	dbNow time.Time,
) (repository.ClaimExecutionResult, error) {
	const incrementSQL = `
		UPDATE campaigns
		SET issued_count = issued_count + 1, updated_at = $2
		WHERE id = $1 AND issued_count < allocation`
	tag, err := tx.Exec(ctx, incrementSQL, c.ID, dbNow)
	if err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	if tag.RowsAffected() != 1 {
		return repository.ClaimExecutionResult{}, r.persistRejection(ctx, tx, rowID, params, c, dbNow, domainerr.ErrSoldOut)
	}

	codeHash, protected, err := r.generateVoucherCodes()
	if err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	voucher, err := entity.NewClaimedVoucher(
		"V-"+uuid.NewString(),
		c.ID,
		c.Title,
		c.MerchantName,
		params.CustomerID,
		codeHash,
		protected,
		dbNow,
		c.ExpiresAt,
	)
	if err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	const insertVoucherSQL = `
		INSERT INTO vouchers (id, campaign_id, customer_id, code_hash, protected_code, expires_at, state, claimed_at, redeemed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL)`
	if _, err := tx.Exec(ctx, insertVoucherSQL,
		voucher.ID, voucher.CampaignID, voucher.CustomerID,
		voucher.CodeHash, voucher.ProtectedCode,
		voucher.ExpiresAt, string(voucher.State), voucher.ClaimedAt,
	); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	voucherID := voucher.ID
	if err := insertActivity(ctx, tx, entity.Activity{
		ID:         "ACT-" + uuid.NewString(),
		ActorID:    params.CustomerID,
		MerchantID: &c.MerchantID,
		Action:     opClaimVoucher,
		ResourceID: &voucherID,
		ResultCode: codeClaimCreated,
		RequestID:  params.RequestID,
		OccurredAt: dbNow,
	}); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	snapJSON, err := json.Marshal(storedClaimSnapshot{
		Code:    codeClaimCreated,
		Voucher: &voucher,
	})
	if err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := idempotency.Complete(ctx, tx, rowID, idempotency.StoredOutcome{
		ResponseStatus: http.StatusCreated,
		ResponseBody:   snapJSON,
		ResourceID:     voucher.ID,
	}); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	return repository.ClaimExecutionResult{
		Voucher:    voucher,
		Replayed:   false,
		ServerTime: dbNow,
	}, nil
}

// ExecuteClaim performs an idempotent, pessimistically-locked voucher issuance transaction.
func (r ClaimRepositoryPGSQL) ExecuteClaim(ctx context.Context, params repository.ClaimParams) (repository.ClaimExecutionResult, error) {
	txn := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: "BEGIN CLAIM TRANSACTION",
		Table: vouchersTable,
	})
	defer txn.End()

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		txn.NoticeError(err)
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	idemRes, err := idempotency.Reserve(ctx, tx, idempotency.ReserveInput{
		ActorID:     params.CustomerID,
		Operation:   opClaimVoucher,
		Key:         params.IdempotencyKey,
		Fingerprint: params.Fingerprint,
	})
	if err != nil {
		return repository.ClaimExecutionResult{}, mapIdempotencyErr(err)
	}
	if !idemRes.Owned && idemRes.Stored != nil {
		return replayStoredClaim(ctx, tx, idemRes.Stored)
	}

	const lockCampaignSQL = `
		SELECT
			c.id, c.merchant_id, m.name, c.title,
			c.allocation, c.issued_count,
			c.starts_at, c.ends_at, c.expires_at,
			c.publication_status, c.claim_limit_per_customer,
			clock_timestamp() AS db_now
		FROM campaigns c
		JOIN merchants m ON m.id = c.merchant_id
		WHERE c.id = $1
		FOR UPDATE OF c`

	var (
		c         entity.Campaign
		pubStatus string
		dbNow     time.Time
	)
	err = tx.QueryRow(ctx, lockCampaignSQL, params.CampaignID).Scan(
		&c.ID, &c.MerchantID, &c.MerchantName, &c.Title,
		&c.Allocation, &c.IssuedCount,
		&c.StartsAt, &c.EndsAt, &c.ExpiresAt,
		&pubStatus, &c.ClaimLimitPerCustomer,
		&dbNow,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.ClaimExecutionResult{}, domainerr.ErrResourceNotFound
		}
		txn.NoticeError(err)
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	c.PublicationStatus = enum.PublicationStatus(pubStatus)
	if c.PublicationStatus != enum.PublicationStatusPublished {
		return repository.ClaimExecutionResult{}, domainerr.ErrResourceNotFound
	}

	var customerClaims int
	const countClaimsSQL = `SELECT COUNT(*) FROM vouchers WHERE campaign_id = $1 AND customer_id = $2`
	if err := tx.QueryRow(ctx, countClaimsSQL, c.ID, params.CustomerID).Scan(&customerClaims); err != nil {
		txn.NoticeError(err)
		return repository.ClaimExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := c.ValidateClaimable(dbNow, customerClaims); err != nil {
		return repository.ClaimExecutionResult{}, r.persistRejection(ctx, tx, idemRes.RowID, params, c, dbNow, err)
	}

	res, err := r.issueAndPersistVoucher(ctx, tx, idemRes.RowID, params, c, dbNow)
	if err != nil {
		txn.NoticeError(err)
		return repository.ClaimExecutionResult{}, err
	}
	return res, nil
}
