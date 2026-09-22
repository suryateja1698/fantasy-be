package main

import (
	"net/http"
	"os"

	kitlog "github.com/go-kit/log"
	"github.com/joho/godotenv"
	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/models"
	"github.com/suryateja1698/fantasy-be/pkg/repositories"
	"github.com/suryateja1698/fantasy-be/pkg/services"
	"github.com/suryateja1698/fantasy-be/pkg/transport"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitLogger() kitlog.Logger {
	logger := kitlog.NewJSONLogger(os.Stderr)
	logger = kitlog.With(logger, "ts", kitlog.DefaultTimestampUTC)
	logger = kitlog.With(logger, "caller", kitlog.DefaultCaller)
	return logger
}

func InitDB(logger kitlog.Logger) *gorm.DB {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		logger.Log("msg", "No .env file found or error loading it", "err", err)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=fantasy_db port=5432 sslmode=disable TimeZone=UTC"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log("msg", "Failed to connect to database", "err", err)
		os.Exit(1)
	}

	// AutoMigrate
	logger.Log("msg", "Running database migrations")
	err = db.AutoMigrate(&models.User{}, &models.Session{})
	if err != nil {
		logger.Log("msg", "Failed to run migrations", "err", err)
		os.Exit(1)
	}

	return db
}

func InitRoutes(db *gorm.DB, logger kitlog.Logger) http.Handler {
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo, logger)
	userEndpoints := endpoint.MakeUserEndpoints(userService)
	return transport.MakeHTTPHandler(userEndpoints, logger)
}
