package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrShipmentNotFound = errors.New("shipment not found")
	ErrInvalidCarrier   = errors.New("invalid carrier")
)

type ShipmentStatus string

const (
	ShipmentStatusPending     ShipmentStatus = "pending"
	ShipmentStatusPickedUp    ShipmentStatus = "picked_up"
	ShipmentStatusInTransit   ShipmentStatus = "in_transit"
	ShipmentStatusOutForDelivery ShipmentStatus = "out_for_delivery"
	ShipmentStatusDelivered   ShipmentStatus = "delivered"
	ShipmentStatusFailed      ShipmentStatus = "failed"
	ShipmentStatusReturned    ShipmentStatus = "returned"
)

// Shipment is the aggregate root for shipping domain
type Shipment struct {
	*cqrs.BaseAggregate
	OrderID          string
	TrackingNumber   string
	Carrier          string
	Status           ShipmentStatus
	ShippingAddress  Address
	Weight           float64
	Dimensions       Dimensions
	EstimatedDelivery *time.Time
	ActualDelivery   *time.Time
	TrackingHistory  []TrackingEvent
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Address struct {
	Name       string `json:"name"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
}

type Dimensions struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Unit   string  `json:"unit"`
}

type TrackingEvent struct {
	Status      ShipmentStatus `json:"status"`
	Location    string         `json:"location"`
	Description string         `json:"description"`
	Timestamp   time.Time      `json:"timestamp"`
}

// NewShipment creates a new shipment
func NewShipment(orderID string, address Address, carrier string) (*Shipment, error) {
	if carrier == "" {
		return nil, ErrInvalidCarrier
	}

	shipment := &Shipment{
		BaseAggregate:   cqrs.NewBaseAggregate("Shipment"),
		OrderID:         orderID,
		TrackingNumber:  generateTrackingNumber(),
		Carrier:         carrier,
		Status:          ShipmentStatusPending,
		ShippingAddress: address,
		TrackingHistory: make([]TrackingEvent, 0),
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	event := NewShipmentCreatedEvent(shipment.GetID(), orderID, shipment.TrackingNumber, carrier, address)
	shipment.ApplyChange(event, shipment.Apply)

	return shipment, nil
}

// NewShipmentFromID creates a shipment with a specific ID
func NewShipmentFromID(id string) *Shipment {
	return &Shipment{
		BaseAggregate:   cqrs.NewBaseAggregateWithID(id, "Shipment"),
		TrackingHistory: make([]TrackingEvent, 0),
	}
}

// Apply applies an event to the shipment aggregate
func (s *Shipment) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *ShipmentCreatedEvent:
		s.OrderID = e.OrderID
		s.TrackingNumber = e.TrackingNumber
		s.Carrier = e.Carrier
		s.ShippingAddress = e.Address
		s.Status = ShipmentStatusPending
		s.CreatedAt = e.OccurredAt()
		s.UpdatedAt = e.OccurredAt()
		s.addTrackingEvent(ShipmentStatusPending, "", "Shipment created")

	case *ShipmentStatusUpdatedEvent:
		s.Status = ShipmentStatus(e.NewStatus)
		s.addTrackingEvent(ShipmentStatus(e.NewStatus), e.Location, e.Description)
		s.UpdatedAt = e.OccurredAt()

	case *ShipmentDeliveredEvent:
		s.Status = ShipmentStatusDelivered
		now := e.OccurredAt()
		s.ActualDelivery = &now
		s.addTrackingEvent(ShipmentStatusDelivered, e.Location, "Package delivered")
		s.UpdatedAt = e.OccurredAt()
	}

	return nil
}

func (s *Shipment) addTrackingEvent(status ShipmentStatus, location, description string) {
	s.TrackingHistory = append(s.TrackingHistory, TrackingEvent{
		Status:      status,
		Location:    location,
		Description: description,
		Timestamp:   time.Now().UTC(),
	})
}

// UpdateStatus updates the shipment status
func (s *Shipment) UpdateStatus(status ShipmentStatus, location, description string) error {
	event := NewShipmentStatusUpdatedEvent(s.GetID(), string(status), location, description)
	return s.ApplyChange(event, s.Apply)
}

// MarkDelivered marks the shipment as delivered
func (s *Shipment) MarkDelivered(location, signedBy string) error {
	event := NewShipmentDeliveredEvent(s.GetID(), location, signedBy)
	return s.ApplyChange(event, s.Apply)
}

// PickUp marks the shipment as picked up
func (s *Shipment) PickUp(location string) error {
	return s.UpdateStatus(ShipmentStatusPickedUp, location, "Package picked up by carrier")
}

// InTransit marks the shipment as in transit
func (s *Shipment) InTransit(location string) error {
	return s.UpdateStatus(ShipmentStatusInTransit, location, "Package in transit")
}

// OutForDelivery marks the shipment as out for delivery
func (s *Shipment) OutForDelivery(location string) error {
	return s.UpdateStatus(ShipmentStatusOutForDelivery, location, "Package out for delivery")
}

func generateTrackingNumber() string {
	return "TRK" + time.Now().Format("20060102") + uuid.New().String()[:8]
}


