package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventShipmentCreated       = "ShipmentCreated"
	EventShipmentStatusUpdated = "ShipmentStatusUpdated"
	EventShipmentDelivered     = "ShipmentDelivered"
)

type ShipmentCreatedEvent struct {
	cqrs.BaseEvent
	OrderID        string  `json:"order_id"`
	TrackingNumber string  `json:"tracking_number"`
	Carrier        string  `json:"carrier"`
	Address        Address `json:"address"`
}

func NewShipmentCreatedEvent(shipmentID, orderID, trackingNumber, carrier string, addr Address) *ShipmentCreatedEvent {
	return &ShipmentCreatedEvent{
		BaseEvent: cqrs.NewBaseEvent(shipmentID, "Shipment", EventShipmentCreated, 0),
		OrderID: orderID, TrackingNumber: trackingNumber, Carrier: carrier, Address: addr,
	}
}

type ShipmentStatusUpdatedEvent struct {
	cqrs.BaseEvent
	NewStatus   string `json:"new_status"`
	Location    string `json:"location"`
	Description string `json:"description"`
}

func NewShipmentStatusUpdatedEvent(shipmentID, status, location, description string) *ShipmentStatusUpdatedEvent {
	return &ShipmentStatusUpdatedEvent{
		BaseEvent: cqrs.NewBaseEvent(shipmentID, "Shipment", EventShipmentStatusUpdated, 0),
		NewStatus: status, Location: location, Description: description,
	}
}

type ShipmentDeliveredEvent struct {
	cqrs.BaseEvent
	Location string `json:"location"`
	SignedBy string `json:"signed_by"`
}

func NewShipmentDeliveredEvent(shipmentID, location, signedBy string) *ShipmentDeliveredEvent {
	return &ShipmentDeliveredEvent{
		BaseEvent: cqrs.NewBaseEvent(shipmentID, "Shipment", EventShipmentDelivered, 0),
		Location: location, SignedBy: signedBy,
	}
}

func RegisterShippingEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventShipmentCreated, func() cqrs.Event { return &ShipmentCreatedEvent{} })
	registry.Register(EventShipmentStatusUpdated, func() cqrs.Event { return &ShipmentStatusUpdatedEvent{} })
	registry.Register(EventShipmentDelivered, func() cqrs.Event { return &ShipmentDeliveredEvent{} })
}

type ShipmentReadModel struct {
	ID               string          `json:"id" bson:"_id"`
	ShipmentID       string          `json:"shipment_id" bson:"shipment_id"`
	OrderID          string          `json:"order_id" bson:"order_id"`
	TrackingNumber   string          `json:"tracking_number" bson:"tracking_number"`
	Carrier          string          `json:"carrier" bson:"carrier"`
	Status           string          `json:"status" bson:"status"`
	ShippingAddress  Address         `json:"shipping_address" bson:"shipping_address"`
	EstimatedDelivery *time.Time     `json:"estimated_delivery,omitempty" bson:"estimated_delivery,omitempty"`
	ActualDelivery   *time.Time      `json:"actual_delivery,omitempty" bson:"actual_delivery,omitempty"`
	TrackingHistory  []TrackingEvent `json:"tracking_history" bson:"tracking_history"`
	CreatedAt        time.Time       `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" bson:"updated_at"`
}


