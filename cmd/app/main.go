package main

import (
	"context"
	"log"
	"os"
	"strings"

	"goproject/delivery/http/middleware"
	"goproject/delivery/http/router"
	"goproject/pkg/httpresponse"
	"goproject/pkg/validation"
	"goproject/translations"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cast"
	"golang.org/x/text/language"
)

const (
	defaultSessionCookieName  = "fvh_session"
	defaultTrustedOrigins     = "http://localhost:3000"
	defaultVoucherCodeHMACKey = "dev-flash-voucher-hmac-key"
	defaultEnabledModules     = "all"
)

func main() {
	_ = godotenv.Load()

	// Initialize validator at startup
	validation.Init()

	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	if _, err := bundle.LoadMessageFileFS(translations.Files, "errors.en.toml"); err != nil {
		log.Panic(err)
	}
	if _, err := bundle.LoadMessageFileFS(translations.Files, "errors.id.toml"); err != nil {
		log.Panic(err)
	}

	localizer := httpresponse.Localizer{
		EN: i18n.NewLocalizer(bundle, "en"),
		ID: i18n.NewLocalizer(bundle, "id"),
	}

	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE"))
	if err != nil {
		log.Panic(err)
	}
	defer pool.Close()

	lmApp := logmanager.NewApplication(
		logmanager.WithAppName("FlashVoucherHunter"),
	)

	corsAllowedOrigins := strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",")
	corsAllowedMethods := strings.Split(os.Getenv("CORS_ALLOWED_METHODS"), ",")
	corsAllowedHeaders := strings.Split(os.Getenv("CORS_ALLOWED_HEADERS"), ",")
	corsAllowCredentials := cast.ToBool(os.Getenv("CORS_ALLOW_CREDENTIALS"))

	server := httpmanager.NewServer(lmApp)
	server.EnableCORS(corsAllowedOrigins, corsAllowedMethods, corsAllowedHeaders, corsAllowCredentials)
	server.Use(middleware.Localizer(localizer))
	server.Use(middleware.RequestID)

	deps := router.SharedDeps{
		Pool: pool,
		Config: router.Config{
			SessionCookieName:  envOrDefault("SESSION_COOKIE_NAME", defaultSessionCookieName),
			TrustedOrigins:     strings.Split(envOrDefault("TRUSTED_ORIGINS", defaultTrustedOrigins), ","),
			VoucherCodeHMACKey: envOrDefault("VOUCHER_CODE_HMAC_KEY", defaultVoucherCodeHMACKey),
		},
	}

	switch strings.TrimSpace(os.Getenv("ENABLED_MODULES")) {
	case "be1":
		router.RegisterBE1(server, deps)
	case "be2":
		router.RegisterBE2(server, deps)
	default:
		router.RegisterBE1(server, deps)
		router.RegisterBE2(server, deps)
	}

	log.Panic(server.Start())
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
