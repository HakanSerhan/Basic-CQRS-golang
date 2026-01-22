package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventInventoryItemCreated  = "InventoryItemCreated"
	EventStockAdded            = "StockAdded"
	EventStockRemoved          = "StockRemoved"
	EventStockReserved         = "StockReserved"
	EventReservationReleased   = "ReservationReleased"
	EventReservationConfirmed  = "ReservationConfirmed"
	EventLowStockAlert         = "LowStockAlert"
)

type InventoryItemCreatedEvent struct {
	cqrs.BaseEvent
	ProductID       string `json:"product_id"`
	SKU             string `json:"sku"`
	WarehouseID     string `json:"warehouse_id"`
	InitialQuantity int    `json:"initial_quantity"`
}

func NewInventoryItemCreatedEvent(itemID, productID, sku, warehouseID string, qty int) *InventoryItemCreatedEvent {
	return &InventoryItemCreatedEvent{
		BaseEvent:       cqrs.NewBaseEvent(itemID, "InventoryItem", EventInventoryItemCreated, 0),
		ProductID:       productID,
		SKU:             sku,
		WarehouseID:     warehouseID,
		InitialQuantity: qty,
	}
}

type StockAddedEvent struct {
	cqrs.BaseEvent
	ProductID   string `json:"product_id"`
	Quantity    int    `json:"quantity"`
	Reason      string `json:"reason"`
	ReferenceID string `json:"reference_id"`
}

func NewStockAddedEvent(itemID, productID string, qty int, reason, refID string) *StockAddedEvent {
	return &StockAddedEvent{
		BaseEvent:   cqrs.NewBaseEvent(itemID, "InventoryItem", EventStockAdded, 0),
		ProductID:   productID,
		Quantity:    qty,
		Reason:      reason,
		ReferenceID: refID,
	}
}

type StockRemovedEvent struct {
	cqrs.BaseEvent
	ProductID   string `json:"product_id"`
	Quantity    int    `json:"quantity"`
	Reason      string `json:"reason"`
	ReferenceID string `json:"reference_id"`
}

func NewStockRemovedEvent(itemID, productID string, qty int, reason, refID string) *StockRemovedEvent {
	return &StockRemovedEvent{
		BaseEvent:   cqrs.NewBaseEvent(itemID, "InventoryItem", EventStockRemoved, 0),
		ProductID:   productID,
		Quantity:    qty,
		Reason:      reason,
		ReferenceID: refID,
	}
}

type StockReservedEvent struct {
	cqrs.BaseEvent
	ProductID     string    `json:"product_id"`
	ReservationID string    `json:"reservation_id"`
	OrderID       string    `json:"order_id"`
	Quantity      int       `json:"quantity"`
	ExpiresAt     time.Time `json:"expires_at"`
}

func NewStockReservedEvent(itemID, productID, reservationID, orderID string, qty int, expiresAt time.Time) *StockReservedEvent {
	return &StockReservedEvent{
		BaseEvent:     cqrs.NewBaseEvent(itemID, "InventoryItem", EventStockReserved, 0),
		ProductID:     productID,
		ReservationID: reservationID,
		OrderID:       orderID,
		Quantity:      qty,
		ExpiresAt:     expiresAt,
	}
}

type ReservationReleasedEvent struct {
	cqrs.BaseEvent
	ReservationID string `json:"reservation_id"`
}

func NewReservationReleasedEvent(itemID, reservationID string) *ReservationReleasedEvent {
	return &ReservationReleasedEvent{
		BaseEvent:     cqrs.NewBaseEvent(itemID, "InventoryItem", EventReservationReleased, 0),
		ReservationID: reservationID,
	}
}

type ReservationConfirmedEvent struct {
	cqrs.BaseEvent
	ReservationID string `json:"reservation_id"`
}

func NewReservationConfirmedEvent(itemID, reservationID string) *ReservationConfirmedEvent {
	return &ReservationConfirmedEvent{
		BaseEvent:     cqrs.NewBaseEvent(itemID, "InventoryItem", EventReservationConfirmed, 0),
		ReservationID: reservationID,
	}
}

func RegisterInventoryEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventInventoryItemCreated, func() cqrs.Event { return &InventoryItemCreatedEvent{} })
	registry.Register(EventStockAdded, func() cqrs.Event { return &StockAddedEvent{} })
	registry.Register(EventStockRemoved, func() cqrs.Event { return &StockRemovedEvent{} })
	registry.Register(EventStockReserved, func() cqrs.Event { return &StockReservedEvent{} })
	registry.Register(EventReservationReleased, func() cqrs.Event { return &ReservationReleasedEvent{} })
	registry.Register(EventReservationConfirmed, func() cqrs.Event { return &ReservationConfirmedEvent{} })
}

// InventoryReadModel represents the read model for inventory
type InventoryReadModel struct {
	ID               string                   `json:"id" bson:"_id"`
	ItemID           string                   `json:"item_id" bson:"item_id"`
	ProductID        string                   `json:"product_id" bson:"product_id"`
	SKU              string                   `json:"sku" bson:"sku"`
	WarehouseID      string                   `json:"warehouse_id" bson:"warehouse_id"`
	Quantity         int                      `json:"quantity" bson:"quantity"`
	ReservedQuantity int                      `json:"reserved_quantity" bson:"reserved_quantity"`
	AvailableQuantity int                     `json:"available_quantity" bson:"available_quantity"`
	ReorderLevel     int                      `json:"reorder_level" bson:"reorder_level"`
	IsLowStock       bool                     `json:"is_low_stock" bson:"is_low_stock"`
	Reservations     []ReservationReadModel   `json:"reservations" bson:"reservations"`
	UpdatedAt        time.Time                `json:"updated_at" bson:"updated_at"`
}

type ReservationReadModel struct {
	ID        string    `json:"id" bson:"id"`
	OrderID   string    `json:"order_id" bson:"order_id"`
	Quantity  int       `json:"quantity" bson:"quantity"`
	ExpiresAt time.Time `json:"expires_at" bson:"expires_at"`
}


