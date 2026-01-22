package cqrs

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AggregateRoot is the base for all aggregates
type AggregateRoot interface {
	// GetID returns the aggregate ID
	GetID() string
	// GetType returns the aggregate type
	GetType() string
	// GetVersion returns the current version
	GetVersion() int
	// GetUncommittedEvents returns events that haven't been committed
	GetUncommittedEvents() []Event
	// ClearUncommittedEvents clears uncommitted events
	ClearUncommittedEvents()
	// LoadFromHistory loads aggregate state from events
	LoadFromHistory(events []Event) error
	// Apply applies an event to the aggregate
	Apply(event Event) error
}

// BaseAggregate provides common aggregate functionality
type BaseAggregate struct {
	id                string
	aggregateType     string
	version           int
	uncommittedEvents []Event
}

// NewBaseAggregate creates a new base aggregate
func NewBaseAggregate(aggregateType string) *BaseAggregate {
	return &BaseAggregate{
		id:                uuid.New().String(),
		aggregateType:     aggregateType,
		version:           0,
		uncommittedEvents: make([]Event, 0),
	}
}

// NewBaseAggregateWithID creates a new base aggregate with a specific ID
func NewBaseAggregateWithID(id, aggregateType string) *BaseAggregate {
	return &BaseAggregate{
		id:                id,
		aggregateType:     aggregateType,
		version:           0,
		uncommittedEvents: make([]Event, 0),
	}
}

// GetID returns the aggregate ID
func (a *BaseAggregate) GetID() string {
	return a.id
}

// SetID sets the aggregate ID
func (a *BaseAggregate) SetID(id string) {
	a.id = id
}

// GetType returns the aggregate type
func (a *BaseAggregate) GetType() string {
	return a.aggregateType
}

// GetVersion returns the current version
func (a *BaseAggregate) GetVersion() int {
	return a.version
}

// SetVersion sets the version
func (a *BaseAggregate) SetVersion(version int) {
	a.version = version
}

// IncrementVersion increments the version
func (a *BaseAggregate) IncrementVersion() {
	a.version++
}

// GetUncommittedEvents returns events that haven't been committed
func (a *BaseAggregate) GetUncommittedEvents() []Event {
	return a.uncommittedEvents
}

// ClearUncommittedEvents clears uncommitted events
func (a *BaseAggregate) ClearUncommittedEvents() {
	a.uncommittedEvents = make([]Event, 0)
}

// AddUncommittedEvent adds an event to uncommitted events
func (a *BaseAggregate) AddUncommittedEvent(event Event) {
	a.uncommittedEvents = append(a.uncommittedEvents, event)
}

// ApplyChange applies an event and adds it to uncommitted events
func (a *BaseAggregate) ApplyChange(event Event, applyFunc func(Event) error) error {
	if err := applyFunc(event); err != nil {
		return err
	}
	a.IncrementVersion()
	a.AddUncommittedEvent(event)
	return nil
}

// AggregateSnapshot represents a snapshot of an aggregate
type AggregateSnapshot struct {
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"`
	Version       int             `json:"version" db:"version"`
	Data          json.RawMessage `json:"data" db:"snapshot_data"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

// Snapshotable is an interface for aggregates that support snapshotting
type Snapshotable interface {
	// ToSnapshot creates a snapshot of the aggregate
	ToSnapshot() (*AggregateSnapshot, error)
	// FromSnapshot restores the aggregate from a snapshot
	FromSnapshot(snapshot *AggregateSnapshot) error
}

// AggregateRepository is the interface for aggregate persistence
type AggregateRepository interface {
	// Load loads an aggregate by ID
	Load(id string) (AggregateRoot, error)
	// Save saves an aggregate
	Save(aggregate AggregateRoot) error
}

// EventSourcedRepository is a repository for event sourced aggregates
type EventSourcedRepository[T AggregateRoot] interface {
	// Load loads an aggregate by ID from event store
	Load(id string) (T, error)
	// Save saves an aggregate by appending events to event store
	Save(aggregate T) error
	// GetByID is an alias for Load
	GetByID(id string) (T, error)
}

// UnitOfWork represents a unit of work for transactional operations
type UnitOfWork interface {
	// Begin starts a new unit of work
	Begin() error
	// Commit commits the unit of work
	Commit() error
	// Rollback rolls back the unit of work
	Rollback() error
	// RegisterNew registers a new aggregate
	RegisterNew(aggregate AggregateRoot)
	// RegisterDirty registers a modified aggregate
	RegisterDirty(aggregate AggregateRoot)
	// RegisterDeleted registers a deleted aggregate
	RegisterDeleted(aggregate AggregateRoot)
}


