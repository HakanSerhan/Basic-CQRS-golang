package commands

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/errors"
	"github.com/ecommerce-cqrs/pkg/middleware"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

// LoginCommand represents a command to login
type LoginCommand struct {
	cqrs.BaseCommand
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// NewLoginCommand creates a new LoginCommand
func NewLoginCommand(email, password string) *LoginCommand {
	return &LoginCommand{
		BaseCommand: cqrs.NewBaseCommand("Login"),
		Email:       email,
		Password:    password,
	}
}

// Validate validates the command
func (c *LoginCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// LoginResult represents the result of a login command
type LoginResult struct {
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// LoginHandler handles LoginCommand
type LoginHandler struct {
	userRepo domain.UserRepository
	jwtAuth  *middleware.JWTAuth
}

// NewLoginHandler creates a new LoginHandler
func NewLoginHandler(userRepo domain.UserRepository, jwtAuth *middleware.JWTAuth) *LoginHandler {
	return &LoginHandler{
		userRepo: userRepo,
		jwtAuth:  jwtAuth,
	}
}

// Handle handles the command
func (h *LoginHandler) Handle(ctx context.Context, cmd *LoginCommand) (*LoginResult, error) {
	// Get user by email
	user, err := h.userRepo.GetByEmail(ctx, cmd.Email)
	if err != nil {
		return nil, errors.Unauthorized("invalid credentials")
	}

	// Check status
	if user.Status != domain.UserStatusActive {
		return nil, errors.Forbidden("account is not active")
	}

	// Verify password
	if !user.VerifyPassword(cmd.Password) {
		return nil, errors.Unauthorized("invalid credentials")
	}

	// Convert roles to strings
	roles := make([]string, len(user.Roles))
	for i, r := range user.Roles {
		roles[i] = string(r)
	}

	// Generate tokens
	accessToken, err := h.jwtAuth.GenerateAccessToken(user.GetID(), user.Email, roles)
	if err != nil {
		return nil, errors.Internal("failed to generate access token", err)
	}

	refreshToken, err := h.jwtAuth.GenerateRefreshToken(user.GetID())
	if err != nil {
		return nil, errors.Internal("failed to generate refresh token", err)
	}

	return &LoginResult{
		UserID:       user.GetID(),
		Email:        user.Email,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(15 * time.Minute),
	}, nil
}

// RefreshTokenCommand represents a command to refresh tokens
type RefreshTokenCommand struct {
	cqrs.BaseCommand
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// NewRefreshTokenCommand creates a new RefreshTokenCommand
func NewRefreshTokenCommand(refreshToken string) *RefreshTokenCommand {
	return &RefreshTokenCommand{
		BaseCommand:  cqrs.NewBaseCommand("RefreshToken"),
		RefreshToken: refreshToken,
	}
}

// Validate validates the command
func (c *RefreshTokenCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// RefreshTokenHandler handles RefreshTokenCommand
type RefreshTokenHandler struct {
	userRepo domain.UserRepository
	jwtAuth  *middleware.JWTAuth
}

// NewRefreshTokenHandler creates a new RefreshTokenHandler
func NewRefreshTokenHandler(userRepo domain.UserRepository, jwtAuth *middleware.JWTAuth) *RefreshTokenHandler {
	return &RefreshTokenHandler{
		userRepo: userRepo,
		jwtAuth:  jwtAuth,
	}
}

// Handle handles the command
func (h *RefreshTokenHandler) Handle(ctx context.Context, cmd *RefreshTokenCommand) (*LoginResult, error) {
	// Validate refresh token
	claims, err := h.jwtAuth.ValidateToken(cmd.RefreshToken)
	if err != nil {
		return nil, errors.Unauthorized("invalid refresh token")
	}

	// Get user
	user, err := h.userRepo.GetByID(ctx, claims.Subject)
	if err != nil {
		return nil, errors.NotFound("user")
	}

	// Check status
	if user.Status != domain.UserStatusActive {
		return nil, errors.Forbidden("account is not active")
	}

	// Convert roles to strings
	roles := make([]string, len(user.Roles))
	for i, r := range user.Roles {
		roles[i] = string(r)
	}

	// Generate new tokens
	accessToken, err := h.jwtAuth.GenerateAccessToken(user.GetID(), user.Email, roles)
	if err != nil {
		return nil, errors.Internal("failed to generate access token", err)
	}

	refreshToken, err := h.jwtAuth.GenerateRefreshToken(user.GetID())
	if err != nil {
		return nil, errors.Internal("failed to generate refresh token", err)
	}

	return &LoginResult{
		UserID:       user.GetID(),
		Email:        user.Email,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(15 * time.Minute),
	}, nil
}


