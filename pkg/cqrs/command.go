package cqrs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Command represents a command in the CQRS pattern
type Command interface {
	// CommandName returns the name of the command
	CommandName() string
	// Validate validates the command
	Validate() error
}

// CommandMetadata holds metadata for a command
type CommandMetadata struct {
	ID            string            `json:"id"`
	CorrelationID string            `json:"correlation_id"`
	CausationID   string            `json:"causation_id"`
	UserID        string            `json:"user_id,omitempty"`
	Timestamp     time.Time         `json:"timestamp"`
	Headers       map[string]string `json:"headers,omitempty"`
}

// NewCommandMetadata creates new command metadata
func NewCommandMetadata(correlationID, userID string) CommandMetadata {
	id := uuid.New().String()
	if correlationID == "" {
		correlationID = id
	}
	return CommandMetadata{
		ID:            id,
		CorrelationID: correlationID,
		CausationID:   id,
		UserID:        userID,
		Timestamp:     time.Now().UTC(),
		Headers:       make(map[string]string),
	}
}

// CommandMessage wraps a command with metadata
type CommandMessage struct {
	Command  Command         `json:"command"`
	Metadata CommandMetadata `json:"metadata"`
}

// NewCommandMessage creates a new command message
func NewCommandMessage(cmd Command, metadata CommandMetadata) *CommandMessage {
	return &CommandMessage{
		Command:  cmd,
		Metadata: metadata,
	}
}

// CommandHandler handles commands
type CommandHandler[C Command] interface {
	// Handle handles the command and returns an error if failed
	Handle(ctx context.Context, cmd C) error
}

// CommandHandlerFunc is a function adapter for CommandHandler
type CommandHandlerFunc[C Command] func(ctx context.Context, cmd C) error

// Handle implements CommandHandler
func (f CommandHandlerFunc[C]) Handle(ctx context.Context, cmd C) error {
	return f(ctx, cmd)
}

// CommandResult represents the result of a command execution
type CommandResult struct {
	Success     bool              `json:"success"`
	AggregateID string            `json:"aggregate_id,omitempty"`
	Version     int               `json:"version,omitempty"`
	Error       error             `json:"-"`
	ErrorMsg    string            `json:"error,omitempty"`
	Data        map[string]any    `json:"data,omitempty"`
}

// NewSuccessResult creates a success result
func NewSuccessResult(aggregateID string, version int) *CommandResult {
	return &CommandResult{
		Success:     true,
		AggregateID: aggregateID,
		Version:     version,
	}
}

// NewSuccessResultWithData creates a success result with data
func NewSuccessResultWithData(aggregateID string, version int, data map[string]any) *CommandResult {
	return &CommandResult{
		Success:     true,
		AggregateID: aggregateID,
		Version:     version,
		Data:        data,
	}
}

// NewErrorResult creates an error result
func NewErrorResult(err error) *CommandResult {
	return &CommandResult{
		Success:  false,
		Error:    err,
		ErrorMsg: err.Error(),
	}
}

// CommandHandlerWithResult handles commands and returns a result
type CommandHandlerWithResult[C Command] interface {
	Handle(ctx context.Context, cmd C) (*CommandResult, error)
}

// CommandMiddleware is middleware for command handlers
type CommandMiddleware func(CommandHandlerFunc[Command]) CommandHandlerFunc[Command]

// BaseCommand provides common command functionality
type BaseCommand struct {
	name string
}

// NewBaseCommand creates a new base command
func NewBaseCommand(name string) BaseCommand {
	return BaseCommand{name: name}
}

// CommandName returns the command name
func (c BaseCommand) CommandName() string {
	return c.name
}

// Validate validates the command (default implementation)
func (c BaseCommand) Validate() error {
	return nil
}


