package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/logger"
)

// EventHandler is a function that handles events
type EventHandler func(ctx context.Context, eventType string, data []byte) error

// EventSubscriber subscribes to domain events from RabbitMQ
type EventSubscriber struct {
	rabbitmq     *RabbitMQ
	logger       *logger.Logger
	handlers     map[string][]EventHandler
	mu           sync.RWMutex
	queueName    string
	consumerTag  string
	concurrency  int
}

// SubscriberConfig holds subscriber configuration
type SubscriberConfig struct {
	QueueName   string
	ConsumerTag string
	Concurrency int
}

// NewEventSubscriber creates a new event subscriber
func NewEventSubscriber(rabbitmq *RabbitMQ, log *logger.Logger, cfg SubscriberConfig) *EventSubscriber {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}

	return &EventSubscriber{
		rabbitmq:    rabbitmq,
		logger:      log,
		handlers:    make(map[string][]EventHandler),
		queueName:   cfg.QueueName,
		consumerTag: cfg.ConsumerTag,
		concurrency: cfg.Concurrency,
	}
}

// Subscribe subscribes to a specific event type
func (s *EventSubscriber) Subscribe(eventType string, handler EventHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.handlers[eventType] = append(s.handlers[eventType], handler)
}

// SubscribeAll subscribes to all events with a wildcard
func (s *EventSubscriber) SubscribeAll(handler EventHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.handlers["*"] = append(s.handlers["*"], handler)
}

// Start starts consuming messages
func (s *EventSubscriber) Start(ctx context.Context) error {
	// Declare queue
	queue, err := s.rabbitmq.DeclareQueue(s.queueName, true)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange for all registered event types
	s.mu.RLock()
	for eventType := range s.handlers {
		routingKey := eventType
		if eventType == "*" {
			routingKey = "#" // Wildcard binding
		}
		if err := s.rabbitmq.BindQueue(queue.Name, routingKey); err != nil {
			s.mu.RUnlock()
			return fmt.Errorf("failed to bind queue: %w", err)
		}
	}
	s.mu.RUnlock()

	// Start consumers
	deliveries, err := s.rabbitmq.Consume(queue.Name, s.consumerTag)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	s.logger.Info().
		Str("queue", s.queueName).
		Int("concurrency", s.concurrency).
		Msg("Event subscriber started")

	// Create worker pool
	var wg sync.WaitGroup
	for i := 0; i < s.concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			s.worker(ctx, workerID, deliveries)
		}(i)
	}

	// Wait for context cancellation
	<-ctx.Done()

	s.logger.Info().Msg("Event subscriber stopping...")
	wg.Wait()
	s.logger.Info().Msg("Event subscriber stopped")

	return nil
}

// worker processes messages from the delivery channel
func (s *EventSubscriber) worker(ctx context.Context, id int, deliveries <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case delivery, ok := <-deliveries:
			if !ok {
				return
			}
			s.processMessage(ctx, delivery)
		}
	}
}

// processMessage processes a single message
func (s *EventSubscriber) processMessage(ctx context.Context, delivery amqp.Delivery) {
	startTime := time.Now()

	// Parse message envelope
	var envelope struct {
		EventType     string          `json:"event_type"`
		AggregateID   string          `json:"aggregate_id"`
		AggregateType string          `json:"aggregate_type"`
		OccurredAt    time.Time       `json:"occurred_at"`
		Data          json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(delivery.Body, &envelope); err != nil {
		s.logger.Error().Err(err).Msg("Failed to unmarshal message")
		delivery.Nack(false, false) // Don't requeue malformed messages
		return
	}

	// Get handlers for this event type
	s.mu.RLock()
	handlers := s.handlers[envelope.EventType]
	wildcardHandlers := s.handlers["*"]
	s.mu.RUnlock()

	allHandlers := append(handlers, wildcardHandlers...)

	if len(allHandlers) == 0 {
		// No handlers, acknowledge the message
		delivery.Ack(false)
		return
	}

	// Execute handlers
	var lastErr error
	for _, handler := range allHandlers {
		if err := handler(ctx, envelope.EventType, envelope.Data); err != nil {
			lastErr = err
			s.logger.Error().
				Err(err).
				Str("event_type", envelope.EventType).
				Str("aggregate_id", envelope.AggregateID).
				Msg("Handler failed")
		}
	}

	// Acknowledge or reject based on handler results
	if lastErr != nil {
		// Requeue the message for retry
		delivery.Nack(false, true)
	} else {
		delivery.Ack(false)
		s.logger.Debug().
			Str("event_type", envelope.EventType).
			Str("aggregate_id", envelope.AggregateID).
			Dur("duration", time.Since(startTime)).
			Msg("Message processed")
	}
}

// ProjectionSubscriber is a specialized subscriber for projections
type ProjectionSubscriber struct {
	*EventSubscriber
	projections map[string]Projection
}

// Projection is a read model projection
type Projection interface {
	// ProjectionName returns the projection name
	ProjectionName() string
	// Handle handles an event
	Handle(ctx context.Context, event cqrs.Event) error
	// SupportedEvents returns supported event types
	SupportedEvents() []string
}

// NewProjectionSubscriber creates a new projection subscriber
func NewProjectionSubscriber(rabbitmq *RabbitMQ, log *logger.Logger, queueName string) *ProjectionSubscriber {
	return &ProjectionSubscriber{
		EventSubscriber: NewEventSubscriber(rabbitmq, log, SubscriberConfig{
			QueueName:   queueName,
			ConsumerTag: queueName + "-projection",
			Concurrency: 1, // Projections usually need sequential processing
		}),
		projections: make(map[string]Projection),
	}
}

// RegisterProjection registers a projection
func (s *ProjectionSubscriber) RegisterProjection(projection Projection, registry *cqrs.EventRegistry) {
	s.projections[projection.ProjectionName()] = projection

	for _, eventType := range projection.SupportedEvents() {
		s.Subscribe(eventType, func(ctx context.Context, et string, data []byte) error {
			// Create event from registry
			event, ok := registry.Create(et)
			if !ok {
				return fmt.Errorf("unknown event type: %s", et)
			}

			// Unmarshal event data
			if err := json.Unmarshal(data, event); err != nil {
				return fmt.Errorf("failed to unmarshal event: %w", err)
			}

			return projection.Handle(ctx, event)
		})
	}
}

// DeadLetterHandler handles messages in the dead letter queue
type DeadLetterHandler struct {
	rabbitmq  *RabbitMQ
	logger    *logger.Logger
	queueName string
	handler   func(delivery amqp.Delivery) error
}

// NewDeadLetterHandler creates a new dead letter handler
func NewDeadLetterHandler(rabbitmq *RabbitMQ, log *logger.Logger, queueName string, handler func(amqp.Delivery) error) *DeadLetterHandler {
	return &DeadLetterHandler{
		rabbitmq:  rabbitmq,
		logger:    log,
		queueName: queueName,
		handler:   handler,
	}
}

// Start starts processing dead letters
func (h *DeadLetterHandler) Start(ctx context.Context) error {
	deliveries, err := h.rabbitmq.Consume(h.queueName, h.queueName+"-dlq-consumer")
	if err != nil {
		return fmt.Errorf("failed to consume dead letters: %w", err)
	}

	h.logger.Info().Str("queue", h.queueName).Msg("Dead letter handler started")

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return nil
			}
			if err := h.handler(delivery); err != nil {
				h.logger.Error().Err(err).Msg("Failed to handle dead letter")
				delivery.Nack(false, false)
			} else {
				delivery.Ack(false)
			}
		}
	}
}


