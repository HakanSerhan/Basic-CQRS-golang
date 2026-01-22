package cqrs

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// CommandBus dispatches commands to their handlers
type CommandBus interface {
	// Dispatch dispatches a command to its handler
	Dispatch(ctx context.Context, cmd Command) error
	// DispatchWithResult dispatches a command and returns the result
	DispatchWithResult(ctx context.Context, cmd Command) (*CommandResult, error)
	// Register registers a command handler
	Register(cmdType string, handler interface{}) error
}

// InMemoryCommandBus is an in-memory implementation of CommandBus
type InMemoryCommandBus struct {
	mu          sync.RWMutex
	handlers    map[string]interface{}
	middlewares []CommandMiddleware
}

// NewInMemoryCommandBus creates a new in-memory command bus
func NewInMemoryCommandBus() *InMemoryCommandBus {
	return &InMemoryCommandBus{
		handlers:    make(map[string]interface{}),
		middlewares: make([]CommandMiddleware, 0),
	}
}

// Register registers a command handler
func (b *InMemoryCommandBus) Register(cmdType string, handler interface{}) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.handlers[cmdType]; exists {
		return fmt.Errorf("handler already registered for command type: %s", cmdType)
	}

	b.handlers[cmdType] = handler
	return nil
}

// Use adds middleware to the bus
func (b *InMemoryCommandBus) Use(middleware CommandMiddleware) {
	b.middlewares = append(b.middlewares, middleware)
}

// Dispatch dispatches a command to its handler
func (b *InMemoryCommandBus) Dispatch(ctx context.Context, cmd Command) error {
	b.mu.RLock()
	handler, exists := b.handlers[cmd.CommandName()]
	b.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no handler registered for command type: %s", cmd.CommandName())
	}

	// Validate command
	if err := cmd.Validate(); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Use reflection to call the handler
	handlerValue := reflect.ValueOf(handler)
	method := handlerValue.MethodByName("Handle")
	if !method.IsValid() {
		return fmt.Errorf("handler does not have Handle method")
	}

	results := method.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(cmd),
	})

	if len(results) > 0 && !results[len(results)-1].IsNil() {
		return results[len(results)-1].Interface().(error)
	}

	return nil
}

// DispatchWithResult dispatches a command and returns the result
func (b *InMemoryCommandBus) DispatchWithResult(ctx context.Context, cmd Command) (*CommandResult, error) {
	b.mu.RLock()
	handler, exists := b.handlers[cmd.CommandName()]
	b.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("no handler registered for command type: %s", cmd.CommandName())
	}

	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Use reflection to call the handler
	handlerValue := reflect.ValueOf(handler)
	method := handlerValue.MethodByName("Handle")
	if !method.IsValid() {
		return nil, fmt.Errorf("handler does not have Handle method")
	}

	results := method.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(cmd),
	})

	// Check for result and error
	if len(results) == 2 {
		var result *CommandResult
		if !results[0].IsNil() {
			result = results[0].Interface().(*CommandResult)
		}
		if !results[1].IsNil() {
			return result, results[1].Interface().(error)
		}
		return result, nil
	}

	// If only error is returned
	if len(results) == 1 && !results[0].IsNil() {
		return nil, results[0].Interface().(error)
	}

	return nil, nil
}

// QueryBus dispatches queries to their handlers
type QueryBus interface {
	// Dispatch dispatches a query to its handler and returns the result
	Dispatch(ctx context.Context, q Query) (interface{}, error)
	// Register registers a query handler
	Register(queryType string, handler interface{}) error
}

// InMemoryQueryBus is an in-memory implementation of QueryBus
type InMemoryQueryBus struct {
	mu       sync.RWMutex
	handlers map[string]interface{}
}

// NewInMemoryQueryBus creates a new in-memory query bus
func NewInMemoryQueryBus() *InMemoryQueryBus {
	return &InMemoryQueryBus{
		handlers: make(map[string]interface{}),
	}
}

// Register registers a query handler
func (b *InMemoryQueryBus) Register(queryType string, handler interface{}) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.handlers[queryType]; exists {
		return fmt.Errorf("handler already registered for query type: %s", queryType)
	}

	b.handlers[queryType] = handler
	return nil
}

// Dispatch dispatches a query to its handler
func (b *InMemoryQueryBus) Dispatch(ctx context.Context, q Query) (interface{}, error) {
	b.mu.RLock()
	handler, exists := b.handlers[q.QueryName()]
	b.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("no handler registered for query type: %s", q.QueryName())
	}

	// Use reflection to call the handler
	handlerValue := reflect.ValueOf(handler)
	method := handlerValue.MethodByName("Handle")
	if !method.IsValid() {
		return nil, fmt.Errorf("handler does not have Handle method")
	}

	results := method.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(q),
	})

	if len(results) != 2 {
		return nil, fmt.Errorf("handler must return (result, error)")
	}

	var result interface{}
	if !results[0].IsNil() {
		result = results[0].Interface()
	}

	if !results[1].IsNil() {
		return result, results[1].Interface().(error)
	}

	return result, nil
}

// EventBus dispatches events to their handlers
type EventBus interface {
	// Publish publishes an event to all subscribed handlers
	Publish(ctx context.Context, event Event) error
	// Subscribe subscribes a handler to an event type
	Subscribe(eventType string, handler EventHandler) error
	// SubscribeAll subscribes a handler to all events
	SubscribeAll(handler EventHandler) error
}

// InMemoryEventBus is an in-memory implementation of EventBus
type InMemoryEventBus struct {
	mu           sync.RWMutex
	handlers     map[string][]EventHandler
	allHandlers  []EventHandler
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers:    make(map[string][]EventHandler),
		allHandlers: make([]EventHandler, 0),
	}
}

// Subscribe subscribes a handler to an event type
func (b *InMemoryEventBus) Subscribe(eventType string, handler EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventType] = append(b.handlers[eventType], handler)
	return nil
}

// SubscribeAll subscribes a handler to all events
func (b *InMemoryEventBus) SubscribeAll(handler EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.allHandlers = append(b.allHandlers, handler)
	return nil
}

// Publish publishes an event to all subscribed handlers
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
	b.mu.RLock()
	handlers := b.handlers[event.EventName()]
	allHandlers := b.allHandlers
	b.mu.RUnlock()

	var errors []error

	// Call specific handlers
	for _, handler := range handlers {
		if err := handler.Handle(event); err != nil {
			errors = append(errors, err)
		}
	}

	// Call all-event handlers
	for _, handler := range allHandlers {
		if err := handler.Handle(event); err != nil {
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("event handling errors: %v", errors)
	}

	return nil
}

// PublishAsync publishes an event asynchronously
func (b *InMemoryEventBus) PublishAsync(ctx context.Context, event Event) {
	go func() {
		_ = b.Publish(ctx, event)
	}()
}


