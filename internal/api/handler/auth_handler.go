package handler

import (
	"log"
	"net/http"
	"nextrade-engine/internal/api/dto"
	"nextrade-engine/internal/api/middlewares"
	"nextrade-engine/internal/api/services"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authServices services.AuthService
	tokenTTL     time.Duration
}

func NewAuthHandler(authServices services.AuthService, tokenTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		authServices: authServices,
		tokenTTL:     tokenTTL,
	}
}

// POST /api/v1/auth/register
func (handler *AuthHandler) RegisterUser(c *gin.Context) {
	var req dto.RegisterUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request body is invalid"})
		return
	}

	user, err := handler.authServices.Register(c.Request.Context(), req)
	if err != nil {
		if err == services.ErrEmailTaken {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		log.Printf("register failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, &dto.CreateUserResponse{
		Name:      user.Name,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	})
}

// POST /api/v1/auth/login
func (handler *AuthHandler) LoginUser(c *gin.Context) {
	var req dto.LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := handler.authServices.Login(c.Request.Context(), req)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		log.Printf("login failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken: user.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   user.ExpiresIn,
	})
}

// GET /api/v1/auth/me
func (handler *AuthHandler) Me(c *gin.Context) {
	userID := c.GetUint(middlewares.ContextUserID)

	user, err := handler.authServices.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if err == services.ErrUserNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		log.Printf("get profile failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, &dto.GetProfileResponse{
		Name:      user.Name,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
	})
}
