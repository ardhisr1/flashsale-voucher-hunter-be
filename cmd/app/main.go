package main

import (
	"context"
	"log"
	"os"
	"strings"

	"goproject/application/usecase"
	"goproject/delivery/http/middleware"
	"goproject/delivery/http/router"
	"goproject/delivery/http/samplehandler"
	"goproject/infrastructure/repository/yourrepository"
	"goproject/pkg/httpresponse"
	"goproject/pkg/validation"
	"goproject/pkg/vouchercode"
	"goproject/translations"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cast"
	"golang.org/x/text/language"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	moduleAll = "all"
	moduleBE1 = "be1"
	moduleBE2 = "be2"
)

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func initLocalizer() httpresponse.Localizer {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	if _, err := bundle.LoadMessageFileFS(translations.Files, "errors.en.toml"); err != nil {
		log.Panic(err)
	}
	if _, err := bundle.LoadMessageFileFS(translations.Files, "errors.id.toml"); err != nil {
		log.Panic(err)
	}

	return httpresponse.Localizer{
		EN: i18n.NewLocalizer(bundle, "en"),
		ID: i18n.NewLocalizer(bundle, "id"),
	}
}

func initCipher() *vouchercode.Cipher {
	encKey := strings.TrimSpace(os.Getenv("VOUCHER_CODE_ENC_KEY"))
	if encKey == "" {
		return nil
	}
	cipher, err := vouchercode.NewCipher([]byte(encKey))
	if err != nil {
		log.Panic(err)
	}
	return cipher
}

func main() {
	_ = godotenv.Load()

	validation.Init()
	localizer := initLocalizer()

	dsn := os.Getenv("DATABASE")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Panic(err)
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Panic(err)
	}
	defer pool.Close()

	hasher, err := vouchercode.NewHasher([]byte(envOrDefault("VOUCHER_CODE_HMAC_KEY", vouchercode.DefaultDevHMACKey)))
	if err != nil {
		log.Panic(err)
	}

	yourRepository := yourrepository.YourRepositoryGORM{
		DB: db,
	}
	sampleUseCase := usecase.SampleUseCase{
		YourReadRepository:  yourRepository,
		YourWriteRepository: yourRepository,
	}

	lmApp := logmanager.NewApplication(
		logmanager.WithAppName(envOrDefault("APP_NAME", "flashsale-voucher-hunter-be")),
	)

	corsAllowedOrigins := splitCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))
	corsAllowedMethods := splitCSV(os.Getenv("CORS_ALLOWED_METHODS"))
	corsAllowedHeaders := splitCSV(os.Getenv("CORS_ALLOWED_HEADERS"))
	corsAllowCredentials := cast.ToBool(os.Getenv("CORS_ALLOW_CREDENTIALS"))
	trustedOrigins := splitCSV(envOrDefault("TRUSTED_ORIGINS", "http://localhost:3000"))

	server := httpmanager.NewServer(lmApp)
	server.EnableCORS(corsAllowedOrigins, corsAllowedMethods, corsAllowedHeaders, corsAllowCredentials)
	server.Use(middleware.RequestContext())
	server.Use(middleware.Localizer(localizer))
	server.Use(middleware.SessionAuth(pool))
	server.Handle("/your-entity/{id}", samplehandler.NewGetByIDHandler(sampleUseCase))
	server.Handle("/your-entity", samplehandler.NewCreateHandler(sampleUseCase))

	deps := router.SharedDeps{
		Pool:           pool,
		Hasher:         hasher,
		Cipher:         initCipher(),
		AllowedOrigins: trustedOrigins,
	}

	enabled := strings.ToLower(envOrDefault("ENABLED_MODULES", moduleAll))
	if enabled == moduleAll || enabled == moduleBE1 {
		router.RegisterBE1(server, deps)
	}
	if enabled == moduleAll || enabled == moduleBE2 {
		router.RegisterBE2(server, deps)
	}

	log.Panic(server.Start())
}
