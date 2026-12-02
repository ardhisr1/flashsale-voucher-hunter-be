package router

import "github.com/jackc/pgx/v5/pgxpool"

// Config carries runtime settings resolved from environment in cmd/app.
type Config struct {
	SessionCookieName  string
	TrustedOrigins     []string
	VoucherCodeHMACKey string
}

// SharedDeps bundles the infrastructure handles shared by both BE routers.
// The localizer middleware is applied server-wide in cmd/app, so routers
// only need the pool and configuration.
type SharedDeps struct {
	Pool   *pgxpool.Pool
	Config Config
}
