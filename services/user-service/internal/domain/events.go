package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// Event types
const (
	EventUserRegistered     = "UserRegistered"
	EventProfileUpdated     = "ProfileUpdated"
	EventPasswordChanged    = "PasswordChanged"
	EventAddressAdded       = "AddressAdded"
	EventUserStatusChanged  = "UserStatusChanged"
	EventRoleAssigned       = "RoleAssigned"
)

// UserRegisteredEvent is published when a new user registers
type UserRegisteredEvent struct {
	cqrs.BaseEvent
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// NewUserRegisteredEvent creates a new UserRegisteredEvent
func NewUserRegisteredEvent(userID, email, firstName, lastName string) *UserRegisteredEvent {
	return &UserRegisteredEvent{
		BaseEvent: cqrs.NewBaseEvent(userID, "User", EventUserRegistered, 0),
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
	}
}

// ProfileUpdatedEvent is published when a user's profile is updated
type ProfileUpdatedEvent struct {
	cqrs.BaseEvent
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// NewProfileUpdatedEvent creates a new ProfileUpdatedEvent
func NewProfileUpdatedEvent(userID, firstName, lastName, phone string) *ProfileUpdatedEvent {
	return &ProfileUpdatedEvent{
		BaseEvent: cqrs.NewBaseEvent(userID, "User", EventProfileUpdated, 0),
		FirstName: firstName,
		LastName:  lastName,
		Phone:     phone,
	}
}

// PasswordChangedEvent is published when a user changes their password
type PasswordChangedEvent struct {
	cqrs.BaseEvent
	NewPasswordHash string `json:"new_password_hash"`
}

// NewPasswordChangedEvent creates a new PasswordChangedEvent
func NewPasswordChangedEvent(userID, newPasswordHash string) *PasswordChangedEvent {
	return &PasswordChangedEvent{
		BaseEvent:       cqrs.NewBaseEvent(userID, "User", EventPasswordChanged, 0),
		NewPasswordHash: newPasswordHash,
	}
}

// AddressAddedEvent is published when a user adds an address
type AddressAddedEvent struct {
	cqrs.BaseEvent
	AddressID  string `json:"address_id"`
	Label      string `json:"label"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"is_default"`
}

// NewAddressAddedEvent creates a new AddressAddedEvent
func NewAddressAddedEvent(userID, addressID, label, street, city, state, postalCode, country string, isDefault bool) *AddressAddedEvent {
	return &AddressAddedEvent{
		BaseEvent:  cqrs.NewBaseEvent(userID, "User", EventAddressAdded, 0),
		AddressID:  addressID,
		Label:      label,
		Street:     street,
		City:       city,
		State:      state,
		PostalCode: postalCode,
		Country:    country,
		IsDefault:  isDefault,
	}
}

// UserStatusChangedEvent is published when a user's status changes
type UserStatusChangedEvent struct {
	cqrs.BaseEvent
	NewStatus string `json:"new_status"`
	Reason    string `json:"reason,omitempty"`
}

// NewUserStatusChangedEvent creates a new UserStatusChangedEvent
func NewUserStatusChangedEvent(userID, newStatus, reason string) *UserStatusChangedEvent {
	return &UserStatusChangedEvent{
		BaseEvent: cqrs.NewBaseEvent(userID, "User", EventUserStatusChanged, 0),
		NewStatus: newStatus,
		Reason:    reason,
	}
}

// RoleAssignedEvent is published when a role is assigned to a user
type RoleAssignedEvent struct {
	cqrs.BaseEvent
	Role string `json:"role"`
}

// NewRoleAssignedEvent creates a new RoleAssignedEvent
func NewRoleAssignedEvent(userID, role string) *RoleAssignedEvent {
	return &RoleAssignedEvent{
		BaseEvent: cqrs.NewBaseEvent(userID, "User", EventRoleAssigned, 0),
		Role:      role,
	}
}

// RegisterUserEvents registers all user events with the registry
func RegisterUserEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventUserRegistered, func() cqrs.Event {
		return &UserRegisteredEvent{}
	})
	registry.Register(EventProfileUpdated, func() cqrs.Event {
		return &ProfileUpdatedEvent{}
	})
	registry.Register(EventPasswordChanged, func() cqrs.Event {
		return &PasswordChangedEvent{}
	})
	registry.Register(EventAddressAdded, func() cqrs.Event {
		return &AddressAddedEvent{}
	})
	registry.Register(EventUserStatusChanged, func() cqrs.Event {
		return &UserStatusChangedEvent{}
	})
	registry.Register(EventRoleAssigned, func() cqrs.Event {
		return &RoleAssignedEvent{}
	})
}

// UserReadModel represents the read model for a user
type UserReadModel struct {
	ID        string     `json:"id" bson:"_id"`
	UserID    string     `json:"user_id" bson:"user_id"`
	Email     string     `json:"email" bson:"email"`
	FirstName string     `json:"first_name" bson:"first_name"`
	LastName  string     `json:"last_name" bson:"last_name"`
	Phone     string     `json:"phone,omitempty" bson:"phone,omitempty"`
	Status    string     `json:"status" bson:"status"`
	Roles     []string   `json:"roles" bson:"roles"`
	Addresses []Address  `json:"addresses,omitempty" bson:"addresses,omitempty"`
	CreatedAt time.Time  `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" bson:"updated_at"`
}


