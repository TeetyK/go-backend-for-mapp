package http

import (
	"go-backend-for-mapp/internal/config"
	"go-backend-for-mapp/internal/infrastructure/jwt"
	"go-backend-for-mapp/internal/infrastructure/repositories"
	"go-backend-for-mapp/internal/interfaces/http/handlers"
	"go-backend-for-mapp/internal/interfaces/http/middleware"
	"go-backend-for-mapp/internal/usecase"

	"github.com/gin-gonic/gin"
)

type Container struct {
	AuthHandler  *handlers.AuthHandler
	BankingHandler *handlers.BankingHandler
}

func SetupRouter(cfg *config.Config) *gin.Engine {
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "dev-secret-change-me"
	}
	jwtSvc := jwt.New(cfg.JWTSecret, cfg.JWTExpiry, "go-backend-for-mapp")

	authRepo := repositories.NewAuthRepositoryImpl(jwtSvc)
	bankingRepo := repositories.NewBankingRepositoryImpl()

	authUC := usecase.NewAuthUseCase(authRepo)
	bankingUC := usecase.NewBankingUseCase(bankingRepo)

	container := Container{
		AuthHandler:   handlers.NewAuthHandler(authUC),
		BankingHandler: handlers.NewBankingHandler(bankingUC),
	}

	router := gin.Default()

	router.Use(corsMiddleware(cfg.CORSOrigins))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/login", container.AuthHandler.Login)
			auth.POST("/register", container.AuthHandler.Register)
			auth.POST("/logout", middleware.Auth(jwtSvc), container.AuthHandler.Logout)
			auth.GET("/me", middleware.Auth(jwtSvc), container.AuthHandler.Me)
		}

		banking := v1.Group("/banking", middleware.Auth(jwtSvc))
		{
			banking.GET("/accounts", container.BankingHandler.GetAccounts)
			banking.GET("/accounts/:account_id/transactions", container.BankingHandler.GetTransactions)
			banking.POST("/transfers", container.BankingHandler.Transfer)
		}
	}

	return router
}

func corsMiddleware(origins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origins)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
