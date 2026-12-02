package walletrepo

import (
	"context"
	"fmt"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/pkg/pagination"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/jackc/pgx/v5"
)

const vouchersTable = "vouchers"

// PgxIface abstracts the pgx pool for wallet reads and pgxmock testing.
type PgxIface interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// WalletRepositoryPGSQL implements customer wallet reads using PostgreSQL.
type WalletRepositoryPGSQL struct {
	Pool PgxIface
}

func statusPredicate(status enum.VoucherStatus) string {
	switch status {
	case enum.VoucherStatusActive:
		return " AND v.state = 'ACTIVE' AND v.expires_at > clock_timestamp()"
	case enum.VoucherStatusRedeemed:
		return " AND v.state = 'REDEEMED'"
	case enum.VoucherStatusExpired:
		return " AND v.state = 'ACTIVE' AND v.expires_at <= clock_timestamp()"
	default:
		return ""
	}
}

// ListByCustomer returns one keyset page of the customer's vouchers in a single
// JOIN query; secret material is never selected (VL09).
func (r WalletRepositoryPGSQL) ListByCustomer(ctx context.Context, filter repository.WalletFilter) (repository.WalletListResult, error) {
	segment := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: "LIST WALLET VOUCHERS",
		Table: vouchersTable,
	})
	defer segment.End()

	query := `
		SELECT
			v.id, v.campaign_id, c.title, m.name,
			v.state, v.claimed_at, v.expires_at, v.redeemed_at,
			clock_timestamp() AS db_now
		FROM vouchers v
		JOIN campaigns c ON c.id = v.campaign_id
		JOIN merchants m ON m.id = c.merchant_id
		WHERE v.customer_id = $1`

	args := []any{filter.CustomerID}

	if filter.Status != nil {
		query += statusPredicate(*filter.Status)
	}
	if filter.CursorTimestamp != nil && filter.CursorID != "" {
		args = append(args, *filter.CursorTimestamp, filter.CursorID)
		query += fmt.Sprintf(" AND (v.claimed_at, v.id) < ($%d, $%d)", len(args)-1, len(args))
	}

	args = append(args, filter.Limit+1)
	query += fmt.Sprintf(`
		ORDER BY v.claimed_at DESC, v.id DESC
		LIMIT $%d`, len(args))

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		segment.NoticeError(err)
		return repository.WalletListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer rows.Close()

	var (
		items      []entity.Voucher
		serverTime time.Time
	)
	for rows.Next() {
		var (
			v          entity.Voucher
			state      string
			redeemedAt *time.Time
			dbNow      time.Time
		)
		if err := rows.Scan(
			&v.ID, &v.CampaignID, &v.CampaignTitle, &v.MerchantName,
			&state, &v.ClaimedAt, &v.ExpiresAt, &redeemedAt,
			&dbNow,
		); err != nil {
			segment.NoticeError(err)
			return repository.WalletListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
		}
		v.State = enum.VoucherState(state)
		v.RedeemedAt = redeemedAt
		if serverTime.IsZero() {
			serverTime = dbNow
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		segment.NoticeError(err)
		return repository.WalletListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	var nextCursor *string
	if len(items) > filter.Limit {
		last := items[filter.Limit-1]
		token, err := pagination.EncodeCursor(pagination.Cursor{Timestamp: last.ClaimedAt, ID: last.ID})
		if err != nil {
			return repository.WalletListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
		}
		nextCursor = &token
		items = items[:filter.Limit]
	}

	return repository.WalletListResult{
		Items:      items,
		NextCursor: nextCursor,
		ServerTime: serverTime,
	}, nil
}
