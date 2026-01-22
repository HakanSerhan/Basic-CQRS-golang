package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrItemNotFound      = errors.New("inventory item not found")
	ErrReservationNotFound = errors.New("reservation not found")
	ErrInvalidQuantity   = errors.New("quantity must be greater than 0")
)

// InventoryItem is the aggregate root for inventory domain
type InventoryItem struct {
	*cqrs.BaseAggregate
	ProductID       string
	SKU             string
	WarehouseID     string
	Quantity        int
	ReservedQuantity int
	ReorderLevel    int
	ReorderQuantity int
	Reservations    map[string]*Reservation
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Reservation represents a stock reservation
type Reservation struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	Quantity  int       `json:"quantity"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// StockMovement represents a stock movement record
type StockMovement struct {
	ID            string    `json:"id"`
	ProductID     string    `json:"product_id"`
	WarehouseID   string    `json:"warehouse_id"`
	MovementType  string    `json:"movement_type"` // in, out, adjustment, transfer
	Quantity      int       `json:"quantity"`
	ReferenceID   string    `json:"reference_id"` // order_id, transfer_id, etc.
	ReferenceType string    `json:"reference_type"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

// NewInventoryItem creates a new inventory item
func NewInventoryItem(productID, sku, warehouseID string, initialQty, reorderLevel, reorderQty int) (*InventoryItem, error) {
	if productID == "" {
		return nil, errors.New("product ID is required")
	}

	item := &InventoryItem{
		BaseAggregate:   cqrs.NewBaseAggregate("InventoryItem"),
		ProductID:       productID,
		SKU:             sku,
		WarehouseID:     warehouseID,
		Quantity:        initialQty,
		ReservedQuantity: 0,
		ReorderLevel:    reorderLevel,
		ReorderQuantity: reorderQty,
		Reservations:    make(map[string]*Reservation),
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	event := NewInventoryItemCreatedEvent(item.GetID(), productID, sku, warehouseID, initialQty)
	item.ApplyChange(event, item.Apply)

	return item, nil
}

// NewInventoryItemFromID creates an inventory item with a specific ID
func NewInventoryItemFromID(id string) *InventoryItem {
	return &InventoryItem{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "InventoryItem"),
		Reservations:  make(map[string]*Reservation),
	}
}

// Apply applies an event to the inventory item
func (i *InventoryItem) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *InventoryItemCreatedEvent:
		i.ProductID = e.ProductID
		i.SKU = e.SKU
		i.WarehouseID = e.WarehouseID
		i.Quantity = e.InitialQuantity
		i.CreatedAt = e.OccurredAt()
		i.UpdatedAt = e.OccurredAt()

	case *StockAddedEvent:
		i.Quantity += e.Quantity
		i.UpdatedAt = e.OccurredAt()

	case *StockRemovedEvent:
		i.Quantity -= e.Quantity
		i.UpdatedAt = e.OccurredAt()

	case *StockReservedEvent:
		i.ReservedQuantity += e.Quantity
		i.Reservations[e.ReservationID] = &Reservation{
			ID:        e.ReservationID,
			OrderID:   e.OrderID,
			Quantity:  e.Quantity,
			ExpiresAt: e.ExpiresAt,
			CreatedAt: e.OccurredAt(),
		}
		i.UpdatedAt = e.OccurredAt()

	case *ReservationReleasedEvent:
		if res, ok := i.Reservations[e.ReservationID]; ok {
			i.ReservedQuantity -= res.Quantity
			delete(i.Reservations, e.ReservationID)
		}
		i.UpdatedAt = e.OccurredAt()

	case *ReservationConfirmedEvent:
		if res, ok := i.Reservations[e.ReservationID]; ok {
			i.Quantity -= res.Quantity
			i.ReservedQuantity -= res.Quantity
			delete(i.Reservations, e.ReservationID)
		}
		i.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// AvailableQuantity returns the available quantity
func (i *InventoryItem) AvailableQuantity() int {
	return i.Quantity - i.ReservedQuantity
}

// AddStock adds stock to the inventory
func (i *InventoryItem) AddStock(quantity int, reason, referenceID string) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	event := NewStockAddedEvent(i.GetID(), i.ProductID, quantity, reason, referenceID)
	return i.ApplyChange(event, i.Apply)
}

// RemoveStock removes stock from the inventory
func (i *InventoryItem) RemoveStock(quantity int, reason, referenceID string) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}
	if i.AvailableQuantity() < quantity {
		return ErrInsufficientStock
	}

	event := NewStockRemovedEvent(i.GetID(), i.ProductID, quantity, reason, referenceID)
	return i.ApplyChange(event, i.Apply)
}

// ReserveStock reserves stock for an order
func (i *InventoryItem) ReserveStock(orderID string, quantity int, duration time.Duration) (string, error) {
	if quantity <= 0 {
		return "", ErrInvalidQuantity
	}
	if i.AvailableQuantity() < quantity {
		return "", ErrInsufficientStock
	}

	reservationID := uuid.New().String()
	expiresAt := time.Now().Add(duration)

	event := NewStockReservedEvent(i.GetID(), i.ProductID, reservationID, orderID, quantity, expiresAt)
	if err := i.ApplyChange(event, i.Apply); err != nil {
		return "", err
	}

	return reservationID, nil
}

// ReleaseReservation releases a reservation
func (i *InventoryItem) ReleaseReservation(reservationID string) error {
	if _, ok := i.Reservations[reservationID]; !ok {
		return ErrReservationNotFound
	}

	event := NewReservationReleasedEvent(i.GetID(), reservationID)
	return i.ApplyChange(event, i.Apply)
}

// ConfirmReservation confirms a reservation (stock is actually deducted)
func (i *InventoryItem) ConfirmReservation(reservationID string) error {
	if _, ok := i.Reservations[reservationID]; !ok {
		return ErrReservationNotFound
	}

	event := NewReservationConfirmedEvent(i.GetID(), reservationID)
	return i.ApplyChange(event, i.Apply)
}

// NeedsReorder checks if the item needs to be reordered
func (i *InventoryItem) NeedsReorder() bool {
	return i.ReorderLevel > 0 && i.Quantity <= i.ReorderLevel
}

// IsLowStock checks if the item is low on stock
func (i *InventoryItem) IsLowStock() bool {
	return i.ReorderLevel > 0 && i.Quantity <= i.ReorderLevel*2
}


