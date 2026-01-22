package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventPaymentCreated    = "PaymentCreated"
	EventPaymentProcessing = "PaymentProcessing"
	EventPaymentCompleted  = "PaymentCompleted"
	EventPaymentFailed     = "PaymentFailed"
	EventRefundProcessed   = "RefundProcessed"
)

type PaymentCreatedEvent struct {
	cqrs.BaseEvent
	OrderID  string `json:"order_id"`
	UserID   string `json:"user_id"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Method   string `json:"method"`
}

func NewPaymentCreatedEvent(paymentID, orderID, userID, amount, currency, method string) *PaymentCreatedEvent {
	return &PaymentCreatedEvent{
		BaseEvent: cqrs.NewBaseEvent(paymentID, "Payment", EventPaymentCreated, 0),
		OrderID: orderID, UserID: userID, Amount: amount, Currency: currency, Method: method,
	}
}

type PaymentProcessingEvent struct {
	cqrs.BaseEvent
}

func NewPaymentProcessingEvent(paymentID string) *PaymentProcessingEvent {
	return &PaymentProcessingEvent{BaseEvent: cqrs.NewBaseEvent(paymentID, "Payment", EventPaymentProcessing, 0)}
}

type PaymentCompletedEvent struct {
	cqrs.BaseEvent
	TransactionID   string `json:"transaction_id"`
	GatewayResponse string `json:"gateway_response"`
}

func NewPaymentCompletedEvent(paymentID, txID, response string) *PaymentCompletedEvent {
	return &PaymentCompletedEvent{
		BaseEvent: cqrs.NewBaseEvent(paymentID, "Payment", EventPaymentCompleted, 0),
		TransactionID: txID, GatewayResponse: response,
	}
}

type PaymentFailedEvent struct {
	cqrs.BaseEvent
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
}

func NewPaymentFailedEvent(paymentID, errorCode, errorMessage string) *PaymentFailedEvent {
	return &PaymentFailedEvent{
		BaseEvent: cqrs.NewBaseEvent(paymentID, "Payment", EventPaymentFailed, 0),
		ErrorCode: errorCode, ErrorMessage: errorMessage,
	}
}

type RefundProcessedEvent struct {
	cqrs.BaseEvent
	RefundID string `json:"refund_id"`
	Amount   string `json:"amount"`
	Reason   string `json:"reason"`
}

func NewRefundProcessedEvent(paymentID, refundID, amount, reason string) *RefundProcessedEvent {
	return &RefundProcessedEvent{
		BaseEvent: cqrs.NewBaseEvent(paymentID, "Payment", EventRefundProcessed, 0),
		RefundID: refundID, Amount: amount, Reason: reason,
	}
}

func RegisterPaymentEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventPaymentCreated, func() cqrs.Event { return &PaymentCreatedEvent{} })
	registry.Register(EventPaymentProcessing, func() cqrs.Event { return &PaymentProcessingEvent{} })
	registry.Register(EventPaymentCompleted, func() cqrs.Event { return &PaymentCompletedEvent{} })
	registry.Register(EventPaymentFailed, func() cqrs.Event { return &PaymentFailedEvent{} })
	registry.Register(EventRefundProcessed, func() cqrs.Event { return &RefundProcessedEvent{} })
}

type PaymentReadModel struct {
	ID              string       `json:"id" bson:"_id"`
	PaymentID       string       `json:"payment_id" bson:"payment_id"`
	OrderID         string       `json:"order_id" bson:"order_id"`
	UserID          string       `json:"user_id" bson:"user_id"`
	Amount          string       `json:"amount" bson:"amount"`
	Currency        string       `json:"currency" bson:"currency"`
	Method          string       `json:"method" bson:"method"`
	Status          string       `json:"status" bson:"status"`
	TransactionID   string       `json:"transaction_id,omitempty" bson:"transaction_id,omitempty"`
	RefundedAmount  string       `json:"refunded_amount" bson:"refunded_amount"`
	Refunds         []RefundRead `json:"refunds" bson:"refunds"`
	CreatedAt       time.Time    `json:"created_at" bson:"created_at"`
	CompletedAt     *time.Time   `json:"completed_at,omitempty" bson:"completed_at,omitempty"`
}

type RefundRead struct {
	ID          string    `json:"id" bson:"id"`
	Amount      string    `json:"amount" bson:"amount"`
	Reason      string    `json:"reason" bson:"reason"`
	ProcessedAt time.Time `json:"processed_at" bson:"processed_at"`
}


