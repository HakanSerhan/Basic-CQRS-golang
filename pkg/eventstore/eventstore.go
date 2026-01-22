package eventstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/logger"
)

// EventStore is the interface for event storage
type EventStore interface {
	// AppendEvents appends events to the store
	AppendEvents(ctx context.Context, aggregateID string, aggregateType string, events []cqrs.Event, expectedVersion int) error
	// GetEvents retrieves events for an aggregate
	GetEvents(ctx context.Context, aggregateID string) ([]cqrs.StoredEvent, error)
	// GetEventsFrom retrieves events from a specific version
	GetEventsFrom(ctx context.Context, aggregateID string, fromVersion int) ([]cqrs.StoredEvent, error)
	// GetAllEvents retrieves all events (for projections)
	GetAllEvents(ctx context.Context, fromPosition int64, batchSize int) ([]cqrs.StoredEvent, error)
	// GetEventsByType retrieves events by type
	GetEventsByType(ctx context.Context, eventType string, fromPosition int64, batchSize int) ([]cqrs.StoredEvent, error)
}

// PostgresEventStore implements EventStore using PostgreSQL
type PostgresEventStore struct {
	pool          *pgxpool.Pool
	logger        *logger.Logger
	eventRegistry *cqrs.EventRegistry
}

// NewPostgresEventStore creates a new PostgreSQL event store
func NewPostgresEventStore(pool *pgxpool.Pool, log *logger.Logger, registry *cqrs.EventRegistry) *PostgresEventStore {
	return &PostgresEventStore{
		pool:          pool,
		logger:        log,
		eventRegistry: registry,
	}
}

// AppendEvents appends events to the store with optimistic concurrency
func (s *PostgresEventStore) AppendEvents(ctx context.Context, aggregateID string, aggregateType string, events []cqrs.Event, expectedVersion int) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Check current version for optimistic concurrency
	var currentVersion int
	err = tx.QueryRow(ctx, `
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
			INSERT INTO events (id, aggregate_id, aggregate_type, event_type, event_data, metadata, version, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, uuid.New().String(), aggregateID, aggregateType, event.EventName(), eventData, metadataJSON, version, time.Now().UTC())

		if err != nil {
			return fmt.Errorf("failed to insert event: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	s.logger.Debug().
		Str("aggregate_id", aggregateID).
		Int("events_count", len(events)).
		Int("new_version", expectedVersion+len(events)).
		Msg("Events appended to store")

	return nil
}

// GetEvents retrieves all events for an aggregate
func (s *PostgresEventStore) GetEvents(ctx context.Context, aggregateID string) ([]cqrs.StoredEvent, error) {
	return s.GetEventsFrom(ctx, aggregateID, 0)
}

// GetEventsFrom retrieves events from a specific version
func (s *PostgresEventStore) GetEventsFrom(ctx context.Context, aggregateID string, fromVersion int) ([]cqrs.StoredEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, aggregate_id, aggregate_type, event_type, event_data, metadata, version, created_at
		FROM events
		WHERE aggregate_id = $1 AND version > $2
		ORDER BY version ASC
	`, aggregateID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	return scanStoredEvents(rows)
}

// GetAllEvents retrieves all events for projections
func (s *PostgresEventStore) GetAllEvents(ctx context.Context, fromPosition int64, batchSize int) ([]cqrs.StoredEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, aggregate_id, aggregate_type, event_type, event_data, metadata, version, created_at
		FROM events
		WHERE created_at > (SELECT COALESCE(MIN(created_at), '1970-01-01') FROM events OFFSET $1 LIMIT 1)
		ORDER BY created_at ASC
		LIMIT $2
	`, fromPosition, batchSize)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	return scanStoredEvents(rows)
}

// GetEventsByType retrieves events by type
func (s *PostgresEventStore) GetEventsByType(ctx context.Context, eventType string, fromPosition int64, batchSize int) ([]cqrs.StoredEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, aggregate_id, aggregate_type, event_type, event_data, metadata, version, created_at
		FROM events
		WHERE event_type = $1
		ORDER BY created_at ASC
		OFFSET $2
		LIMIT $3
	`, eventType, fromPosition, batchSize)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	return scanStoredEvents(rows)
}

// scanStoredEvents scans rows into StoredEvent slice
func scanStoredEvents(rows pgx.Rows) ([]cqrs.StoredEvent, error) {
	var events []cqrs.StoredEvent

	for rows.Next() {
		var event cqrs.StoredEvent
		err := rows.Scan(
			&event.ID,
			&event.AggregateID,
			&event.AggregateType,
			&event.EventType,
			&event.EventData,
			&event.Metadata,
			&event.Version,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating events: %w", err)
	}

	return events, nil
}

// SaveSnapshot saves an aggregate snapshot
func (s *PostgresEventStore) SaveSnapshot(ctx context.Context, snapshot *cqrs.AggregateSnapshot) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO snapshots (id, aggregate_id, aggregate_type, snapshot_data, version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (aggregate_id) DO UPDATE
		SET snapshot_data = $4, version = $5, created_at = $6
	`, uuid.New().String(), snapshot.AggregateID, snapshot.AggregateType, snapshot.Data, snapshot.Version, time.Now().UTC())

	if err != nil {
		return fmt.Errorf("failed to save snapshot: %w", err)
	}

	return nil
}

// GetSnapshot retrieves the latest snapshot for an aggregate
func (s *PostgresEventStore) GetSnapshot(ctx context.Context, aggregateID string) (*cqrs.AggregateSnapshot, error) {
	var snapshot cqrs.AggregateSnapshot

	err := s.pool.QueryRow(ctx, `
		SELECT aggregate_id, aggregate_type, snapshot_data, version, created_at
		FROM snapshots
		WHERE aggregate_id = $1
	`, aggregateID).Scan(
		&snapshot.AggregateID,
		&snapshot.AggregateType,
		&snapshot.Data,
		&snapshot.Version,
		&snapshot.CreatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get snapshot: %w", err)
	}

	return &snapshot, nil
}


