package domain

import (
	"errors"
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrInvalidChannel       = errors.New("invalid notification channel")
	ErrMissingRecipient     = errors.New("recipient is required")
)

type NotificationChannel string

const (
	ChannelEmail NotificationChannel = "email"
	ChannelSMS   NotificationChannel = "sms"
	ChannelPush  NotificationChannel = "push"
)

type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"
	NotificationStatusSent      NotificationStatus = "sent"
	NotificationStatusDelivered NotificationStatus = "delivered"
	NotificationStatusFailed    NotificationStatus = "failed"
	NotificationStatusRead      NotificationStatus = "read"
)

// Notification is the aggregate root for notification domain
type Notification struct {
	*cqrs.BaseAggregate
	UserID      string
	Channel     NotificationChannel
	Type        string // order_confirmation, shipping_update, etc.
	Subject     string
	Content     string
	Recipient   string // email address, phone number, device token
	Status      NotificationStatus
	Metadata    map[string]string
	SentAt      *time.Time
	DeliveredAt *time.Time
	ReadAt      *time.Time
	FailReason  string
	RetryCount  int
	CreatedAt   time.Time
}

// NewNotification creates a new notification
func NewNotification(userID string, channel NotificationChannel, notifType, subject, content, recipient string) (*Notification, error) {
	if recipient == "" {
		return nil, ErrMissingRecipient
	}

	notification := &Notification{
		BaseAggregate: cqrs.NewBaseAggregate("Notification"),
		UserID:        userID,
		Channel:       channel,
		Type:          notifType,
		Subject:       subject,
		Content:       content,
		Recipient:     recipient,
		Status:        NotificationStatusPending,
		Metadata:      make(map[string]string),
		RetryCount:    0,
		CreatedAt:     time.Now().UTC(),
	}

	event := NewNotificationCreatedEvent(notification.GetID(), userID, string(channel), notifType, subject, recipient)
	notification.ApplyChange(event, notification.Apply)

	return notification, nil
}

// NewNotificationFromID creates a notification with a specific ID
func NewNotificationFromID(id string) *Notification {
	return &Notification{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "Notification"),
		Metadata:      make(map[string]string),
	}
}

// Apply applies an event to the notification aggregate
func (n *Notification) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *NotificationCreatedEvent:
		n.UserID = e.UserID
		n.Channel = NotificationChannel(e.Channel)
		n.Type = e.Type
		n.Subject = e.Subject
		n.Recipient = e.Recipient
		n.Status = NotificationStatusPending
		n.CreatedAt = e.OccurredAt()

	case *NotificationSentEvent:
		n.Status = NotificationStatusSent
		now := e.OccurredAt()
		n.SentAt = &now

	case *NotificationDeliveredEvent:
		n.Status = NotificationStatusDelivered
		now := e.OccurredAt()
		n.DeliveredAt = &now

	case *NotificationFailedEvent:
		n.Status = NotificationStatusFailed
		n.FailReason = e.Reason
		n.RetryCount++

	case *NotificationReadEvent:
		n.Status = NotificationStatusRead
		now := e.OccurredAt()
		n.ReadAt = &now
	}

	return nil
}

// MarkSent marks the notification as sent
func (n *Notification) MarkSent(providerID string) error {
	event := NewNotificationSentEvent(n.GetID(), providerID)
	return n.ApplyChange(event, n.Apply)
}

// MarkDelivered marks the notification as delivered
func (n *Notification) MarkDelivered() error {
	event := NewNotificationDeliveredEvent(n.GetID())
	return n.ApplyChange(event, n.Apply)
}

// MarkFailed marks the notification as failed
func (n *Notification) MarkFailed(reason string) error {
	event := NewNotificationFailedEvent(n.GetID(), reason)
	return n.ApplyChange(event, n.Apply)
}

// MarkRead marks the notification as read
func (n *Notification) MarkRead() error {
	event := NewNotificationReadEvent(n.GetID())
	return n.ApplyChange(event, n.Apply)
}

// CanRetry checks if the notification can be retried
func (n *Notification) CanRetry(maxRetries int) bool {
	return n.Status == NotificationStatusFailed && n.RetryCount < maxRetries
}

// NotificationTemplate represents a notification template
type NotificationTemplate struct {
	ID          string
	Name        string
	Channel     NotificationChannel
	Type        string
	Subject     string
	Content     string
	Variables   []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}


