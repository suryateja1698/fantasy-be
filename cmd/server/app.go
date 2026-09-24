package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	httptransport "github.com/go-kit/kit/transport/http"
	kitlog "github.com/go-kit/log"
	"github.com/joho/godotenv"
	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/middleware"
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
	err = db.AutoMigrate(
		&models.User{},
		&models.Session{},
		&models.RealTeam{},
		&models.Player{},
		&models.Gameweek{},
		&models.Fixture{},
		&models.PlayerGameweekStat{},
	)
	if err != nil {
		logger.Log("msg", "Failed to run migrations", "err", err)
		os.Exit(1)
	}

	return db
}

func InitRoutes(db *gorm.DB, logger kitlog.Logger) http.Handler {
	userRepo := repositories.NewUserRepository(db)
	gameRepo := repositories.NewGameRepository(db)

	userService := services.NewUserService(userRepo, logger)
	gameService := services.NewGameService(gameRepo, logger)

	userEndpoints := endpoint.MakeUserEndpoints(userService)
	gameEndpoints := endpoint.MakeGameEndpoints(gameService)

	options := []httptransport.ServerOption{
		httptransport.ServerErrorEncoder(func(ctx context.Context, err error, w http.ResponseWriter) {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": err.Error(),
			})
		}),
	}

	// Routes
	r := gin.Default()

	// CORS config (for frontend integration)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000") // Frontend URL
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	api := r.Group("/api")
	transport.MakeUserHTTPHandler(api, userEndpoints, options)

	gameAPI := api.Group("/game")
	gameAPI.Use(middleware.AuthMiddleware())
	transport.MakeGameHTTPHandler(gameAPI, gameEndpoints, options)

	// Protected user endpoints
	protectedUserAPI := api.Group("/users")
	protectedUserAPI.Use(middleware.AuthMiddleware())
	protectedUserAPI.GET("/me", func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		
		// Fetch user from DB directly or use the service
		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	})

	// Admin API setup
	adminRepo := repositories.NewAdminRepository(db)
	adminService := services.NewAdminService(adminRepo, logger)
	adminEndpoints := endpoint.MakeAdminEndpoints(adminService)

	adminAPI := api.Group("/admin")
	adminAPI.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())

	transport.MakeAdminHTTPHandler(adminAPI, adminEndpoints, options)

	return r
}
