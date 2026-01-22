package cqrs

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Event represents a domain event
type Event interface {
	// EventName returns the name of the event
	EventName() string
	// AggregateID returns the aggregate ID
	AggregateID() string
	// AggregateType returns the aggregate type
	AggregateType() string
	// OccurredAt returns when the event occurred
	OccurredAt() time.Time
}

// EventMetadata holds metadata for an event
type EventMetadata struct {
	ID            string            `json:"id"`
	CorrelationID string            `json:"correlation_id"`
	CausationID   string            `json:"causation_id"`
	UserID        string            `json:"user_id,omitempty"`
	Timestamp     time.Time         `json:"timestamp"`
	Version       int               `json:"version"`
	Headers       map[string]string `json:"headers,omitempty"`
}

// NewEventMetadata creates new event metadata
func NewEventMetadata(correlationID, causationID, userID string, version int) EventMetadata {
	id := uuid.New().String()
	if correlationID == "" {
		correlationID = id
	}
	if causationID == "" {
		causationID = id
	}
	return EventMetadata{
		ID:            id,
		CorrelationID: correlationID,
		CausationID:   causationID,
		UserID:        userID,
		Timestamp:     time.Now().UTC(),
		Version:       version,
		Headers:       make(map[string]string),
	}
}

// StoredEvent represents an event stored in the event store
type StoredEvent struct {
	ID            string          `json:"id" db:"id"`
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"`
	EventType     string          `json:"event_type" db:"event_type"`
	EventData     json.RawMessage `json:"event_data" db:"event_data"`
	Metadata      json.RawMessage `json:"metadata" db:"metadata"`
	Version       int             `json:"version" db:"version"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

// EventEnvelope wraps an event with metadata for transport
type EventEnvelope struct {
	Event    Event         `json:"event"`
	Metadata EventMetadata `json:"metadata"`
}

// NewEventEnvelope creates a new event envelope
func NewEventEnvelope(event Event, metadata EventMetadata) *EventEnvelope {
	return &EventEnvelope{
		Event:    event,
		Metadata: metadata,
	}
}

// EventHandler handles events
type EventHandler interface {
	// Handle handles the event
	Handle(event Event) error
	// HandlerName returns the handler name
	HandlerName() string
	// EventTypes returns the event types this handler handles
	EventTypes() []string
}

// EventHandlerFunc is a function adapter for simple event handlers
type EventHandlerFunc func(event Event) error

// Handle implements EventHandler
func (f EventHandlerFunc) Handle(event Event) error {
	return f(event)
}

// BaseEvent provides common event functionality
type BaseEvent struct {
	id            string
	aggregateID   string
	aggregateType string
	eventName     string
	occurredAt    time.Time
	version       int
}

// NewBaseEvent creates a new base event
func NewBaseEvent(aggregateID, aggregateType, eventName string, version int) BaseEvent {
	return BaseEvent{
		id:            uuid.New().String(),
		aggregateID:   aggregateID,
		aggregateType: aggregateType,
		eventName:     eventName,
		occurredAt:    time.Now().UTC(),
		version:       version,
	}
}

// EventID returns the event ID
func (e BaseEvent) EventID() string {
	return e.id
}

// EventName returns the event name
func (e BaseEvent) EventName() string {
	return e.eventName
}

// AggregateID returns the aggregate ID
func (e BaseEvent) AggregateID() string {
	return e.aggregateID
}

// AggregateType returns the aggregate type
func (e BaseEvent) AggregateType() string {
	return e.aggregateType
}

// OccurredAt returns when the event occurred
func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// Version returns the event version
func (e BaseEvent) Version() int {
	return e.version
}

// EventRegistry holds registered event types
type EventRegistry struct {
	events map[string]func() Event
}

// NewEventRegistry creates a new event registry
func NewEventRegistry() *EventRegistry {
	return &EventRegistry{
		events: make(map[string]func() Event),
	}
}

// Register registers an event type
func (r *EventRegistry) Register(eventType string, factory func() Event) {
	r.events[eventType] = factory
}

// Create creates an event instance by type
func (r *EventRegistry) Create(eventType string) (Event, bool) {
	factory, ok := r.events[eventType]
	if !ok {
		return nil, false
	}
	return factory(), true
}

// EventMiddleware is middleware for event handlers
type EventMiddleware func(EventHandlerFunc) EventHandlerFunc


