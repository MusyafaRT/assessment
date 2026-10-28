package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"assessment/backend/internal/config"
	"assessment/backend/internal/handler"
	"assessment/backend/internal/middleware"
	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"
)

// New builds the HTTP router with all routes wired up.
// pool is injected so repository-backed handlers can access the database.
func New(cfg *config.Config, pool *pgxpool.Pool) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	health := handler.NewHealthHandler()

	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, cfg)

	api := r.Group("/api")
	{
		api.GET("/health", health.Health)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", userHandler.Register)
			authGroup.POST("/login", userHandler.Login)
		}

		usersGroup := api.Group("/users")
		usersGroup.Use(middleware.Auth([]byte(cfg.JWTSecret)))
		{
			usersGroup.GET("/me", userHandler.Me)
		}
	}

	return r
}
