package services

import (
	"context"
	"errors"
	"nextrade-engine/internal/api/auth"
	"nextrade-engine/internal/api/dto"
	"nextrade-engine/internal/api/models"
	"nextrade-engine/internal/api/repository"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterUserRequest) (*dto.CreateUserResponse, error)
	Login(ctx context.Context, req dto.LoginUserRequest) (*dto.LoginResponse, error)
	GetProfile(ctx context.Context, userID uint) (*models.User, error)
}

type authService struct {
	user  repository.UserRepository
	token *auth.TokenManager

	dummyHash []byte
}

func (a *authService) GetProfile(ctx context.Context, userID uint) (*models.User, error) {
	user, err := a.user.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrUserNotFound
	}
	return user, err
}

func (a *authService) Login(ctx context.Context, req dto.LoginUserRequest) (*dto.LoginResponse, error) {
	user, err := a.user.GetUserByUsername(ctx, normalizeEmail(req.Username))
	if errors.Is(err, repository.ErrUserNotFound) {
		_ = bcrypt.CompareHashAndPassword(a.dummyHash, []byte(req.Password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := a.token.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(a.token.TTL().Seconds()),
	}, nil
}

func (a *authService) Register(ctx context.Context, req dto.RegisterUserRequest) (*dto.CreateUserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     strings.TrimSpace(req.Name),
		Email:    normalizeEmail(req.Email),
		Password: string(hash),
		Username: strings.TrimSpace(req.Username),
	}

	if err := a.user.CreateUser(ctx, user); err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	return &dto.CreateUserResponse{
		Name:      user.Name,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Local().String(),
	}, nil
}

func NewAuthService(user repository.UserRepository, token *auth.TokenManager) (AuthService, error) {
	dummayHash, err := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return &authService{
		user:      user,
		token:     token,
		dummyHash: dummayHash,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
