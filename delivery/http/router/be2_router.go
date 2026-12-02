package router

import (
	"goproject/application/usecase/redemption"
	"goproject/application/usecase/wallet"
	"goproject/delivery/http/redemptionhandler"
	"goproject/delivery/http/wallethandler"
	"goproject/infrastructure/repository/redemptionrepo"
	"goproject/infrastructure/repository/walletrepo"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

// RegisterBE2 wires and registers BE-2 endpoints (wallet, validate, redeem).
func RegisterBE2(server *httpmanager.Server, deps SharedDeps) {
	walletRepo := walletrepo.WalletRepositoryPGSQL{
		Pool: deps.Pool,
	}
	redemptionRepo := redemptionrepo.RedemptionRepositoryPGSQL{
		Pool: deps.Pool,
	}

	walletUC := wallet.UseCase{
		WalletRepository: walletRepo,
	}
	redemptionUC := redemption.UseCase{
		RedemptionRepository: redemptionRepo,
		Hasher:               deps.Hasher,
	}

	server.Handle("/api/v1/me/vouchers", wallethandler.NewListMyVouchersHandler(walletUC))
	server.Handle("/api/v1/merchant/vouchers/validate", redemptionhandler.NewValidateVoucherHandler(redemptionUC, deps.AllowedOrigins))
	server.Handle("/api/v1/merchant/vouchers/{voucherId}/redeem", redemptionhandler.NewRedeemVoucherHandler(redemptionUC, deps.AllowedOrigins))
}
