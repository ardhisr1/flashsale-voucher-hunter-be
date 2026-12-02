package main

import (
	"log"
	"os"
	"strings"

	"goproject/application/usecase"
	"goproject/delivery/http/middleware"
	"goproject/delivery/http/samplehandler"
	"goproject/infrastructure/repository/yourrepository"
	"goproject/pkg/httpresponse"
	"goproject/pkg/validation"
	"goproject/translations"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/joho/godotenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cast"
	"golang.org/x/text/language"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE")), &gorm.Config{})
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
		logmanager.WithAppName("CIAM"),
	)

	corsAllowedOrigins := strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",")
	corsAllowedMethods := strings.Split(os.Getenv("CORS_ALLOWED_METHODS"), ",")
	corsAllowedHeaders := strings.Split(os.Getenv("CORS_ALLOWED_HEADERS"), ",")
	corsAllowCredentials := cast.ToBool(os.Getenv("CORS_ALLOW_CREDENTIALS"))

	server := httpmanager.NewServer(lmApp)
	server.EnableCORS(corsAllowedOrigins, corsAllowedMethods, corsAllowedHeaders, corsAllowCredentials)
	server.Use(middleware.Localizer(localizer))
	server.Handle("/your-entity/{id}", samplehandler.NewGetByIDHandler(sampleUseCase))
	server.Handle("/your-entity", samplehandler.NewCreateHandler(sampleUseCase))

	log.Panic(server.Start())
}
