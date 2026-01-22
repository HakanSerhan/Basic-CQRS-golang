package domain

import (
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// User errors
var (
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrWeakPassword    = errors.New("password must be at least 8 characters")
	ErrEmptyName       = errors.New("name cannot be empty")
	ErrUserNotFound    = errors.New("user not found")
	ErrEmailExists     = errors.New("email already exists")
	ErrInvalidPassword = errors.New("invalid password")
)

// UserStatus represents the status of a user
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

// UserRole represents a user role
type UserRole string

const (
	UserRoleCustomer UserRole = "customer"
	UserRoleAdmin    UserRole = "admin"
	UserRoleSeller   UserRole = "seller"
)

// User is the aggregate root for user domain
type User struct {
	*cqrs.BaseAggregate
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Phone        string
	Status       UserStatus
	Roles        []UserRole
	Addresses    []Address
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Address represents a user's address
type Address struct {
	ID         string `json:"id"`
	Label      string `json:"label"` // home, work, etc.
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"is_default"`
}

// NewUser creates a new user
func NewUser(email, password, firstName, lastName string) (*User, error) {
	// Validate email
	if !isValidEmail(email) {
		return nil, ErrInvalidEmail
	}

	// Validate password
	if len(password) < 8 {
		return nil, ErrWeakPassword
	}

	// Validate name
	if firstName == "" {
		return nil, ErrEmptyName
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		BaseAggregate: cqrs.NewBaseAggregate("User"),
		Email:         email,
		PasswordHash:  string(hash),
		FirstName:     firstName,
		LastName:      lastName,
		Status:        UserStatusActive,
		Roles:         []UserRole{UserRoleCustomer},
		Addresses:     make([]Address, 0),
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	// Apply the creation event
	event := NewUserRegisteredEvent(user.GetID(), email, firstName, lastName)
	user.ApplyChange(event, user.Apply)

	return user, nil
}

// NewUserFromID creates a user with a specific ID (for loading from store)
func NewUserFromID(id string) *User {
	return &User{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "User"),
		Addresses:     make([]Address, 0),
		Roles:         make([]UserRole, 0),
	}
}

// Apply applies an event to the user aggregate
func (u *User) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *UserRegisteredEvent:
		u.Email = e.Email
		u.FirstName = e.FirstName
		u.LastName = e.LastName
		u.Status = UserStatusActive
		u.Roles = []UserRole{UserRoleCustomer}
		u.CreatedAt = e.OccurredAt()
		u.UpdatedAt = e.OccurredAt()

	case *ProfileUpdatedEvent:
		if e.FirstName != "" {
			u.FirstName = e.FirstName
		}
		if e.LastName != "" {
			u.LastName = e.LastName
		}
		if e.Phone != "" {
			u.Phone = e.Phone
		}
		u.UpdatedAt = e.OccurredAt()

	case *PasswordChangedEvent:
		u.PasswordHash = e.NewPasswordHash
		u.UpdatedAt = e.OccurredAt()

	case *AddressAddedEvent:
		u.Addresses = append(u.Addresses, Address{
			ID:         e.AddressID,
			Label:      e.Label,
			Street:     e.Street,
			City:       e.City,
			State:      e.State,
			PostalCode: e.PostalCode,
			Country:    e.Country,
			IsDefault:  e.IsDefault,
		})
		u.UpdatedAt = e.OccurredAt()

	case *UserStatusChangedEvent:
		u.Status = UserStatus(e.NewStatus)
		u.UpdatedAt = e.OccurredAt()

	case *RoleAssignedEvent:
		u.Roles = append(u.Roles, UserRole(e.Role))
		u.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// UpdateProfile updates user profile
func (u *User) UpdateProfile(firstName, lastName, phone string) error {
	if firstName == "" && lastName == "" && phone == "" {
		return nil // Nothing to update
	}

	event := NewProfileUpdatedEvent(u.GetID(), firstName, lastName, phone)
	return u.ApplyChange(event, u.Apply)
}

// ChangePassword changes the user's password
func (u *User) ChangePassword(currentPassword, newPassword string) error {
	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidPassword
	}

	// Validate new password
	if len(newPassword) < 8 {
		return ErrWeakPassword
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	event := NewPasswordChangedEvent(u.GetID(), string(hash))
	return u.ApplyChange(event, u.Apply)
}

// AddAddress adds a new address
func (u *User) AddAddress(label, street, city, state, postalCode, country string, isDefault bool) error {
	// If this is set as default, unset other defaults
	if isDefault {
		for i := range u.Addresses {
			u.Addresses[i].IsDefault = false
		}
	}

	event := NewAddressAddedEvent(
		u.GetID(),
		uuid.New().String(),
		label, street, city, state, postalCode, country,
		isDefault,
	)
	return u.ApplyChange(event, u.Apply)
}

// Suspend suspends the user
func (u *User) Suspend(reason string) error {
	if u.Status == UserStatusSuspended {
		return nil
	}

	event := NewUserStatusChangedEvent(u.GetID(), string(UserStatusSuspended), reason)
	return u.ApplyChange(event, u.Apply)
}

// Activate activates the user
func (u *User) Activate() error {
	if u.Status == UserStatusActive {
		return nil
	}

	event := NewUserStatusChangedEvent(u.GetID(), string(UserStatusActive), "")
	return u.ApplyChange(event, u.Apply)
}

// AssignRole assigns a role to the user
func (u *User) AssignRole(role UserRole) error {
	// Check if role already exists
	for _, r := range u.Roles {
		if r == role {
			return nil
		}
	}

	event := NewRoleAssignedEvent(u.GetID(), string(role))
	return u.ApplyChange(event, u.Apply)
}

// VerifyPassword verifies if the provided password matches
func (u *User) VerifyPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// FullName returns the user's full name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(role UserRole) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// GetDefaultAddress returns the user's default address
func (u *User) GetDefaultAddress() *Address {
	for i, addr := range u.Addresses {
		if addr.IsDefault {
			return &u.Addresses[i]
		}
	}
	if len(u.Addresses) > 0 {
		return &u.Addresses[0]
	}
	return nil
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(email)
}


