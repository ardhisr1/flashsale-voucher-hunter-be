package router

import "github.com/SALT-Indonesia/salt-pkg/httpmanager"

// RegisterBE2 wires the customer wallet and merchant redemption endpoints.
// Owned exclusively by BE-2 (branch feat/be2-wallet-redemption):
// GET /api/v1/me/vouchers, POST /api/v1/merchant/vouchers/validate,
// POST /api/v1/merchant/vouchers/{voucherId}/redeem.
func RegisterBE2(server *httpmanager.Server, deps SharedDeps) {
	_ = server
	_ = deps
}
