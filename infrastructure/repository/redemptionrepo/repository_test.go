package redemptionrepo_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/repository"
	"goproject/infrastructure/repository/redemptionrepo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type fakeTx struct {
	pgx.Tx
	execCalls  []string
	queryCalls []string
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
	execFn     func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	committed  bool
}

func (t *fakeTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.execCalls = append(t.execCalls, sql)
	if t.execFn != nil {
		return t.execFn(ctx, sql, args...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *fakeTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	t.queryCalls = append(t.queryCalls, sql)
	return t.queryRowFn(ctx, sql, args...)
}

func (t *fakeTx) Commit(_ context.Context) error {
	t.committed = true
	return nil
}

func (t *fakeTx) Rollback(_ context.Context) error { return nil }

type fakePool struct {
	tx *fakeTx
}

func (p fakePool) Begin(_ context.Context) (pgx.Tx, error) {
	return p.tx, nil
}

func isInsertIdempotency(sql string) bool {
	return strings.Contains(sql, "INSERT INTO idempotencies")
}

func scanOutlet(dest ...any) error {
	*(dest[0].(*string)) = "O-0101"
	*(dest[1].(*string)) = "M-01"
	*(dest[2].(*string)) = "Pizza Palazzo"
	*(dest[3].(*string)) = "Senayan City"
	return nil
}

func scanMembership(allowed bool) func(dest ...any) error {
	return func(dest ...any) error {
		*(dest[0].(*bool)) = allowed
		return nil
	}
}

func scanVoucherLock(now time.Time, minTx int64) func(dest ...any) error {
	return func(dest ...any) error {
		*(dest[0].(*string)) = "V-5001"
		*(dest[1].(*string)) = "C-1001"
		*(dest[2].(*string)) = "Lunch Rush"
		*(dest[3].(*string)) = "Pizza Palazzo"
		*(dest[4].(*string)) = "U-2001"
		*(dest[5].(*string)) = "ACTIVE"
		*(dest[6].(*time.Time)) = now.Add(-40 * time.Minute)
		*(dest[7].(*time.Time)) = now.Add(11 * time.Hour)
		*(dest[8].(**time.Time)) = nil
		*(dest[9].(*string)) = "M-01"
		*(dest[10].(*int64)) = minTx
		*(dest[11].(*bool)) = true
		*(dest[12].(*time.Time)) = now
		return nil
	}
}

func redeemParams() repository.RedeemParams {
	return repository.RedeemParams{
		VoucherID:      "V-5001",
		OutletID:       "O-0101",
		StaffID:        "U-3001",
		BillAmountIDR:  128000,
		IdempotencyKey: "rdm-dewi-v5001-20261125-01",
		Fingerprint:    "fp-1",
		RequestID:      "req-1",
	}
}

func successTx(now time.Time) *fakeTx {
	return &fakeTx{
		queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
			switch {
			case strings.Contains(sql, "FROM outlets"):
				return fakeRow{scanFn: scanOutlet}
			case strings.Contains(sql, "staff_memberships"):
				return fakeRow{scanFn: scanMembership(true)}
			case isInsertIdempotency(sql):
				return fakeRow{scanFn: func(dest ...any) error {
					*(dest[0].(*string)) = "IDM-1"
					return nil
				}}
			case strings.Contains(sql, "FOR UPDATE OF v"):
				return fakeRow{scanFn: scanVoucherLock(now, 100000)}
			default:
				return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
			}
		},
	}
}

func TestExecuteRedemption(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 41, 3, 0, time.UTC)

	tests := []struct {
		name            string
		params          repository.RedeemParams
		tx              *fakeTx
		expectedErr     error
		wantCommit      bool
		wantNoIdemReser bool
	}{
		{
			name:   "success - commits redemption, voucher update, activity and idempotency",
			params: redeemParams(),
			tx: func() *fakeTx {
				tx := successTx(now)
				tx.execFn = func(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
					return pgconn.NewCommandTag("INSERT 0 1"), nil
				}
				return tx
			}(),
			expectedErr: nil,
			wantCommit:  true,
		},
		{
			name:   "error - outlet outside staff scope returns forbidden without reserving intent",
			params: redeemParams(),
			tx: &fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					if strings.Contains(sql, "FROM outlets") {
						return fakeRow{scanFn: scanOutlet}
					}
					return fakeRow{scanFn: scanMembership(false)}
				},
			},
			expectedErr:     domainerr.ErrForbidden,
			wantCommit:      false,
			wantNoIdemReser: true,
		},
		{
			name:   "error - unknown outlet returns not found without reserving intent",
			params: redeemParams(),
			tx: &fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					if strings.Contains(sql, "FROM outlets") {
						return fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
					}
					t.Fatal("membership check must not run for unknown outlet")
					return fakeRow{}
				},
			},
			expectedErr:     domainerr.ErrResourceNotFound,
			wantCommit:      false,
			wantNoIdemReser: true,
		},
		{
			name:   "error - unknown voucher rolls back reserved intent",
			params: redeemParams(),
			tx: &fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					switch {
					case strings.Contains(sql, "FROM outlets"):
						return fakeRow{scanFn: scanOutlet}
					case strings.Contains(sql, "staff_memberships"):
						return fakeRow{scanFn: scanMembership(true)}
					case isInsertIdempotency(sql):
						return fakeRow{scanFn: func(dest ...any) error {
							*(dest[0].(*string)) = "IDM-1"
							return nil
						}}
					case strings.Contains(sql, "FOR UPDATE OF v"):
						return fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
					default:
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					}
				},
			},
			expectedErr: domainerr.ErrResourceNotFound,
			wantCommit:  false,
		},
		{
			name: "rejection - below minimum persists outcome and commits (422)",
			params: func() repository.RedeemParams {
				p := redeemParams()
				p.BillAmountIDR = 99999
				return p
			}(),
			tx:          successTx(now),
			expectedErr: domainerr.ErrBelowMinimum,
			wantCommit:  true,
		},
		{
			name:   "error - idempotency conflict",
			params: redeemParams(),
			tx: &fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					switch {
					case strings.Contains(sql, "FROM outlets"):
						return fakeRow{scanFn: scanOutlet}
					case strings.Contains(sql, "staff_memberships"):
						return fakeRow{scanFn: scanMembership(true)}
					case isInsertIdempotency(sql):
						return fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
					case strings.Contains(sql, "FOR UPDATE"):
						return fakeRow{scanFn: func(dest ...any) error {
							*(dest[0].(*string)) = "IDM-1"
							*(dest[1].(*string)) = "other-fp"
							*(dest[2].(*string)) = "IN_PROGRESS"
							*(dest[3].(**int)) = nil
							*(dest[4].(*[]byte)) = []byte(`{}`)
							*(dest[5].(*string)) = ""
							*(dest[6].(*bool)) = false
							return nil
						}}
					default:
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					}
				},
			},
			expectedErr: domainerr.ErrIdempotencyConflict,
			wantCommit:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tt.tx}}

			res, err := repo.ExecuteRedemption(context.Background(), tt.params)

			if tt.expectedErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, "V-5001", res.Redemption.VoucherID)
				assert.Equal(t, "U-3001", res.Redemption.StaffID)
				assert.Equal(t, "O-0101", res.Redemption.OutletID)
				assert.Equal(t, tt.params.BillAmountIDR, res.Redemption.BillAmountIDR)
				assert.False(t, res.Replayed)
			}
			assert.Equal(t, tt.wantCommit, tt.tx.committed)

			idemReserved := false
			for _, sql := range tt.tx.queryCalls {
				if isInsertIdempotency(sql) {
					idemReserved = true
				}
			}
			if tt.wantNoIdemReser {
				assert.False(t, idemReserved, "idempotency intent must not be reserved")
			}
			if tt.wantCommit && tt.expectedErr == nil {
				assert.Contains(t, strings.Join(tt.tx.execCalls, "\n"), "INSERT INTO redemptions")
				assert.Contains(t, strings.Join(tt.tx.execCalls, "\n"), "UPDATE vouchers")
				assert.Contains(t, strings.Join(tt.tx.execCalls, "\n"), "INSERT INTO activities")
				assert.Contains(t, strings.Join(tt.tx.execCalls, "\n"), "UPDATE idempotencies")
			}
		})
	}
}

func TestExecuteValidation(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 40, 50, 0, time.UTC)

	t.Run("success - unknown code completes with INVALID_CODE and no voucher", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				switch {
				case strings.Contains(sql, "FROM outlets"):
					return fakeRow{scanFn: scanOutlet}
				case strings.Contains(sql, "staff_memberships"):
					return fakeRow{scanFn: scanMembership(true)}
				case strings.Contains(sql, "WHERE v.code_hash"):
					return fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
				case strings.Contains(sql, "SELECT clock_timestamp()"):
					return fakeRow{scanFn: func(dest ...any) error {
						*(dest[0].(*time.Time)) = now
						return nil
					}}
				default:
					return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
				}
			},
			execFn: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
				return pgconn.NewCommandTag("INSERT 0 1"), nil
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		res, err := repo.ExecuteValidation(context.Background(), repository.ValidationParams{
			CodeHash: "0ea2ef57580c00ea235ed45141e03e9ca38a41448401246bdef6467e8f766c8c",
			OutletID: "O-0101", StaffID: "U-3001", RequestID: "req-validate",
		})

		require.NoError(t, err)
		assert.False(t, res.Eligible)
		assert.Equal(t, "INVALID_CODE", res.Reason)
		assert.Nil(t, res.Voucher)
		assert.Nil(t, res.MinTransactionIDR)
		assert.True(t, tx.committed)
		assert.Contains(t, strings.Join(tx.execCalls, "\n"), "INSERT INTO activities")
	})

	t.Run("success - valid voucher returns voucher and minimum", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				switch {
				case strings.Contains(sql, "FROM outlets"):
					return fakeRow{scanFn: scanOutlet}
				case strings.Contains(sql, "staff_memberships"):
					return fakeRow{scanFn: scanMembership(true)}
				case strings.Contains(sql, "WHERE v.code_hash"):
					return fakeRow{scanFn: func(dest ...any) error {
						*(dest[0].(*string)) = "V-5001"
						*(dest[1].(*string)) = "C-1001"
						*(dest[2].(*string)) = "Lunch Rush"
						*(dest[3].(*string)) = "Pizza Palazzo"
						*(dest[4].(*string)) = "ACTIVE"
						*(dest[5].(*time.Time)) = now.Add(-40 * time.Minute)
						*(dest[6].(*time.Time)) = now.Add(11 * time.Hour)
						*(dest[7].(**time.Time)) = nil
						*(dest[8].(*string)) = "M-01"
						*(dest[9].(*int64)) = 100000
						*(dest[10].(*bool)) = true
						*(dest[11].(*time.Time)) = now
						return nil
					}}
				default:
					return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
				}
			},
			execFn: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
				return pgconn.NewCommandTag("INSERT 0 1"), nil
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		res, err := repo.ExecuteValidation(context.Background(), repository.ValidationParams{
			CodeHash: "0ea2ef57580c00ea235ed45141e03e9ca38a41448401246bdef6467e8f766c8c",
			OutletID: "O-0101", StaffID: "U-3001", RequestID: "req-validate",
		})

		require.NoError(t, err)
		assert.True(t, res.Eligible)
		assert.Equal(t, "VALID", res.Reason)
		require.NotNil(t, res.Voucher)
		assert.Equal(t, "V-5001", res.Voucher.ID)
		require.NotNil(t, res.MinTransactionIDR)
		assert.Equal(t, int64(100000), *res.MinTransactionIDR)
		assert.True(t, tx.committed)
	})

	t.Run("error - outlet outside scope forbidden before lookup", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				if strings.Contains(sql, "FROM outlets") {
					return fakeRow{scanFn: scanOutlet}
				}
				return fakeRow{scanFn: scanMembership(false)}
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		_, err := repo.ExecuteValidation(context.Background(), repository.ValidationParams{
			CodeHash: "hash", OutletID: "O-0201", StaffID: "U-3001", RequestID: "req",
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, domainerr.ErrForbidden)
		assert.False(t, tx.committed)
		for _, sql := range tx.queryCalls {
			assert.False(t, strings.Contains(sql, "WHERE v.code_hash"), "voucher lookup must not run before scope passes")
		}
	})
}

func TestFindOutletForStaff(t *testing.T) {
	t.Run("success - returns outlet for scoped staff", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				if strings.Contains(sql, "FROM outlets") {
					return fakeRow{scanFn: scanOutlet}
				}
				return fakeRow{scanFn: scanMembership(true)}
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		outlet, err := repo.FindOutletForStaff(context.Background(), "U-3001", "O-0101")

		require.NoError(t, err)
		assert.Equal(t, "O-0101", outlet.ID)
		assert.Equal(t, "M-01", outlet.MerchantID)
	})

	t.Run("error - unknown outlet", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				if strings.Contains(sql, "FROM outlets") {
					return fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
				}
				return fakeRow{scanFn: scanMembership(true)}
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		_, err := repo.FindOutletForStaff(context.Background(), "U-3001", "O-9999")

		require.Error(t, err)
		assert.ErrorIs(t, err, domainerr.ErrResourceNotFound)
	})

	t.Run("error - database failure maps to internal", func(t *testing.T) {
		tx := &fakeTx{
			queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
				if strings.Contains(sql, "FROM outlets") {
					return fakeRow{scanFn: func(dest ...any) error { return errors.New("db down") }}
				}
				return fakeRow{scanFn: scanMembership(true)}
			},
		}
		repo := redemptionrepo.RedemptionRepositoryPGSQL{Pool: fakePool{tx: tx}}

		_, err := repo.FindOutletForStaff(context.Background(), "U-3001", "O-0101")

		require.Error(t, err)
		assert.ErrorIs(t, err, domainerr.ErrInternal)
	})
}
