package persistence

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/eventstore"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

// PostgresUserRepository implements UserRepository using PostgreSQL event store
type PostgresUserRepository struct {
	pool       *pgxpool.Pool
	eventStore *eventstore.PostgresEventStore
	outbox     eventstore.Outbox
	registry   *cqrs.EventRegistry
	logger     *logger.Logger
}

// NewPostgresUserRepository creates a new PostgresUserRepository
func NewPostgresUserRepository(
	pool *pgxpool.Pool,
	eventStore *eventstore.PostgresEventStore,
	outbox eventstore.Outbox,
	registry *cqrs.EventRegistry,
	log *logger.Logger,
) *PostgresUserRepository {
	return &PostgresUserRepository{
		pool:       pool,
		eventStore: eventStore,
		outbox:     outbox,
		registry:   registry,
		logger:     log,
	}
}

// Save saves a user aggregate
func (r *PostgresUserRepository) Save(ctx context.Context, user *domain.User) error {
	events := user.GetUncommittedEvents()
	if len(events) == 0 {
		return nil
	}

	// Start transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Append events to event store
	if err := r.appendEventsWithTx(ctx, tx, user.GetID(), "User", events, user.GetVersion()-len(events)); err != nil {
		return err
	}

	// Add events to outbox for publishing
	for _, event := range events {
		if err := r.outbox.Add(ctx, tx, event); err != nil {
			return fmt.Errorf("failed to add event to outbox: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Clear uncommitted events
	user.ClearUncommittedEvents()

	r.logger.Debug().
		Str("user_id", user.GetID()).
		Int("events_count", len(events)).
		Msg("User saved")

	return nil
}

// appendEventsWithTx appends events within a transaction
func (r *PostgresUserRepository) appendEventsWithTx(ctx context.Context, tx pgx.Tx, aggregateID, aggregateType string, events []cqrs.Event, expectedVersion int) error {
	// Check current version for optimistic concurrency
	var currentVersion int
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(version), 0) 
		FROM events 
		WHERE aggregate_id = $1
	`, aggregateID).Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	if currentVersion != expectedVersion {
		return fmt.Errorf("concurrency conflict: expected version %d, got %d", expectedVersion, currentVersion)
	}

	// Insert events
	for i, event := range events {
		version := expectedVersion + i + 1

		eventData, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal event: %w", err)
		}

		metadata := cqrs.NewEventMetadata("", "", "", version)
		metadataJSON, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO events (aggregate_id, aggregate_type, event_type, event_data, metadata, version, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`, aggregateID, aggregateType, event.EventName(), eventData, metadataJSON, version)

		if err != nil {
			return fmt.Errorf("failed to insert event: %w", err)
		}
	}

	return nil
}

// GetByID loads a user by ID
func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	// Get events from event store
	storedEvents, err := r.eventStore.GetEvents(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	if len(storedEvents) == 0 {
		return nil, domain.ErrUserNotFound
	}

	// Reconstruct user from events
	user := domain.NewUserFromID(id)

	for _, storedEvent := range storedEvents {
		event, err := r.deserializeEvent(storedEvent)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize event: %w", err)
		}

		if err := user.Apply(event); err != nil {
			return nil, fmt.Errorf("failed to apply event: %w", err)
		}
		user.SetVersion(storedEvent.Version)
	}

	return user, nil
}

// GetByEmail loads a user by email
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	// Find user ID by email from a lookup table or by scanning events
	var userID string
	err := r.pool.QueryRow(ctx, `
		SELECT DISTINCT aggregate_id 
		FROM events 
		WHERE aggregate_type = 'User' 
		  AND event_type = 'UserRegistered'
		  AND event_data->>'email' = $1
		LIMIT 1
	`, email).Scan(&userID)

	if err == pgx.ErrNoRows {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}

	return r.GetByID(ctx, userID)
}

// Exists checks if a user with the given email exists
func (r *PostgresUserRepository) Exists(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM events 
			WHERE aggregate_type = 'User' 
			  AND event_type = 'UserRegistered'
			  AND event_data->>'email' = $1
		)
	`, email).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}

	return exists, nil
}

// deserializeEvent deserializes a stored event
func (r *PostgresUserRepository) deserializeEvent(stored cqrs.StoredEvent) (cqrs.Event, error) {
	event, ok := r.registry.Create(stored.EventType)
	if !ok {
		return nil, fmt.Errorf("unknown event type: %s", stored.EventType)
	}

	if err := json.Unmarshal(stored.EventData, event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event data: %w", err)
	}

	return event, nil
}


