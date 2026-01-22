package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventOrderCreated        = "OrderCreated"
	EventOrderStatusChanged  = "OrderStatusChanged"
	EventOrderCancelled      = "OrderCancelled"
	EventPaymentAssigned     = "PaymentAssigned"
	EventShipmentAssigned    = "ShipmentAssigned"
)

type OrderCreatedEvent struct {
	cqrs.BaseEvent
	OrderNumber     string      `json:"order_number"`
	UserID          string      `json:"user_id"`
	Items           []OrderItem `json:"items"`
	ShippingAddress Address     `json:"shipping_address"`
	SubTotal        string      `json:"subtotal"`
}

func NewOrderCreatedEvent(orderID, orderNumber, userID string, items []OrderItem, addr Address, subtotal string) *OrderCreatedEvent {
	return &OrderCreatedEvent{
		BaseEvent:       cqrs.NewBaseEvent(orderID, "Order", EventOrderCreated, 0),
		OrderNumber:     orderNumber,
		UserID:          userID,
		Items:           items,
		ShippingAddress: addr,
		SubTotal:        subtotal,
	}
}

type OrderStatusChangedEvent struct {
	cqrs.BaseEvent
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
	Note      string `json:"note,omitempty"`
}

func NewOrderStatusChangedEvent(orderID, newStatus, note string) *OrderStatusChangedEvent {
	return &OrderStatusChangedEvent{
		BaseEvent: cqrs.NewBaseEvent(orderID, "Order", EventOrderStatusChanged, 0),
		NewStatus: newStatus,
		Note:      note,
	}
}

type OrderCancelledEvent struct {
	cqrs.BaseEvent
	Reason string `json:"reason"`
}

func NewOrderCancelledEvent(orderID, reason string) *OrderCancelledEvent {
	return &OrderCancelledEvent{
		BaseEvent: cqrs.NewBaseEvent(orderID, "Order", EventOrderCancelled, 0),
		Reason:    reason,
	}
}

type PaymentAssignedEvent struct {
	cqrs.BaseEvent
	PaymentID string `json:"payment_id"`
}

func NewPaymentAssignedEvent(orderID, paymentID string) *PaymentAssignedEvent {
	return &PaymentAssignedEvent{
		BaseEvent: cqrs.NewBaseEvent(orderID, "Order", EventPaymentAssigned, 0),
		PaymentID: paymentID,
	}
}

type ShipmentAssignedEvent struct {
	cqrs.BaseEvent
	ShipmentID string `json:"shipment_id"`
}

func NewShipmentAssignedEvent(orderID, shipmentID string) *ShipmentAssignedEvent {
	return &ShipmentAssignedEvent{
		BaseEvent:  cqrs.NewBaseEvent(orderID, "Order", EventShipmentAssigned, 0),
		ShipmentID: shipmentID,
	}
}

func RegisterOrderEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventOrderCreated, func() cqrs.Event { return &OrderCreatedEvent{} })
	registry.Register(EventOrderStatusChanged, func() cqrs.Event { return &OrderStatusChangedEvent{} })
	registry.Register(EventOrderCancelled, func() cqrs.Event { return &OrderCancelledEvent{} })
	registry.Register(EventPaymentAssigned, func() cqrs.Event { return &PaymentAssignedEvent{} })
	registry.Register(EventShipmentAssigned, func() cqrs.Event { return &ShipmentAssignedEvent{} })
}

// OrderReadModel represents the read model for order
type OrderReadModel struct {
	ID              string          `json:"id" bson:"_id"`
	OrderID         string          `json:"order_id" bson:"order_id"`
	OrderNumber     string          `json:"order_number" bson:"order_number"`
	User            UserInfo        `json:"user" bson:"user"`
	Items           []OrderItemRead `json:"items" bson:"items"`
	ShippingAddress Address         `json:"shipping_address" bson:"shipping_address"`
	BillingAddress  Address         `json:"billing_address" bson:"billing_address"`
	SubTotal        string          `json:"subtotal" bson:"subtotal"`
	ShippingCost    string          `json:"shipping_cost" bson:"shipping_cost"`
	TaxAmount       string          `json:"tax_amount" bson:"tax_amount"`
	DiscountAmount  string          `json:"discount_amount" bson:"discount_amount"`
	Total           string          `json:"total" bson:"total"`
	Status          string          `json:"status" bson:"status"`
	PaymentInfo     *PaymentInfo    `json:"payment_info,omitempty" bson:"payment_info,omitempty"`
	ShippingInfo    *ShippingInfo   `json:"shipping_info,omitempty" bson:"shipping_info,omitempty"`
	Timeline        []OrderTimeline `json:"timeline" bson:"timeline"`
	CancelReason    string          `json:"cancel_reason,omitempty" bson:"cancel_reason,omitempty"`
	CreatedAt       time.Time       `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" bson:"updated_at"`
}

type UserInfo struct {
	ID    string `json:"id" bson:"id"`
	Name  string `json:"name" bson:"name"`
	Email string `json:"email" bson:"email"`
}

type OrderItemRead struct {
	ProductID  string            `json:"product_id" bson:"product_id"`
	SKU        string            `json:"sku" bson:"sku"`
	Name       string            `json:"name" bson:"name"`
	Price      string            `json:"price" bson:"price"`
	Quantity   int               `json:"quantity" bson:"quantity"`
	Subtotal   string            `json:"subtotal" bson:"subtotal"`
	ImageURL   string            `json:"image_url" bson:"image_url"`
	Attributes map[string]string `json:"attributes,omitempty" bson:"attributes,omitempty"`
}

type PaymentInfo struct {
	ID     string `json:"id" bson:"id"`
	Method string `json:"method" bson:"method"`
	Status string `json:"status" bson:"status"`
}

type ShippingInfo struct {
	ID       string `json:"id" bson:"id"`
	Carrier  string `json:"carrier" bson:"carrier"`
	Tracking string `json:"tracking" bson:"tracking"`
	Status   string `json:"status" bson:"status"`
}


