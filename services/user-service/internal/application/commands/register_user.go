package commands

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/errors"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

// RegisterUserCommand represents a command to register a new user
type RegisterUserCommand struct {
	cqrs.BaseCommand
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string `json:"last_name" validate:"required,min=1,max=100"`
}

// NewRegisterUserCommand creates a new RegisterUserCommand
func NewRegisterUserCommand(email, password, firstName, lastName string) *RegisterUserCommand {
	return &RegisterUserCommand{
		BaseCommand: cqrs.NewBaseCommand("RegisterUser"),
		Email:       email,
		Password:    password,
		FirstName:   firstName,
		LastName:    lastName,
	}
}

// Validate validates the command
func (c *RegisterUserCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// RegisterUserHandler handles RegisterUserCommand
type RegisterUserHandler struct {
	userRepo domain.UserRepository
}

// NewRegisterUserHandler creates a new RegisterUserHandler
func NewRegisterUserHandler(userRepo domain.UserRepository) *RegisterUserHandler {
	return &RegisterUserHandler{userRepo: userRepo}
}

// Handle handles the command
func (h *RegisterUserHandler) Handle(ctx context.Context, cmd *RegisterUserCommand) (*cqrs.CommandResult, error) {
	// Check if user already exists
	exists, err := h.userRepo.Exists(ctx, cmd.Email)
	if err != nil {
		return nil, errors.Internal("failed to check user existence", err)
	}
	if exists {
		return nil, errors.AlreadyExists("user with this email")
	}

	// Create new user
	user, err := domain.NewUser(cmd.Email, cmd.Password, cmd.FirstName, cmd.LastName)
	if err != nil {
		return nil, errors.InvalidInput(err.Error())
	}

	// Save user
	if err := h.userRepo.Save(ctx, user); err != nil {
		return nil, errors.Internal("failed to save user", err)
	}

	return cqrs.NewSuccessResultWithData(user.GetID(), user.GetVersion(), map[string]any{
		"user_id": user.GetID(),
		"email":   user.Email,
	}), nil
}

// UpdateProfileCommand represents a command to update user profile
type UpdateProfileCommand struct {
	cqrs.BaseCommand
	UserID    string `json:"user_id" validate:"required,uuid"`
	FirstName string `json:"first_name,omitempty" validate:"omitempty,min=1,max=100"`
	LastName  string `json:"last_name,omitempty" validate:"omitempty,min=1,max=100"`
	Phone     string `json:"phone,omitempty" validate:"omitempty,min=10,max=20"`
}

// NewUpdateProfileCommand creates a new UpdateProfileCommand
func NewUpdateProfileCommand(userID, firstName, lastName, phone string) *UpdateProfileCommand {
	return &UpdateProfileCommand{
		BaseCommand: cqrs.NewBaseCommand("UpdateProfile"),
		UserID:      userID,
		FirstName:   firstName,
		LastName:    lastName,
		Phone:       phone,
	}
}

// Validate validates the command
func (c *UpdateProfileCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// UpdateProfileHandler handles UpdateProfileCommand
type UpdateProfileHandler struct {
	userRepo domain.UserRepository
}

// NewUpdateProfileHandler creates a new UpdateProfileHandler
func NewUpdateProfileHandler(userRepo domain.UserRepository) *UpdateProfileHandler {
	return &UpdateProfileHandler{userRepo: userRepo}
}

// Handle handles the command
func (h *UpdateProfileHandler) Handle(ctx context.Context, cmd *UpdateProfileCommand) (*cqrs.CommandResult, error) {
	// Load user
	user, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return nil, errors.NotFound("user")
	}

	// Update profile
	if err := user.UpdateProfile(cmd.FirstName, cmd.LastName, cmd.Phone); err != nil {
		return nil, errors.InvalidInput(err.Error())
	}

	// Save user
	if err := h.userRepo.Save(ctx, user); err != nil {
		return nil, errors.Internal("failed to save user", err)
	}

	return cqrs.NewSuccessResult(user.GetID(), user.GetVersion()), nil
}

// ChangePasswordCommand represents a command to change password
type ChangePasswordCommand struct {
	cqrs.BaseCommand
	UserID          string `json:"user_id" validate:"required,uuid"`
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// NewChangePasswordCommand creates a new ChangePasswordCommand
func NewChangePasswordCommand(userID, currentPassword, newPassword string) *ChangePasswordCommand {
	return &ChangePasswordCommand{
		BaseCommand:     cqrs.NewBaseCommand("ChangePassword"),
		UserID:          userID,
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	}
}

// Validate validates the command
func (c *ChangePasswordCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// ChangePasswordHandler handles ChangePasswordCommand
type ChangePasswordHandler struct {
	userRepo domain.UserRepository
}

// NewChangePasswordHandler creates a new ChangePasswordHandler
func NewChangePasswordHandler(userRepo domain.UserRepository) *ChangePasswordHandler {
	return &ChangePasswordHandler{userRepo: userRepo}
}

// Handle handles the command
func (h *ChangePasswordHandler) Handle(ctx context.Context, cmd *ChangePasswordCommand) (*cqrs.CommandResult, error) {
	// Load user
	user, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return nil, errors.NotFound("user")
	}

	// Change password
	if err := user.ChangePassword(cmd.CurrentPassword, cmd.NewPassword); err != nil {
		if err == domain.ErrInvalidPassword {
			return nil, errors.Unauthorized("invalid current password")
		}
		return nil, errors.InvalidInput(err.Error())
	}

	// Save user
	if err := h.userRepo.Save(ctx, user); err != nil {
		return nil, errors.Internal("failed to save user", err)
	}

	return cqrs.NewSuccessResult(user.GetID(), user.GetVersion()), nil
}

// AddAddressCommand represents a command to add an address
type AddAddressCommand struct {
	cqrs.BaseCommand
	UserID     string `json:"user_id" validate:"required,uuid"`
	Label      string `json:"label" validate:"required,min=1,max=50"`
	Street     string `json:"street" validate:"required,min=1,max=200"`
	City       string `json:"city" validate:"required,min=1,max=100"`
	State      string `json:"state" validate:"required,min=1,max=100"`
	PostalCode string `json:"postal_code" validate:"required,min=1,max=20"`
	Country    string `json:"country" validate:"required,min=2,max=100"`
	IsDefault  bool   `json:"is_default"`
}

// NewAddAddressCommand creates a new AddAddressCommand
func NewAddAddressCommand(userID, label, street, city, state, postalCode, country string, isDefault bool) *AddAddressCommand {
	return &AddAddressCommand{
		BaseCommand: cqrs.NewBaseCommand("AddAddress"),
		UserID:      userID,
		Label:       label,
		Street:      street,
		City:        city,
		State:       state,
		PostalCode:  postalCode,
		Country:     country,
		IsDefault:   isDefault,
	}
}

// Validate validates the command
func (c *AddAddressCommand) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return errors.ValidationError(formatValidationErrors(err))
	}
	return nil
}

// AddAddressHandler handles AddAddressCommand
type AddAddressHandler struct {
	userRepo domain.UserRepository
}

// NewAddAddressHandler creates a new AddAddressHandler
func NewAddAddressHandler(userRepo domain.UserRepository) *AddAddressHandler {
	return &AddAddressHandler{userRepo: userRepo}
}

// Handle handles the command
func (h *AddAddressHandler) Handle(ctx context.Context, cmd *AddAddressCommand) (*cqrs.CommandResult, error) {
	// Load user
	user, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return nil, errors.NotFound("user")
	}

	// Add address
	if err := user.AddAddress(cmd.Label, cmd.Street, cmd.City, cmd.State, cmd.PostalCode, cmd.Country, cmd.IsDefault); err != nil {
		return nil, errors.InvalidInput(err.Error())
	}

	// Save user
	if err := h.userRepo.Save(ctx, user); err != nil {
		return nil, errors.Internal("failed to save user", err)
	}

	return cqrs.NewSuccessResult(user.GetID(), user.GetVersion()), nil
}

// formatValidationErrors formats validation errors to a map
func formatValidationErrors(err error) map[string]string {
	details := make(map[string]string)
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrs {
			details[e.Field()] = fmt.Sprintf("failed on '%s' validation", e.Tag())
		}
	}
	return details
}


