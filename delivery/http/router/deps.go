package router

import (
	"goproject/pkg/vouchercode"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SharedDeps contains Phase 0 shared infrastructure dependencies passed to isolated BE routers.
type SharedDeps struct {
	Pool           *pgxpool.Pool
	Hasher         *vouchercode.Hasher
	Cipher         *vouchercode.Cipher
	AllowedOrigins []string
}
