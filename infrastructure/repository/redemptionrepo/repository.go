package redemptionrepo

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
	"goproject/domain/service"
	"goproject/pkg/errs"
	"goproject/pkg/idempotency"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	opRedeemVoucher     = "REDEEM_VOUCHER"
	opValidateVoucher   = "VALIDATE_VOUCHER"
	codeRedeemed        = "REDEEMED"
	codeValidationDone  = "VALIDATION_COMPLETED"
	codeAlreadyRedeemed = "ALREADY_REDEEMED"
	codeVoucherExpired  = "VOUCHER_EXPIRED"
	codeBelowMinimum    = "BELOW_MINIMUM"
	codeNotHonoured     = "NOT_HONOURED"
	vouchersTable       = "vouchers"
)

// PgxIface abstracts the pgx pool for transactional redemptions and pgxmock testing.
type PgxIface interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type storedRedemptionSnapshot struct {
	Code       string             `json:"code"`
	Redemption *entity.Redemption `json:"redemption,omitempty"`
}

// RedemptionRepositoryPGSQL implements atomic idempotent merchant validation
// and redemption using PostgreSQL.
type RedemptionRepositoryPGSQL struct {
	Pool PgxIface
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
	case errors.Is(err, domainerr.ErrAlreadyRedeemed):
		return codeAlreadyRedeemed
	case errors.Is(err, domainerr.ErrVoucherExpired):
		return codeVoucherExpired
	case errors.Is(err, domainerr.ErrBelowMinimum):
		return codeBelowMinimum
	case errors.Is(err, domainerr.ErrForbidden):
		return codeNotHonoured
	default:
		return codeNotHonoured
	}
}

// FindOutletForStaff resolves the outlet and enforces staff membership scope (MV02).
func (r RedemptionRepositoryPGSQL) FindOutletForStaff(ctx context.Context, userID, outletID string) (entity.Outlet, error) {
	segment := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: "FIND OUTLET FOR STAFF",
		Table: "outlets",
	})
	defer segment.End()

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		segment.NoticeError(err)
		return entity.Outlet{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	outlet, err := findOutletForStaffTx(ctx, tx, userID, outletID)
	if err != nil {
		return entity.Outlet{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		segment.NoticeError(err)
		return entity.Outlet{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	return outlet, nil
}

func findOutletForStaffTx(ctx context.Context, tx pgx.Tx, userID, outletID string) (entity.Outlet, error) {
	const outletSQL = `
		SELECT o.id, o.merchant_id, m.name, o.name
		FROM outlets o
		JOIN merchants m ON m.id = o.merchant_id
		WHERE o.id = $1`

	var outlet entity.Outlet
	err := tx.QueryRow(ctx, outletSQL, outletID).Scan(
		&outlet.ID, &outlet.MerchantID, &outlet.MerchantName, &outlet.Name,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Outlet{}, domainerr.ErrResourceNotFound
		}
		return entity.Outlet{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	const membershipSQL = `
		SELECT EXISTS(
			SELECT 1
			FROM staff_memberships sm
			WHERE sm.user_id = $1 AND sm.merchant_id = $2
			  AND (sm.outlet_id = $3 OR sm.outlet_id IS NULL)
		)`

	var allowed bool
	if err := tx.QueryRow(ctx, membershipSQL, userID, outlet.MerchantID, outlet.ID).Scan(&allowed); err != nil {
		return entity.Outlet{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	if !allowed {
		return entity.Outlet{}, domainerr.ErrForbidden
	}
	return outlet, nil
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

// ExecuteValidation performs the code-hash lookup, eligibility evaluation and
// activity recording without changing voucher state (MV07).
func (r RedemptionRepositoryPGSQL) ExecuteValidation(ctx context.Context, params repository.ValidationParams) (repository.ValidationResult, error) {
	segment := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: "VALIDATE VOUCHER",
		Table: vouchersTable,
	})
	defer segment.End()

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		segment.NoticeError(err)
		return repository.ValidationResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	outlet, err := findOutletForStaffTx(ctx, tx, params.StaffID, params.OutletID)
	if err != nil {
		return repository.ValidationResult{}, err
	}

	const voucherSQL = `
		SELECT
			v.id, v.campaign_id, c.title, m.name,
			v.state, v.claimed_at, v.expires_at, v.redeemed_at,
			c.merchant_id, c.min_transaction_idr,
			EXISTS(SELECT 1 FROM campaigns__outlets co WHERE co.campaign_id = c.id AND co.outlet_id = $2),
			clock_timestamp() AS db_now
		FROM vouchers v
		JOIN campaigns c ON c.id = v.campaign_id
		JOIN merchants m ON m.id = c.merchant_id
		WHERE v.code_hash = $1`

	var (
		v             entity.Voucher
		state         string
		redeemedAt    *time.Time
		campaign      entity.Campaign
		participating bool
		dbNow         time.Time
	)
	err = tx.QueryRow(ctx, voucherSQL, params.CodeHash, params.OutletID).Scan(
		&v.ID, &v.CampaignID, &v.CampaignTitle, &v.MerchantName,
		&state, &v.ClaimedAt, &v.ExpiresAt, &redeemedAt,
		&campaign.MerchantID, &campaign.MinTransactionIDR,
		&participating,
		&dbNow,
	)

	reason := enum.ValidationReasonInvalidCode
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		v = entity.Voucher{}
		campaign = entity.Campaign{}
		if scanErr := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&dbNow); scanErr != nil {
			segment.NoticeError(scanErr)
			return repository.ValidationResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, scanErr)
		}
	case err != nil:
		segment.NoticeError(err)
		return repository.ValidationResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	default:
		v.State = enum.VoucherState(state)
		v.RedeemedAt = redeemedAt
		campaign.ID = v.CampaignID
		campaign.Title = v.CampaignTitle
		campaign.MerchantName = v.MerchantName
		reason = service.EvaluateValidation(v, campaign, outlet, participating, dbNow)
	}

	outletID, voucherID := params.OutletID, v.ID
	activity := entity.Activity{
		ID:         "ACT-" + uuid.NewString(),
		ActorID:    params.StaffID,
		MerchantID: pointerOrNil(outlet.MerchantID),
		OutletID:   &outletID,
		Action:     opValidateVoucher,
		ResourceID: pointerOrNil(voucherID),
		ResultCode: string(reason),
		RequestID:  params.RequestID,
		OccurredAt: dbNow,
	}
	if err := insertActivity(ctx, tx, activity); err != nil {
		segment.NoticeError(err)
		return repository.ValidationResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := tx.Commit(ctx); err != nil {
		segment.NoticeError(err)
		return repository.ValidationResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	result := repository.ValidationResult{
		Eligible:    reason == enum.ValidationReasonValid,
		Reason:      string(reason),
		ValidatedAt: dbNow,
	}
	if result.Eligible {
		minTx := campaign.MinTransactionIDR
		result.MinTransactionIDR = &minTx
		voucherCopy := v
		result.Voucher = &voucherCopy
	}
	return result, nil
}

// ExecuteRedemption runs the idempotency reservation, voucher row lock,
// eligibility recheck and redemption commit inside one transaction (MR07-MR11).
func (r RedemptionRepositoryPGSQL) ExecuteRedemption(ctx context.Context, params repository.RedeemParams) (repository.RedemptionExecutionResult, error) {
	segment := logmanager.StartDatabaseSegment(logmanager.FromContext(ctx), logmanager.DatabaseSegment{
		Query: "BEGIN REDEMPTION TRANSACTION",
		Table: vouchersTable,
	})
	defer segment.End()

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		segment.NoticeError(err)
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Scope check precedes the idempotency reservation so rejected scopes
	// never consume an idempotency key (MV02).
	outlet, err := findOutletForStaffTx(ctx, tx, params.StaffID, params.OutletID)
	if err != nil {
		return repository.RedemptionExecutionResult{}, err
	}

	idemRes, err := idempotency.Reserve(ctx, tx, idempotency.ReserveInput{
		ActorID:     params.StaffID,
		Operation:   opRedeemVoucher,
		Key:         params.IdempotencyKey,
		Fingerprint: params.Fingerprint,
	})
	if err != nil {
		return repository.RedemptionExecutionResult{}, mapIdempotencyErr(err)
	}
	if !idemRes.Owned && idemRes.Stored != nil {
		return replayStoredRedemption(ctx, tx, idemRes.Stored)
	}

	const lockVoucherSQL = `
		SELECT
			v.id, v.campaign_id, c.title, m.name,
			v.customer_id, v.state, v.claimed_at, v.expires_at, v.redeemed_at,
			c.merchant_id, c.min_transaction_idr,
			EXISTS(SELECT 1 FROM campaigns__outlets co WHERE co.campaign_id = c.id AND co.outlet_id = $2),
			clock_timestamp() AS db_now
		FROM vouchers v
		JOIN campaigns c ON c.id = v.campaign_id
		JOIN merchants m ON m.id = c.merchant_id
		WHERE v.id = $1
		FOR UPDATE OF v`

	var (
		v             entity.Voucher
		state         string
		redeemedAt    *time.Time
		campaign      entity.Campaign
		participating bool
		dbNow         time.Time
	)
	err = tx.QueryRow(ctx, lockVoucherSQL, params.VoucherID, params.OutletID).Scan(
		&v.ID, &v.CampaignID, &v.CampaignTitle, &v.MerchantName,
		&v.CustomerID, &state, &v.ClaimedAt, &v.ExpiresAt, &redeemedAt,
		&campaign.MerchantID, &campaign.MinTransactionIDR,
		&participating,
		&dbNow,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Roll back the reserved intent so the key stays reusable (MR14).
			return repository.RedemptionExecutionResult{}, domainerr.ErrResourceNotFound
		}
		segment.NoticeError(err)
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}
	v.State = enum.VoucherState(state)
	v.RedeemedAt = redeemedAt
	campaign.ID = v.CampaignID
	campaign.Title = v.CampaignTitle
	campaign.MerchantName = v.MerchantName

	if err := service.EvaluateRedemptionEligibility(v, campaign, outlet, participating, params.BillAmountIDR, dbNow); err != nil {
		return repository.RedemptionExecutionResult{}, r.persistRejection(ctx, tx, idemRes.RowID, params, v, outlet, dbNow, err)
	}

	return r.commitRedemption(ctx, tx, idemRes.RowID, params, v, outlet, dbNow)
}

func (r RedemptionRepositoryPGSQL) persistRejection(
	ctx context.Context,
	tx pgx.Tx,
	rowID string,
	params repository.RedeemParams,
	v entity.Voucher,
	outlet entity.Outlet,
	now time.Time,
	domainErr error,
) error {
	rejCode := mapRejectionCode(domainErr)
	voucherID := v.ID
	if err := insertActivity(ctx, tx, entity.Activity{
		ID:         "ACT-" + uuid.NewString(),
		ActorID:    params.StaffID,
		MerchantID: pointerOrNil(outlet.MerchantID),
		OutletID:   &outlet.ID,
		Action:     opRedeemVoucher,
		ResourceID: pointerOrNil(voucherID),
		ResultCode: rejCode,
		RequestID:  params.RequestID,
		OccurredAt: now,
	}); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	body, err := json.Marshal(storedRedemptionSnapshot{Code: rejCode})
	if err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := idempotency.Complete(ctx, tx, rowID, idempotency.StoredOutcome{
		ResponseStatus: rejectionHTTPStatus(domainErr),
		ResponseBody:   body,
		ResourceID:     voucherID,
	}); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	return domainErr
}

func (r RedemptionRepositoryPGSQL) commitRedemption(
	ctx context.Context,
	tx pgx.Tx,
	rowID string,
	params repository.RedeemParams,
	v entity.Voucher,
	outlet entity.Outlet,
	dbNow time.Time,
) (repository.RedemptionExecutionResult, error) {
	redemption := entity.Redemption{
		ID:            "R-" + uuid.NewString(),
		VoucherID:     v.ID,
		StaffID:       params.StaffID,
		OutletID:      params.OutletID,
		BillAmountIDR: params.BillAmountIDR,
		RedeemedAt:    dbNow,
	}

	const insertSQL = `
		INSERT INTO redemptions (id, voucher_id, staff_id, outlet_id, bill_amount_idr, redeemed_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	if _, err := tx.Exec(ctx, insertSQL,
		redemption.ID, redemption.VoucherID, redemption.StaffID,
		redemption.OutletID, redemption.BillAmountIDR, redemption.RedeemedAt,
	); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	const updateVoucherSQL = `
		UPDATE vouchers
		SET state = 'REDEEMED', redeemed_at = $2, updated_at = $2
		WHERE id = $1`
	if _, err := tx.Exec(ctx, updateVoucherSQL, redemption.VoucherID, redemption.RedeemedAt); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	voucherID := v.ID
	if err := insertActivity(ctx, tx, entity.Activity{
		ID:         "ACT-" + uuid.NewString(),
		ActorID:    params.StaffID,
		MerchantID: pointerOrNil(outlet.MerchantID),
		OutletID:   &outlet.ID,
		Action:     opRedeemVoucher,
		ResourceID: &voucherID,
		ResultCode: codeRedeemed,
		RequestID:  params.RequestID,
		OccurredAt: dbNow,
	}); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	body, err := json.Marshal(storedRedemptionSnapshot{
		Code:       codeRedeemed,
		Redemption: &redemption,
	})
	if err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := idempotency.Complete(ctx, tx, rowID, idempotency.StoredOutcome{
		ResponseStatus: http.StatusCreated,
		ResponseBody:   body,
		ResourceID:     redemption.ID,
	}); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	return repository.RedemptionExecutionResult{
		Redemption: redemption,
		Replayed:   false,
		ServerTime: dbNow,
	}, nil
}

func replayStoredRedemption(ctx context.Context, tx pgx.Tx, stored *idempotency.StoredOutcome) (repository.RedemptionExecutionResult, error) {
	var snap storedRedemptionSnapshot
	if err := json.Unmarshal(stored.ResponseBody, &snap); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	var now time.Time
	_ = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now)
	if now.IsZero() {
		now = time.Now()
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.RedemptionExecutionResult{}, fmt.Errorf("%w: %w", domainerr.ErrInternal, err)
	}

	if stored.ResponseStatus == http.StatusCreated && snap.Redemption != nil {
		return repository.RedemptionExecutionResult{
			Redemption: *snap.Redemption,
			Replayed:   true,
			ServerTime: now,
		}, nil
	}

	switch snap.Code {
	case codeAlreadyRedeemed:
		return repository.RedemptionExecutionResult{}, domainerr.ErrAlreadyRedeemed
	case codeVoucherExpired:
		return repository.RedemptionExecutionResult{}, domainerr.ErrVoucherExpired
	case codeBelowMinimum:
		return repository.RedemptionExecutionResult{}, domainerr.ErrBelowMinimum
	case codeNotHonoured:
		return repository.RedemptionExecutionResult{}, domainerr.ErrForbidden
	default:
		return repository.RedemptionExecutionResult{}, domainerr.ErrAlreadyRedeemed
	}
}

func rejectionHTTPStatus(domainErr error) int {
	if errors.Is(domainErr, domainerr.ErrBelowMinimum) {
		return http.StatusUnprocessableEntity
	}
	return http.StatusConflict
}

func pointerOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
