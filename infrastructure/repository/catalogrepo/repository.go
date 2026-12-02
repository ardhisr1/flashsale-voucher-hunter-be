package catalogrepo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/domain/valueobject"
	"goproject/pkg/pagination"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/jackc/pgx/v5"
)

const campaignsTable = "campaigns"

// PgxIface abstracts pgxpool.Pool for repository queries and pgxmock tests.
type PgxIface interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// CatalogRepositoryPGSQL implements repository.CatalogRepository using PostgreSQL via pgx.
type CatalogRepositoryPGSQL struct {
	Pool PgxIface
}

func sortConfig(sortMode enum.CampaignSort) (col string, dir string, cmp string) {
	switch sortMode {
	case enum.CampaignSortEndingSoon:
		return "c.ends_at", "ASC", ">"
	case enum.CampaignSortStartingSoon:
		return "c.starts_at", "ASC", ">"
	default:
		return "c.created_at", "DESC", "<"
	}
}

func appendAvailabilityClause(clauses *[]string, avail enum.CampaignState) {
	switch avail {
	case enum.CampaignStateUpcoming:
		*clauses = append(*clauses, "clock_timestamp() < c.starts_at")
	case enum.CampaignStateLive:
		*clauses = append(*clauses, "c.starts_at <= clock_timestamp() AND clock_timestamp() < c.ends_at AND c.issued_count < c.allocation")
	case enum.CampaignStateSoldOut:
		*clauses = append(*clauses, "c.starts_at <= clock_timestamp() AND clock_timestamp() < c.ends_at AND c.issued_count >= c.allocation")
	case enum.CampaignStateEnded:
		*clauses = append(*clauses, "clock_timestamp() >= c.ends_at")
	}
}

func appendFilterClauses(filter repository.CampaignFilter) (whereSQL string, args []any) {
	clauses := []string{"c.publication_status = 'PUBLISHED'"}
	argIdx := 1

	if filter.Query != "" {
		clauses = append(clauses, fmt.Sprintf("(c.title ILIKE $%d OR m.name ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+filter.Query+"%")
		argIdx++
	}
	if filter.Category != "" {
		clauses = append(clauses, fmt.Sprintf("(m.category = $%d OR m.category LIKE $%d)", argIdx, argIdx+1))
		args = append(args, filter.Category, filter.Category+"_%")
		argIdx += 2
	}
	if filter.MerchantID != "" {
		clauses = append(clauses, fmt.Sprintf("c.merchant_id = $%d", argIdx))
		args = append(args, filter.MerchantID)
		argIdx++
	}
	if filter.Location != "" {
		clauses = append(clauses, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM campaigns__outlets co2 JOIN outlets o2 ON o2.id = co2.outlet_id WHERE co2.campaign_id = c.id AND o2.name ILIKE $%d)",
			argIdx,
		))
		args = append(args, "%"+filter.Location+"%")
		argIdx++
	}
	appendAvailabilityClause(&clauses, filter.Availability)

	if filter.CursorTimestamp != nil && filter.CursorID != "" {
		sortCol, _, cmpOp := sortConfig(filter.Sort)
		clauses = append(clauses, fmt.Sprintf("(%s, c.id) %s ($%d, $%d)", sortCol, cmpOp, argIdx, argIdx+1))
		args = append(args, *filter.CursorTimestamp, filter.CursorID)
	}

	return strings.Join(clauses, " AND "), args
}

func sortKeyFromCampaign(c entity.Campaign, createdAt time.Time, sortMode enum.CampaignSort) time.Time {
	switch sortMode {
	case enum.CampaignSortEndingSoon:
		return c.EndsAt
	case enum.CampaignSortStartingSoon:
		return c.StartsAt
	default:
		return createdAt
	}
}

// ListPublished queries published campaigns with filters, stable sorting, and keyset cursor pagination.
func (r CatalogRepositoryPGSQL) ListPublished(ctx context.Context, filter repository.CampaignFilter) (repository.CampaignListResult, error) {
	whereSQL, args := appendFilterClauses(filter)
	sortCol, sortDir, _ := sortConfig(filter.Sort)
	limitParam := len(args) + 1
	args = append(args, filter.Limit+1)

	query := fmt.Sprintf(`
		SELECT
			c.id, c.merchant_id, m.name, m.category, c.title,
			c.benefit_kind, c.benefit_label, c.benefit_value, c.benefit_conditions,
			c.min_transaction_idr, c.allocation, c.issued_count,
			c.starts_at, c.ends_at, c.expires_at, c.publication_status,
			c.claim_limit_per_customer, c.terms, c.version, c.created_at,
			COALESCE(array_agg(co.outlet_id ORDER BY co.outlet_id) FILTER (WHERE co.outlet_id IS NOT NULL), '{}') AS outlet_ids,
			clock_timestamp() AS server_time
		FROM campaigns c
		JOIN merchants m ON m.id = c.merchant_id
		LEFT JOIN campaigns__outlets co ON co.campaign_id = c.id
		WHERE %s
		GROUP BY c.id, m.name, m.category
		ORDER BY %s %s, c.id %s
		LIMIT $%d`, whereSQL, sortCol, sortDir, sortDir, limitParam)

	txn := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: query,
		Table: campaignsTable,
	})
	defer txn.End()

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		txn.NoticeError(err)
		return repository.CampaignListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer rows.Close()

	type rowItem struct {
		campaign  entity.Campaign
		createdAt time.Time
	}

	collected := make([]rowItem, 0, filter.Limit+1)
	var serverTime time.Time

	for rows.Next() {
		var (
			c            entity.Campaign
			benefitKind  string
			benefitLabel string
			benefitValue *int
			benefitCond  string
			pubStatus    string
			createdAt    time.Time
		)
		if scanErr := rows.Scan(
			&c.ID, &c.MerchantID, &c.MerchantName, &c.Category, &c.Title,
			&benefitKind, &benefitLabel, &benefitValue, &benefitCond,
			&c.MinTransactionIDR, &c.Allocation, &c.IssuedCount,
			&c.StartsAt, &c.EndsAt, &c.ExpiresAt, &pubStatus,
			&c.ClaimLimitPerCustomer, &c.Terms, &c.Version, &createdAt,
			&c.ParticipatingOutletIDs, &serverTime,
		); scanErr != nil {
			txn.NoticeError(scanErr)
			return repository.CampaignListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, scanErr)
		}
		c.PublicationStatus = enum.PublicationStatus(pubStatus)
		c.Benefit = valueobject.Benefit{
			Kind:       enum.BenefitKind(benefitKind),
			Label:      benefitLabel,
			Value:      benefitValue,
			Conditions: benefitCond,
		}
		collected = append(collected, rowItem{campaign: c, createdAt: createdAt})
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		txn.NoticeError(rowsErr)
		return repository.CampaignListResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, rowsErr)
	}

	if serverTime.IsZero() {
		_ = r.Pool.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&serverTime)
		if serverTime.IsZero() {
			serverTime = time.Now()
		}
	}

	var nextCursor *string
	if len(collected) > filter.Limit {
		collected = collected[:filter.Limit]
		last := collected[len(collected)-1]
		encoded, encErr := pagination.EncodeCursor(pagination.Cursor{
			Timestamp: sortKeyFromCampaign(last.campaign, last.createdAt, filter.Sort),
			ID:        last.campaign.ID,
		})
		if encErr == nil {
			nextCursor = &encoded
		}
	}

	items := make([]entity.Campaign, 0, len(collected))
	for _, item := range collected {
		items = append(items, item.campaign)
	}

	return repository.CampaignListResult{
		Items:      items,
		NextCursor: nextCursor,
		ServerTime: serverTime,
	}, nil
}

// FindPublishedByID retrieves a single published campaign with its participating outlet IDs.
func (r CatalogRepositoryPGSQL) FindPublishedByID(ctx context.Context, campaignID string) (entity.Campaign, time.Time, error) {
	const query = `
		SELECT
			c.id, c.merchant_id, m.name, m.category, c.title,
			c.benefit_kind, c.benefit_label, c.benefit_value, c.benefit_conditions,
			c.min_transaction_idr, c.allocation, c.issued_count,
			c.starts_at, c.ends_at, c.expires_at, c.publication_status,
			c.claim_limit_per_customer, c.terms, c.version,
			COALESCE(array_agg(co.outlet_id ORDER BY co.outlet_id) FILTER (WHERE co.outlet_id IS NOT NULL), '{}') AS outlet_ids,
			clock_timestamp() AS server_time
		FROM campaigns c
		JOIN merchants m ON m.id = c.merchant_id
		LEFT JOIN campaigns__outlets co ON co.campaign_id = c.id
		WHERE c.id = $1 AND c.publication_status = 'PUBLISHED'
		GROUP BY c.id, m.name, m.category`

	txn := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: query,
		Table: campaignsTable,
	})
	defer txn.End()

	var (
		c            entity.Campaign
		benefitKind  string
		benefitLabel string
		benefitValue *int
		benefitCond  string
		pubStatus    string
		serverTime   time.Time
	)

	err := r.Pool.QueryRow(ctx, query, campaignID).Scan(
		&c.ID, &c.MerchantID, &c.MerchantName, &c.Category, &c.Title,
		&benefitKind, &benefitLabel, &benefitValue, &benefitCond,
		&c.MinTransactionIDR, &c.Allocation, &c.IssuedCount,
		&c.StartsAt, &c.EndsAt, &c.ExpiresAt, &pubStatus,
		&c.ClaimLimitPerCustomer, &c.Terms, &c.Version,
		&c.ParticipatingOutletIDs, &serverTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Campaign{}, time.Time{}, domainerr.ErrResourceNotFound
		}
		txn.NoticeError(err)
		return entity.Campaign{}, time.Time{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	c.PublicationStatus = enum.PublicationStatus(pubStatus)
	c.Benefit = valueobject.Benefit{
		Kind:       enum.BenefitKind(benefitKind),
		Label:      benefitLabel,
		Value:      benefitValue,
		Conditions: benefitCond,
	}

	return c, serverTime, nil
}
