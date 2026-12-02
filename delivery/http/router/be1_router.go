package router

import "github.com/SALT-Indonesia/salt-pkg/httpmanager"

// RegisterBE1 wires the campaign catalog and claim endpoints.
// Owned exclusively by BE-1 (branch feat/be1-catalog-claim):
// GET /api/v1/campaigns, GET /api/v1/campaigns/{campaignId},
// POST /api/v1/campaigns/{campaignId}/claims.
func RegisterBE1(server *httpmanager.Server, deps SharedDeps) {
	_ = server
	_ = deps
}
