package router

import (
	"goproject/application/usecase/catalog"
	"goproject/application/usecase/claim"
	"goproject/delivery/http/cataloghandler"
	"goproject/delivery/http/claimhandler"
	"goproject/infrastructure/repository/catalogrepo"
	"goproject/infrastructure/repository/claimrepo"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

// RegisterBE1 wires and registers BE-1 endpoints (campaigns, campaign-detail, claims).
func RegisterBE1(server *httpmanager.Server, deps SharedDeps) {
	catalogRepo := catalogrepo.CatalogRepositoryPGSQL{
		Pool: deps.Pool,
	}
	claimRepo := claimrepo.ClaimRepositoryPGSQL{
		Pool:   deps.Pool,
		Hasher: deps.Hasher,
		Cipher: deps.Cipher,
	}

	catalogUC := catalog.UseCase{
		CatalogRepository: catalogRepo,
	}
	claimUC := claim.UseCase{
		ClaimRepository: claimRepo,
	}

	server.Handle("/api/v1/campaigns", cataloghandler.NewListCampaignsHandler(catalogUC))
	server.Handle("/api/v1/campaigns/{campaignId}", cataloghandler.NewGetCampaignHandler(catalogUC))
	server.Handle("/api/v1/campaigns/{campaignId}/claims", claimhandler.NewClaimVoucherHandler(claimUC, deps.AllowedOrigins))
}
