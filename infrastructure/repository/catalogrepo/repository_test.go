package catalogrepo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/infrastructure/repository/catalogrepo"

	"github.com/jackc/pgx/v5"
)

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type fakeRows struct {
	pgx.Rows
	idx   int
	items []func(dest ...any) error
	err   error
}

func (r *fakeRows) Next() bool {
	if r.idx >= len(r.items) {
		return false
	}
	r.idx++
	return true
}

func (r *fakeRows) Scan(dest ...any) error {
	return r.items[r.idx-1](dest...)
}

func (r *fakeRows) Err() error { return r.err }
func (r *fakeRows) Close()     {}

type fakePool struct {
	queryFn    func(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
}

func (p fakePool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return p.queryFn(ctx, sql, args...)
}

func (p fakePool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.queryRowFn(ctx, sql, args...)
}

func TestCatalogRepositoryFindPublishedByID(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, time.UTC)

	tests := []struct {
		name        string
		pool        catalogrepo.PgxIface
		expectedErr error
	}{
		{
			name: "success - campaign found",
			pool: fakePool{
				queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
					return fakeRow{scanFn: func(dest ...any) error {
						val := 50
						lim := 1
						*(dest[0].(*string)) = "C-1001"
						*(dest[1].(*string)) = "M-01"
						*(dest[2].(*string)) = "Pizza Palazzo"
						*(dest[3].(*string)) = "FOOD_BEVERAGE"
						*(dest[4].(*string)) = "Lunch Rush"
						*(dest[5].(*string)) = "PERCENTAGE"
						*(dest[6].(*string)) = "50% off"
						*(dest[7].(**int)) = &val
						*(dest[8].(*string)) = "Dine-in only"
						*(dest[9].(*int64)) = 100000
						*(dest[10].(*int)) = 100
						*(dest[11].(*int)) = 37
						*(dest[12].(*time.Time)) = now.Add(-10 * time.Minute)
						*(dest[13].(*time.Time)) = now.Add(10 * time.Minute)
						*(dest[14].(*time.Time)) = now.Add(10 * time.Hour)
						*(dest[15].(*string)) = "PUBLISHED"
						*(dest[16].(**int)) = &lim
						*(dest[17].(*[]string)) = []string{"Term 1"}
						*(dest[18].(*int)) = 1
						*(dest[19].(*[]string)) = []string{"O-0101"}
						*(dest[20].(*time.Time)) = now
						return nil
					}}
				},
			},
		},
		{
			name: "error - campaign not found returns ErrResourceNotFound",
			pool: fakePool{
				queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
					return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
				},
			},
			expectedErr: domainerr.ErrResourceNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := catalogrepo.CatalogRepositoryPGSQL{Pool: tt.pool}
			got, serverTime, err := repo.FindPublishedByID(context.Background(), "C-1001")
			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != "C-1001" || serverTime.IsZero() {
				t.Fatalf("unexpected campaign: %+v", got)
			}
		})
	}
}

func TestCatalogRepositoryListPublishedPagination(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, time.UTC)
	makeScan := func(id string) func(dest ...any) error {
		return func(dest ...any) error {
			val := 50
			lim := 1
			*(dest[0].(*string)) = id
			*(dest[1].(*string)) = "M-01"
			*(dest[2].(*string)) = "Pizza Palazzo"
			*(dest[3].(*string)) = "FOOD_BEVERAGE"
			*(dest[4].(*string)) = "Lunch Rush"
			*(dest[5].(*string)) = "PERCENTAGE"
			*(dest[6].(*string)) = "50% off"
			*(dest[7].(**int)) = &val
			*(dest[8].(*string)) = "Dine-in only"
			*(dest[9].(*int64)) = 100000
			*(dest[10].(*int)) = 100
			*(dest[11].(*int)) = 37
			*(dest[12].(*time.Time)) = now.Add(-10 * time.Minute)
			*(dest[13].(*time.Time)) = now.Add(10 * time.Minute)
			*(dest[14].(*time.Time)) = now.Add(10 * time.Hour)
			*(dest[15].(*string)) = "PUBLISHED"
			*(dest[16].(**int)) = &lim
			*(dest[17].(*[]string)) = []string{"Term 1"}
			*(dest[18].(*int)) = 1
			*(dest[19].(*time.Time)) = now
			*(dest[20].(*[]string)) = []string{"O-0101"}
			*(dest[21].(*time.Time)) = now
			return nil
		}
	}

	repo := catalogrepo.CatalogRepositoryPGSQL{
		Pool: fakePool{
			queryFn: func(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
				return &fakeRows{items: []func(dest ...any) error{makeScan("C-1001"), makeScan("C-1002")}}, nil
			},
		},
	}

	res, err := repo.ListPublished(context.Background(), repository.CampaignFilter{
		Limit:    1,
		Category: "RETAIL",
		Location: "Senayan",
		Sort:     enum.CampaignSortEndingSoon,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Items) != 1 || res.NextCursor == nil {
		t.Fatalf("expected 1 item with non-nil nextCursor, got len=%d nextCursor=%v", len(res.Items), res.NextCursor)
	}
}
