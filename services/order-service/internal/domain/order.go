package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrOrderNotFound        = errors.New("order not found")
	ErrInvalidOrderStatus   = errors.New("invalid order status transition")
	ErrOrderAlreadyCancelled = errors.New("order already cancelled")
	ErrOrderAlreadyCompleted = errors.New("order already completed")
	ErrEmptyOrder           = errors.New("order must have at least one item")
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending           OrderStatus = "pending"
	OrderStatusAwaitingPayment   OrderStatus = "awaiting_payment"
	OrderStatusPaymentConfirmed  OrderStatus = "payment_confirmed"
	OrderStatusProcessing        OrderStatus = "processing"
	OrderStatusShipped           OrderStatus = "shipped"
	OrderStatusDelivered         OrderStatus = "delivered"
	OrderStatusCompleted         OrderStatus = "completed"
	OrderStatusCancelled         OrderStatus = "cancelled"
	OrderStatusRefunded          OrderStatus = "refunded"
)

// Order is the aggregate root for order domain
type Order struct {
	*cqrs.BaseAggregate
	OrderNumber      string
	UserID           string
	Items            []OrderItem
	ShippingAddress  Address
	BillingAddress   Address
	SubTotal         decimal.Decimal
	ShippingCost     decimal.Decimal
	TaxAmount        decimal.Decimal
	DiscountAmount   decimal.Decimal
	Total            decimal.Decimal
	Status           OrderStatus
	PaymentID        string
	ShipmentID       string
	Notes            string
	CancelReason     string
	Timeline         []OrderTimeline
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// OrderItem represents an item in the order
type OrderItem struct {
	ID          string          `json:"id"`
	ProductID   string          `json:"product_id"`
	SKU         string          `json:"sku"`
	Name        string          `json:"name"`
	Price       decimal.Decimal `json:"price"`
	Quantity    int             `json:"quantity"`
	Subtotal    decimal.Decimal `json:"subtotal"`
	ImageURL    string          `json:"image_url"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// Address represents shipping/billing address
type Address struct {
	Name       string `json:"name"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
}

// OrderTimeline represents order status history
type OrderTimeline struct {
	Status    OrderStatus `json:"status"`
	Note      string      `json:"note,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewOrder creates a new order
func NewOrder(userID string, items []OrderItem, shippingAddr, billingAddr Address) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	subTotal := decimal.Zero
	for _, item := range items {
		subTotal = subTotal.Add(item.Subtotal)
	}

	order := &Order{
		BaseAggregate:   cqrs.NewBaseAggregate("Order"),
		OrderNumber:     generateOrderNumber(),
		UserID:          userID,
		Items:           items,
		ShippingAddress: shippingAddr,
		BillingAddress:  billingAddr,
		SubTotal:        subTotal,
		ShippingCost:    decimal.Zero,
		TaxAmount:       decimal.Zero,
		DiscountAmount:  decimal.Zero,
		Total:           subTotal,
		Status:          OrderStatusPending,
		Timeline:        make([]OrderTimeline, 0),
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	event := NewOrderCreatedEvent(order.GetID(), order.OrderNumber, userID, items, shippingAddr, subTotal.String())
	order.ApplyChange(event, order.Apply)

	return order, nil
}

// NewOrderFromID creates an order with a specific ID
func NewOrderFromID(id string) *Order {
	return &Order{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "Order"),
		Items:         make([]OrderItem, 0),
		Timeline:      make([]OrderTimeline, 0),
	}
}

// Apply applies an event to the order aggregate
func (o *Order) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *OrderCreatedEvent:
		o.OrderNumber = e.OrderNumber
		o.UserID = e.UserID
		o.Items = e.Items
		o.ShippingAddress = e.ShippingAddress
		o.SubTotal, _ = decimal.NewFromString(e.SubTotal)
		o.Total = o.SubTotal
		o.Status = OrderStatusPending
		o.Timeline = append(o.Timeline, OrderTimeline{
			Status: OrderStatusPending, Timestamp: e.OccurredAt(),
		})
		o.CreatedAt = e.OccurredAt()
		o.UpdatedAt = e.OccurredAt()

	case *OrderStatusChangedEvent:
		o.Status = OrderStatus(e.NewStatus)
		if e.Note != "" {
			o.Notes = e.Note
		}
		o.Timeline = append(o.Timeline, OrderTimeline{
			Status: OrderStatus(e.NewStatus), Note: e.Note, Timestamp: e.OccurredAt(),
		})
		o.UpdatedAt = e.OccurredAt()

	case *OrderCancelledEvent:
		o.Status = OrderStatusCancelled
		o.CancelReason = e.Reason
		o.Timeline = append(o.Timeline, OrderTimeline{
			Status: OrderStatusCancelled, Note: e.Reason, Timestamp: e.OccurredAt(),
		})
		o.UpdatedAt = e.OccurredAt()

	case *PaymentAssignedEvent:
		o.PaymentID = e.PaymentID
		o.UpdatedAt = e.OccurredAt()

	case *ShipmentAssignedEvent:
		o.ShipmentID = e.ShipmentID
		o.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// ConfirmPayment confirms payment for the order
func (o *Order) ConfirmPayment(paymentID string) error {
	if o.Status == OrderStatusCancelled {
		return ErrOrderAlreadyCancelled
	}

	event := NewPaymentAssignedEvent(o.GetID(), paymentID)
	if err := o.ApplyChange(event, o.Apply); err != nil {
		return err
	}

	statusEvent := NewOrderStatusChangedEvent(o.GetID(), string(OrderStatusPaymentConfirmed), "Payment confirmed")
	return o.ApplyChange(statusEvent, o.Apply)
}

// StartProcessing starts processing the order
func (o *Order) StartProcessing() error {
	if o.Status != OrderStatusPaymentConfirmed {
		return ErrInvalidOrderStatus
	}

	event := NewOrderStatusChangedEvent(o.GetID(), string(OrderStatusProcessing), "Order is being processed")
	return o.ApplyChange(event, o.Apply)
}

// Ship marks the order as shipped
func (o *Order) Ship(shipmentID string) error {
	if o.Status != OrderStatusProcessing {
		return ErrInvalidOrderStatus
	}

	shipEvent := NewShipmentAssignedEvent(o.GetID(), shipmentID)
	if err := o.ApplyChange(shipEvent, o.Apply); err != nil {
		return err
	}

	statusEvent := NewOrderStatusChangedEvent(o.GetID(), string(OrderStatusShipped), "Order shipped")
	return o.ApplyChange(statusEvent, o.Apply)
}

// Deliver marks the order as delivered
func (o *Order) Deliver() error {
	if o.Status != OrderStatusShipped {
		return ErrInvalidOrderStatus
	}

	event := NewOrderStatusChangedEvent(o.GetID(), string(OrderStatusDelivered), "Order delivered")
	return o.ApplyChange(event, o.Apply)
}

// Complete marks the order as completed
func (o *Order) Complete() error {
	if o.Status != OrderStatusDelivered {
		return ErrInvalidOrderStatus
	}

	event := NewOrderStatusChangedEvent(o.GetID(), string(OrderStatusCompleted), "Order completed")
	return o.ApplyChange(event, o.Apply)
}

// Cancel cancels the order
func (o *Order) Cancel(reason string) error {
	if o.Status == OrderStatusCancelled {
		return ErrOrderAlreadyCancelled
	}
	if o.Status == OrderStatusCompleted || o.Status == OrderStatusDelivered {
		return ErrOrderAlreadyCompleted
	}

	event := NewOrderCancelledEvent(o.GetID(), reason)
	return o.ApplyChange(event, o.Apply)
}

// CanBeCancelled checks if the order can be cancelled
func (o *Order) CanBeCancelled() bool {
	return o.Status != OrderStatusCancelled &&
		o.Status != OrderStatusCompleted &&
		o.Status != OrderStatusDelivered &&
		o.Status != OrderStatusShipped
}

func generateOrderNumber() string {
	return "ORD-" + time.Now().Format("20060102") + "-" + uuid.New().String()[:8]
}


