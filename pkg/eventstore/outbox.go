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

// OutboxStatus represents the status of an outbox entry
type OutboxStatus string

const (
	OutboxStatusPending    OutboxStatus = "pending"
	OutboxStatusProcessing OutboxStatus = "processing"
	OutboxStatusProcessed  OutboxStatus = "processed"
	OutboxStatusFailed     OutboxStatus = "failed"
)

// OutboxEntry represents an entry in the outbox table
type OutboxEntry struct {
	ID            string          `json:"id" db:"id"`
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"`
	EventType     string          `json:"event_type" db:"event_type"`
	Payload       json.RawMessage `json:"payload" db:"payload"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty" db:"processed_at"`
	Status        OutboxStatus    `json:"status" db:"status"`
	Retries       int             `json:"retries" db:"retries"`
	LastError     string          `json:"last_error,omitempty" db:"last_error"`
}

// Outbox provides reliable event publishing using the outbox pattern
type Outbox interface {
	// Add adds an event to the outbox
	Add(ctx context.Context, tx pgx.Tx, event cqrs.Event) error
	// AddBatch adds multiple events to the outbox
	AddBatch(ctx context.Context, tx pgx.Tx, events []cqrs.Event) error
	// GetPendingEntries retrieves pending entries for processing
	GetPendingEntries(ctx context.Context, batchSize int) ([]OutboxEntry, error)
	// MarkAsProcessed marks an entry as processed
	MarkAsProcessed(ctx context.Context, entryID string) error
	// MarkAsFailed marks an entry as failed
	MarkAsFailed(ctx context.Context, entryID string, err error) error
	// Cleanup removes old processed entries
	Cleanup(ctx context.Context, olderThan time.Duration) (int64, error)
}

// PostgresOutbox implements Outbox using PostgreSQL
type PostgresOutbox struct {
	pool       *pgxpool.Pool
	logger     *logger.Logger
	maxRetries int
}

// NewPostgresOutbox creates a new PostgreSQL outbox
func NewPostgresOutbox(pool *pgxpool.Pool, log *logger.Logger, maxRetries int) *PostgresOutbox {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &PostgresOutbox{
		pool:       pool,
		logger:     log,
		maxRetries: maxRetries,
	}
}

// Add adds an event to the outbox
func (o *PostgresOutbox) Add(ctx context.Context, tx pgx.Tx, event cqrs.Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	query := `
		INSERT INTO outbox (id, aggregate_id, aggregate_type, event_type, payload, created_at, status, retries)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	var execErr error
	if tx != nil {
		_, execErr = tx.Exec(ctx, query,
			uuid.New().String(),
			event.AggregateID(),
			event.AggregateType(),
			event.EventName(),
			payload,
			time.Now().UTC(),
			OutboxStatusPending,
			0,
		)
	} else {
		_, execErr = o.pool.Exec(ctx, query,
			uuid.New().String(),
			event.AggregateID(),
			event.AggregateType(),
			event.EventName(),
			payload,
			time.Now().UTC(),
			OutboxStatusPending,
			0,
		)
	}

	if execErr != nil {
		return fmt.Errorf("failed to insert outbox entry: %w", execErr)
	}

	return nil
}

// AddBatch adds multiple events to the outbox
func (o *PostgresOutbox) AddBatch(ctx context.Context, tx pgx.Tx, events []cqrs.Event) error {
	for _, event := range events {
		if err := o.Add(ctx, tx, event); err != nil {
			return err
		}
	}
	return nil
}

// GetPendingEntries retrieves pending entries for processing
func (o *PostgresOutbox) GetPendingEntries(ctx context.Context, batchSize int) ([]OutboxEntry, error) {
	// Use FOR UPDATE SKIP LOCKED for concurrent processing
	rows, err := o.pool.Query(ctx, `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, created_at, processed_at, status, retries
		FROM outbox
		WHERE status = $1 AND retries < $2
		ORDER BY created_at ASC
		LIMIT $3
		FOR UPDATE SKIP LOCKED
	`, OutboxStatusPending, o.maxRetries, batchSize)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending entries: %w", err)
	}
	defer rows.Close()

	var entries []OutboxEntry
	for rows.Next() {
		var entry OutboxEntry
		err := rows.Scan(
			&entry.ID,
			&entry.AggregateID,
			&entry.AggregateType,
			&entry.EventType,
			&entry.Payload,
			&entry.CreatedAt,
			&entry.ProcessedAt,
			&entry.Status,
			&entry.Retries,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}
		entries = append(entries, entry)
	}

	return entries, rows.Err()
}

// MarkAsProcessed marks an entry as processed
func (o *PostgresOutbox) MarkAsProcessed(ctx context.Context, entryID string) error {
	_, err := o.pool.Exec(ctx, `
		UPDATE outbox
		SET status = $1, processed_at = $2
		WHERE id = $3
	`, OutboxStatusProcessed, time.Now().UTC(), entryID)

	if err != nil {
		return fmt.Errorf("failed to mark as processed: %w", err)
	}

	return nil
}

// MarkAsFailed marks an entry as failed
func (o *PostgresOutbox) MarkAsFailed(ctx context.Context, entryID string, err error) error {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	_, execErr := o.pool.Exec(ctx, `
		UPDATE outbox
		SET status = CASE WHEN retries + 1 >= $1 THEN $2 ELSE $3 END,
		    retries = retries + 1,
		    last_error = $4
		WHERE id = $5
	`, o.maxRetries, OutboxStatusFailed, OutboxStatusPending, errMsg, entryID)

	if execErr != nil {
		return fmt.Errorf("failed to mark as failed: %w", execErr)
	}

	return nil
}

// Cleanup removes old processed entries
func (o *PostgresOutbox) Cleanup(ctx context.Context, olderThan time.Duration) (int64, error) {
	threshold := time.Now().Add(-olderThan)

	result, err := o.pool.Exec(ctx, `
		DELETE FROM outbox
		WHERE status = $1 AND processed_at < $2
	`, OutboxStatusProcessed, threshold)

	if err != nil {
		return 0, fmt.Errorf("failed to cleanup outbox: %w", err)
	}

	return result.RowsAffected(), nil
}

// OutboxProcessor processes outbox entries
type OutboxProcessor struct {
	outbox    Outbox
	publisher EventPublisher
	logger    *logger.Logger
	batchSize int
	interval  time.Duration
}

// EventPublisher publishes events to the message broker
type EventPublisher interface {
	Publish(ctx context.Context, event cqrs.Event) error
}

// NewOutboxProcessor creates a new outbox processor
func NewOutboxProcessor(outbox Outbox, publisher EventPublisher, log *logger.Logger, batchSize int, interval time.Duration) *OutboxProcessor {
	if batchSize <= 0 {
		batchSize = 100
	}
	if interval <= 0 {
		interval = time.Second
	}

	return &OutboxProcessor{
		outbox:    outbox,
		publisher: publisher,
		logger:    log,
		batchSize: batchSize,
		interval:  interval,
	}
}

// Start starts the outbox processor
func (p *OutboxProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	p.logger.Info().Msg("Outbox processor started")

	for {
		select {
		case <-ctx.Done():
			p.logger.Info().Msg("Outbox processor stopped")
			return
		case <-ticker.C:
			if err := p.processBatch(ctx); err != nil {
				p.logger.Error().Err(err).Msg("Failed to process outbox batch")
			}
		}
	}
}

// processBatch processes a batch of outbox entries
func (p *OutboxProcessor) processBatch(ctx context.Context) error {
	entries, err := p.outbox.GetPendingEntries(ctx, p.batchSize)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if err := p.processEntry(ctx, entry); err != nil {
			p.logger.Error().
				Err(err).
				Str("entry_id", entry.ID).
				Str("event_type", entry.EventType).
				Msg("Failed to process outbox entry")
		}
	}

	return nil
}

// processEntry processes a single outbox entry
func (p *OutboxProcessor) processEntry(ctx context.Context, entry OutboxEntry) error {
	// Create a placeholder event for publishing
	event := &outboxEvent{
		id:            entry.ID,
		aggregateID:   entry.AggregateID,
		aggregateType: entry.AggregateType,
		eventName:     entry.EventType,
		payload:       entry.Payload,
		occurredAt:    entry.CreatedAt,
	}

	// Publish to message broker
	if err := p.publisher.Publish(ctx, event); err != nil {
		if markErr := p.outbox.MarkAsFailed(ctx, entry.ID, err); markErr != nil {
			p.logger.Error().Err(markErr).Msg("Failed to mark entry as failed")
		}
		return err
	}

	// Mark as processed
	if err := p.outbox.MarkAsProcessed(ctx, entry.ID); err != nil {
		return err
	}

	p.logger.Debug().
		Str("entry_id", entry.ID).
		Str("event_type", entry.EventType).
		Msg("Outbox entry processed")

	return nil
}

// outboxEvent is a wrapper for outbox payloads
type outboxEvent struct {
	id            string
	aggregateID   string
	aggregateType string
	eventName     string
	payload       json.RawMessage
	occurredAt    time.Time
}

func (e *outboxEvent) EventName() string      { return e.eventName }
func (e *outboxEvent) AggregateID() string    { return e.aggregateID }
func (e *outboxEvent) AggregateType() string  { return e.aggregateType }
func (e *outboxEvent) OccurredAt() time.Time  { return e.occurredAt }
func (e *outboxEvent) Payload() []byte        { return e.payload }


