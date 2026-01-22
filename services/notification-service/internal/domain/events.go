package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventNotificationCreated   = "NotificationCreated"
	EventNotificationSent      = "NotificationSent"
	EventNotificationDelivered = "NotificationDelivered"
	EventNotificationFailed    = "NotificationFailed"
	EventNotificationRead      = "NotificationRead"
)

type NotificationCreatedEvent struct {
	cqrs.BaseEvent
	UserID    string `json:"user_id"`
	Channel   string `json:"channel"`
	Type      string `json:"type"`
	Subject   string `json:"subject"`
	Recipient string `json:"recipient"`
}

func NewNotificationCreatedEvent(notificationID, userID, channel, notifType, subject, recipient string) *NotificationCreatedEvent {
	return &NotificationCreatedEvent{
		BaseEvent: cqrs.NewBaseEvent(notificationID, "Notification", EventNotificationCreated, 0),
		UserID: userID, Channel: channel, Type: notifType, Subject: subject, Recipient: recipient,
	}
}

type NotificationSentEvent struct {
	cqrs.BaseEvent
	ProviderID string `json:"provider_id"`
}

func NewNotificationSentEvent(notificationID, providerID string) *NotificationSentEvent {
	return &NotificationSentEvent{
		BaseEvent: cqrs.NewBaseEvent(notificationID, "Notification", EventNotificationSent, 0),
		ProviderID: providerID,
	}
}

type NotificationDeliveredEvent struct {
	cqrs.BaseEvent
}

func NewNotificationDeliveredEvent(notificationID string) *NotificationDeliveredEvent {
	return &NotificationDeliveredEvent{
		BaseEvent: cqrs.NewBaseEvent(notificationID, "Notification", EventNotificationDelivered, 0),
	}
}

type NotificationFailedEvent struct {
	cqrs.BaseEvent
	Reason string `json:"reason"`
}

func NewNotificationFailedEvent(notificationID, reason string) *NotificationFailedEvent {
	return &NotificationFailedEvent{
		BaseEvent: cqrs.NewBaseEvent(notificationID, "Notification", EventNotificationFailed, 0),
		Reason: reason,
	}
}

type NotificationReadEvent struct {
	cqrs.BaseEvent
}

func NewNotificationReadEvent(notificationID string) *NotificationReadEvent {
	return &NotificationReadEvent{
		BaseEvent: cqrs.NewBaseEvent(notificationID, "Notification", EventNotificationRead, 0),
	}
}

func RegisterNotificationEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventNotificationCreated, func() cqrs.Event { return &NotificationCreatedEvent{} })
	registry.Register(EventNotificationSent, func() cqrs.Event { return &NotificationSentEvent{} })
	registry.Register(EventNotificationDelivered, func() cqrs.Event { return &NotificationDeliveredEvent{} })
	registry.Register(EventNotificationFailed, func() cqrs.Event { return &NotificationFailedEvent{} })
	registry.Register(EventNotificationRead, func() cqrs.Event { return &NotificationReadEvent{} })
}

type NotificationReadModel struct {
	ID          string     `json:"id" bson:"_id"`
	NotificationID string  `json:"notification_id" bson:"notification_id"`
	UserID      string     `json:"user_id" bson:"user_id"`
	Channel     string     `json:"channel" bson:"channel"`
	Type        string     `json:"type" bson:"type"`
	Subject     string     `json:"subject" bson:"subject"`
	Content     string     `json:"content" bson:"content"`
	Recipient   string     `json:"recipient" bson:"recipient"`
	Status      string     `json:"status" bson:"status"`
	SentAt      *time.Time `json:"sent_at,omitempty" bson:"sent_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty" bson:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at" bson:"created_at"`
}


