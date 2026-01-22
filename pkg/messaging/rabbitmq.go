package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/logger"
)

// RabbitMQ provides RabbitMQ connection and channel management
type RabbitMQ struct {
	conn           *amqp.Connection
	channel        *amqp.Channel
	config         config.RabbitMQConfig
	logger         *logger.Logger
	mu             sync.RWMutex
	connected      bool
	reconnecting   bool
	done           chan struct{}
	notifyClose    chan *amqp.Error
	notifyConfirm  chan amqp.Confirmation
}

// NewRabbitMQ creates a new RabbitMQ connection
func NewRabbitMQ(cfg config.RabbitMQConfig, log *logger.Logger) (*RabbitMQ, error) {
	r := &RabbitMQ{
		config: cfg,
		logger: log,
		done:   make(chan struct{}),
	}

	if err := r.connect(); err != nil {
		return nil, err
	}

	// Start reconnection handler
	go r.handleReconnect()

	return r, nil
}

// connect establishes a connection to RabbitMQ
func (r *RabbitMQ) connect() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	conn, err := amqp.Dial(r.config.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Set prefetch count
	if err := channel.Qos(r.config.PrefetchCount, 0, false); err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Enable publisher confirms
	if err := channel.Confirm(false); err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to enable confirms: %w", err)
	}

	// Declare exchange
	if err := channel.ExchangeDeclare(
		r.config.ExchangeName,
		r.config.ExchangeType,
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,   // arguments
	); err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	r.conn = conn
	r.channel = channel
	r.connected = true
	r.notifyClose = make(chan *amqp.Error, 1)
	r.notifyConfirm = make(chan amqp.Confirmation, 1)
	r.conn.NotifyClose(r.notifyClose)
	r.channel.NotifyPublish(r.notifyConfirm)

	r.logger.Info().
		Str("exchange", r.config.ExchangeName).
		Msg("Connected to RabbitMQ")

	return nil
}

// handleReconnect handles automatic reconnection
func (r *RabbitMQ) handleReconnect() {
	for {
		select {
		case <-r.done:
			return
		case err := <-r.notifyClose:
			if err != nil {
				r.logger.Error().Err(err).Msg("RabbitMQ connection closed")
			}

			r.mu.Lock()
			r.connected = false
			r.reconnecting = true
			r.mu.Unlock()

			for i := 0; i < r.config.MaxReconnects; i++ {
				r.logger.Info().
					Int("attempt", i+1).
					Msg("Attempting to reconnect to RabbitMQ")

				if err := r.connect(); err == nil {
					r.mu.Lock()
					r.reconnecting = false
					r.mu.Unlock()
					break
				}

				time.Sleep(r.config.ReconnectDelay)
			}
		}
	}
}

// Close closes the RabbitMQ connection
func (r *RabbitMQ) Close() error {
	close(r.done)

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}

	r.connected = false
	r.logger.Info().Msg("RabbitMQ connection closed")

	return nil
}

// IsConnected returns whether RabbitMQ is connected
func (r *RabbitMQ) IsConnected() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.connected
}

// Channel returns the AMQP channel
func (r *RabbitMQ) Channel() *amqp.Channel {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.channel
}

// Publish publishes a message to the exchange
func (r *RabbitMQ) Publish(ctx context.Context, routingKey string, message []byte) error {
	r.mu.RLock()
	if !r.connected {
		r.mu.RUnlock()
		return fmt.Errorf("not connected to RabbitMQ")
	}
	channel := r.channel
	r.mu.RUnlock()

	err := channel.PublishWithContext(
		ctx,
		r.config.ExchangeName,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         message,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// DeclareQueue declares a queue
func (r *RabbitMQ) DeclareQueue(name string, durable bool) (amqp.Queue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.channel.QueueDeclare(
		name,
		durable,
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
}

// BindQueue binds a queue to the exchange
func (r *RabbitMQ) BindQueue(queueName, routingKey string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.channel.QueueBind(
		queueName,
		routingKey,
		r.config.ExchangeName,
		false, // no-wait
		nil,   // arguments
	)
}

// Consume starts consuming messages from a queue
func (r *RabbitMQ) Consume(queueName, consumerTag string) (<-chan amqp.Delivery, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.channel.Consume(
		queueName,
		consumerTag,
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // arguments
	)
}

// EventPublisher publishes domain events to RabbitMQ
type EventPublisher struct {
	rabbitmq *RabbitMQ
	logger   *logger.Logger
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(rabbitmq *RabbitMQ, log *logger.Logger) *EventPublisher {
	return &EventPublisher{
		rabbitmq: rabbitmq,
		logger:   log,
	}
}

// Publish publishes an event to RabbitMQ
func (p *EventPublisher) Publish(ctx context.Context, event cqrs.Event) error {
	// Create message envelope
	envelope := struct {
		EventType     string    `json:"event_type"`
		AggregateID   string    `json:"aggregate_id"`
		AggregateType string    `json:"aggregate_type"`
		OccurredAt    time.Time `json:"occurred_at"`
		Data          cqrs.Event `json:"data"`
	}{
		EventType:     event.EventName(),
		AggregateID:   event.AggregateID(),
		AggregateType: event.AggregateType(),
		OccurredAt:    event.OccurredAt(),
		Data:          event,
	}

	message, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Use aggregate type and event name as routing key
	routingKey := fmt.Sprintf("%s.%s", event.AggregateType(), event.EventName())

	if err := p.rabbitmq.Publish(ctx, routingKey, message); err != nil {
		return err
	}

	p.logger.Debug().
		Str("event_type", event.EventName()).
		Str("aggregate_id", event.AggregateID()).
		Str("routing_key", routingKey).
		Msg("Event published")

	return nil
}

// PublishBatch publishes multiple events
func (p *EventPublisher) PublishBatch(ctx context.Context, events []cqrs.Event) error {
	for _, event := range events {
		if err := p.Publish(ctx, event); err != nil {
			return err
		}
	}
	return nil
}


