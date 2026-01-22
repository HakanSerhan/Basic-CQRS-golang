package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrInvalidAmount      = errors.New("amount must be greater than 0")
	ErrPaymentFailed      = errors.New("payment processing failed")
	ErrAlreadyRefunded    = errors.New("payment already refunded")
	ErrRefundExceedsAmount = errors.New("refund amount exceeds payment amount")
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

type PaymentMethod string

const (
	PaymentMethodCreditCard PaymentMethod = "credit_card"
	PaymentMethodDebitCard  PaymentMethod = "debit_card"
	PaymentMethodPayPal     PaymentMethod = "paypal"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodCrypto     PaymentMethod = "crypto"
)

// Payment is the aggregate root for payment domain
type Payment struct {
	*cqrs.BaseAggregate
	OrderID         string
	UserID          string
	Amount          decimal.Decimal
	Currency        string
	Method          PaymentMethod
	Status          PaymentStatus
	TransactionID   string
	GatewayResponse string
	RefundedAmount  decimal.Decimal
	Refunds         []Refund
	Metadata        map[string]string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CompletedAt     *time.Time
}

// Refund represents a refund record
type Refund struct {
	ID          string          `json:"id"`
	Amount      decimal.Decimal `json:"amount"`
	Reason      string          `json:"reason"`
	Status      string          `json:"status"`
	ProcessedAt time.Time       `json:"processed_at"`
}

// NewPayment creates a new payment
func NewPayment(orderID, userID string, amount decimal.Decimal, currency string, method PaymentMethod) (*Payment, error) {
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	payment := &Payment{
		BaseAggregate:  cqrs.NewBaseAggregate("Payment"),
		OrderID:        orderID,
		UserID:         userID,
		Amount:         amount,
		Currency:       currency,
		Method:         method,
		Status:         PaymentStatusPending,
		RefundedAmount: decimal.Zero,
		Refunds:        make([]Refund, 0),
		Metadata:       make(map[string]string),
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	event := NewPaymentCreatedEvent(payment.GetID(), orderID, userID, amount.String(), currency, string(method))
	payment.ApplyChange(event, payment.Apply)

	return payment, nil
}

// NewPaymentFromID creates a payment with a specific ID
func NewPaymentFromID(id string) *Payment {
	return &Payment{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "Payment"),
		Refunds:       make([]Refund, 0),
		Metadata:      make(map[string]string),
	}
}

// Apply applies an event to the payment aggregate
func (p *Payment) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *PaymentCreatedEvent:
		p.OrderID = e.OrderID
		p.UserID = e.UserID
		p.Amount, _ = decimal.NewFromString(e.Amount)
		p.Currency = e.Currency
		p.Method = PaymentMethod(e.Method)
		p.Status = PaymentStatusPending
		p.CreatedAt = e.OccurredAt()
		p.UpdatedAt = e.OccurredAt()

	case *PaymentProcessingEvent:
		p.Status = PaymentStatusProcessing
		p.UpdatedAt = e.OccurredAt()

	case *PaymentCompletedEvent:
		p.Status = PaymentStatusCompleted
		p.TransactionID = e.TransactionID
		p.GatewayResponse = e.GatewayResponse
		now := e.OccurredAt()
		p.CompletedAt = &now
		p.UpdatedAt = e.OccurredAt()

	case *PaymentFailedEvent:
		p.Status = PaymentStatusFailed
		p.GatewayResponse = e.ErrorMessage
		p.UpdatedAt = e.OccurredAt()

	case *RefundProcessedEvent:
		refundAmount, _ := decimal.NewFromString(e.Amount)
		p.RefundedAmount = p.RefundedAmount.Add(refundAmount)
		p.Refunds = append(p.Refunds, Refund{
			ID:          e.RefundID,
			Amount:      refundAmount,
			Reason:      e.Reason,
			Status:      "completed",
			ProcessedAt: e.OccurredAt(),
		})
		if p.RefundedAmount.Equal(p.Amount) {
			p.Status = PaymentStatusRefunded
		} else {
			p.Status = PaymentStatusPartiallyRefunded
		}
		p.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// Process starts processing the payment
func (p *Payment) Process() error {
	event := NewPaymentProcessingEvent(p.GetID())
	return p.ApplyChange(event, p.Apply)
}

// Complete marks the payment as completed
func (p *Payment) Complete(transactionID, gatewayResponse string) error {
	event := NewPaymentCompletedEvent(p.GetID(), transactionID, gatewayResponse)
	return p.ApplyChange(event, p.Apply)
}

// Fail marks the payment as failed
func (p *Payment) Fail(errorCode, errorMessage string) error {
	event := NewPaymentFailedEvent(p.GetID(), errorCode, errorMessage)
	return p.ApplyChange(event, p.Apply)
}

// Refund processes a refund
func (p *Payment) Refund(amount decimal.Decimal, reason string) error {
	if p.Status == PaymentStatusRefunded {
		return ErrAlreadyRefunded
	}

	remainingAmount := p.Amount.Sub(p.RefundedAmount)
	if amount.GreaterThan(remainingAmount) {
		return ErrRefundExceedsAmount
	}

	refundID := uuid.New().String()
	event := NewRefundProcessedEvent(p.GetID(), refundID, amount.String(), reason)
	return p.ApplyChange(event, p.Apply)
}

// CanBeRefunded checks if the payment can be refunded
func (p *Payment) CanBeRefunded() bool {
	return p.Status == PaymentStatusCompleted || p.Status == PaymentStatusPartiallyRefunded
}

// RemainingRefundable returns the remaining refundable amount
func (p *Payment) RemainingRefundable() decimal.Decimal {
	return p.Amount.Sub(p.RefundedAmount)
}


