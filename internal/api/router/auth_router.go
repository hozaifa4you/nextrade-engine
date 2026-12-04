package router

import (
	"net/http"
	"nextrade-engine/internal/api/auth"
	"nextrade-engine/internal/api/handler"
	"nextrade-engine/internal/api/middlewares"

	"github.com/gin-gonic/gin"
)

func New(authHandler *handler.AuthHandler, token *auth.TokenManager) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.POST("/register", authHandler.RegisterUser)
	api.POST("/login", authHandler.LoginUser)

	protected := api.Group("")
	protected.Use(middlewares.Auth(token))
	protected.GET("/me", authHandler.Me)

	return r
}
