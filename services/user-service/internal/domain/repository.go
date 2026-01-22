package domain

import (
	"context"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// UserRepository is the write-side repository for users
type UserRepository interface {
	// Save saves a user aggregate
	Save(ctx context.Context, user *User) error
	// GetByID loads a user by ID
	GetByID(ctx context.Context, id string) (*User, error)
	// GetByEmail loads a user by email
	GetByEmail(ctx context.Context, email string) (*User, error)
	// Exists checks if a user with the given email exists
	Exists(ctx context.Context, email string) (bool, error)
}

// UserReadRepository is the read-side repository for users
type UserReadRepository interface {
	// GetByID gets a user read model by ID
	GetByID(ctx context.Context, id string) (*UserReadModel, error)
	// GetByEmail gets a user read model by email
	GetByEmail(ctx context.Context, email string) (*UserReadModel, error)
	// List lists users with pagination
	List(ctx context.Context, pagination cqrs.Pagination, filters UserFilters) (*cqrs.PaginatedResult[UserReadModel], error)
	// Search searches users
	Search(ctx context.Context, query string, pagination cqrs.Pagination) (*cqrs.PaginatedResult[UserReadModel], error)
	// Save saves a user read model (for projections)
	Save(ctx context.Context, user *UserReadModel) error
	// Update updates a user read model
	Update(ctx context.Context, userID string, updates map[string]interface{}) error
	// Delete deletes a user read model
	Delete(ctx context.Context, userID string) error
}

// UserFilters represents filters for listing users
type UserFilters struct {
	Status   string   `json:"status,omitempty"`
	Roles    []string `json:"roles,omitempty"`
	FromDate string   `json:"from_date,omitempty"`
	ToDate   string   `json:"to_date,omitempty"`
}

// UserProjection projects user events to the read model
type UserProjection struct {
	readRepo UserReadRepository
}

// NewUserProjection creates a new user projection
func NewUserProjection(readRepo UserReadRepository) *UserProjection {
	return &UserProjection{readRepo: readRepo}
}

// ProjectionName returns the projection name
func (p *UserProjection) ProjectionName() string {
	return "user-projection"
}

// SupportedEvents returns the event types this projection handles
func (p *UserProjection) SupportedEvents() []string {
	return []string{
		EventUserRegistered,
		EventProfileUpdated,
		EventPasswordChanged,
		EventAddressAdded,
		EventUserStatusChanged,
		EventRoleAssigned,
	}
}

// Handle handles an event
func (p *UserProjection) Handle(ctx context.Context, event cqrs.Event) error {
	switch e := event.(type) {
	case *UserRegisteredEvent:
		return p.handleUserRegistered(ctx, e)
	case *ProfileUpdatedEvent:
		return p.handleProfileUpdated(ctx, e)
	case *AddressAddedEvent:
		return p.handleAddressAdded(ctx, e)
	case *UserStatusChangedEvent:
		return p.handleStatusChanged(ctx, e)
	case *RoleAssignedEvent:
		return p.handleRoleAssigned(ctx, e)
	}
	return nil
}

func (p *UserProjection) handleUserRegistered(ctx context.Context, e *UserRegisteredEvent) error {
	user := &UserReadModel{
		UserID:    e.AggregateID(),
		Email:     e.Email,
		FirstName: e.FirstName,
		LastName:  e.LastName,
		Status:    string(UserStatusActive),
		Roles:     []string{string(UserRoleCustomer)},
		Addresses: make([]Address, 0),
		CreatedAt: e.OccurredAt(),
		UpdatedAt: e.OccurredAt(),
	}
	return p.readRepo.Save(ctx, user)
}

func (p *UserProjection) handleProfileUpdated(ctx context.Context, e *ProfileUpdatedEvent) error {
	updates := make(map[string]interface{})
	if e.FirstName != "" {
		updates["first_name"] = e.FirstName
	}
	if e.LastName != "" {
		updates["last_name"] = e.LastName
	}
	if e.Phone != "" {
		updates["phone"] = e.Phone
	}
	updates["updated_at"] = e.OccurredAt()
	return p.readRepo.Update(ctx, e.AggregateID(), updates)
}

func (p *UserProjection) handleAddressAdded(ctx context.Context, e *AddressAddedEvent) error {
	user, err := p.readRepo.GetByID(ctx, e.AggregateID())
	if err != nil {
		return err
	}

	// If new address is default, unset others
	if e.IsDefault {
		for i := range user.Addresses {
			user.Addresses[i].IsDefault = false
		}
	}

	user.Addresses = append(user.Addresses, Address{
		ID:         e.AddressID,
		Label:      e.Label,
		Street:     e.Street,
		City:       e.City,
		State:      e.State,
		PostalCode: e.PostalCode,
		Country:    e.Country,
		IsDefault:  e.IsDefault,
	})
	user.UpdatedAt = e.OccurredAt()

	return p.readRepo.Save(ctx, user)
}

func (p *UserProjection) handleStatusChanged(ctx context.Context, e *UserStatusChangedEvent) error {
	updates := map[string]interface{}{
		"status":     e.NewStatus,
		"updated_at": e.OccurredAt(),
	}
	return p.readRepo.Update(ctx, e.AggregateID(), updates)
}

func (p *UserProjection) handleRoleAssigned(ctx context.Context, e *RoleAssignedEvent) error {
	user, err := p.readRepo.GetByID(ctx, e.AggregateID())
	if err != nil {
		return err
	}

	// Check if role already exists
	for _, r := range user.Roles {
		if r == e.Role {
			return nil
		}
	}

	user.Roles = append(user.Roles, e.Role)
	user.UpdatedAt = e.OccurredAt()

	return p.readRepo.Save(ctx, user)
}


