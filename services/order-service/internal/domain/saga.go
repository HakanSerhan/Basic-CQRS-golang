package domain

import (
	"context"
	"time"
)

// OrderSaga orchestrates the order creation process
type OrderSaga struct {
	orderID        string
	steps          []SagaStep
	currentStep    int
	compensations  []CompensationStep
	status         SagaStatus
	startedAt      time.Time
	completedAt    *time.Time
}

// SagaStatus represents the status of a saga
type SagaStatus string

const (
	SagaStatusPending    SagaStatus = "pending"
	SagaStatusRunning    SagaStatus = "running"
	SagaStatusCompleted  SagaStatus = "completed"
	SagaStatusFailed     SagaStatus = "failed"
	SagaStatusCompensating SagaStatus = "compensating"
	SagaStatusCompensated  SagaStatus = "compensated"
)

// SagaStep represents a step in the saga
type SagaStep interface {
	Name() string
	Execute(ctx context.Context) error
	Compensate(ctx context.Context) error
}

// CompensationStep records a completed step that may need compensation
type CompensationStep struct {
	Step        SagaStep
	CompletedAt time.Time
}

// CreateOrderSagaSteps defines the steps for order creation
type CreateOrderSagaSteps struct {
	// Step 1: Validate cart and create order
	ValidateAndCreateOrder ValidateOrderStep
	// Step 2: Reserve inventory
	ReserveInventory ReserveInventoryStep
	// Step 3: Process payment
	ProcessPayment ProcessPaymentStep
	// Step 4: Confirm inventory reservation
	ConfirmInventory ConfirmInventoryStep
	// Step 5: Create shipment
	CreateShipment CreateShipmentStep
	// Step 6: Send notification
	SendNotification SendNotificationStep
}

// ValidateOrderStep validates and creates the order
type ValidateOrderStep struct {
	OrderID string
	UserID  string
	CartID  string
}

func (s ValidateOrderStep) Name() string { return "ValidateAndCreateOrder" }
func (s ValidateOrderStep) Execute(ctx context.Context) error {
	// Validate cart, check products, create order
	return nil
}
func (s ValidateOrderStep) Compensate(ctx context.Context) error {
	// Cancel order
	return nil
}

// ReserveInventoryStep reserves inventory for order items
type ReserveInventoryStep struct {
	OrderID      string
	Reservations map[string]string // productID -> reservationID
}

func (s ReserveInventoryStep) Name() string { return "ReserveInventory" }
func (s ReserveInventoryStep) Execute(ctx context.Context) error {
	// Reserve inventory for each item
	return nil
}
func (s ReserveInventoryStep) Compensate(ctx context.Context) error {
	// Release all reservations
	return nil
}

// ProcessPaymentStep processes payment
type ProcessPaymentStep struct {
	OrderID   string
	PaymentID string
	Amount    string
}

func (s ProcessPaymentStep) Name() string { return "ProcessPayment" }
func (s ProcessPaymentStep) Execute(ctx context.Context) error {
	// Process payment
	return nil
}
func (s ProcessPaymentStep) Compensate(ctx context.Context) error {
	// Refund payment
	return nil
}

// ConfirmInventoryStep confirms inventory reservation
type ConfirmInventoryStep struct {
	OrderID      string
	Reservations map[string]string
}

func (s ConfirmInventoryStep) Name() string { return "ConfirmInventory" }
func (s ConfirmInventoryStep) Execute(ctx context.Context) error {
	// Confirm reservations (deduct stock)
	return nil
}
func (s ConfirmInventoryStep) Compensate(ctx context.Context) error {
	// This step doesn't need compensation as inventory was already deducted
	// Would need to handle return/restock separately
	return nil
}

// CreateShipmentStep creates shipment
type CreateShipmentStep struct {
	OrderID    string
	ShipmentID string
}

func (s CreateShipmentStep) Name() string { return "CreateShipment" }
func (s CreateShipmentStep) Execute(ctx context.Context) error {
	// Create shipment
	return nil
}
func (s CreateShipmentStep) Compensate(ctx context.Context) error {
	// Cancel shipment
	return nil
}

// SendNotificationStep sends order confirmation notification
type SendNotificationStep struct {
	OrderID string
	UserID  string
}

func (s SendNotificationStep) Name() string { return "SendNotification" }
func (s SendNotificationStep) Execute(ctx context.Context) error {
	// Send email/push notification
	return nil
}
func (s SendNotificationStep) Compensate(ctx context.Context) error {
	// Send cancellation notification
	return nil
}

// SagaOrchestrator manages saga execution
type SagaOrchestrator struct {
	saga *OrderSaga
}

// NewSagaOrchestrator creates a new saga orchestrator
func NewSagaOrchestrator(orderID string, steps []SagaStep) *SagaOrchestrator {
	return &SagaOrchestrator{
		saga: &OrderSaga{
			orderID:       orderID,
			steps:         steps,
			currentStep:   0,
			compensations: make([]CompensationStep, 0),
			status:        SagaStatusPending,
			startedAt:     time.Now(),
		},
	}
}

// Execute executes the saga
func (o *SagaOrchestrator) Execute(ctx context.Context) error {
	o.saga.status = SagaStatusRunning

	for i, step := range o.saga.steps {
		o.saga.currentStep = i

		if err := step.Execute(ctx); err != nil {
			// Step failed, start compensation
			o.saga.status = SagaStatusCompensating
			if compErr := o.compensate(ctx); compErr != nil {
				o.saga.status = SagaStatusFailed
				return compErr
			}
			o.saga.status = SagaStatusCompensated
			return err
		}

		// Record completed step for potential compensation
		o.saga.compensations = append(o.saga.compensations, CompensationStep{
			Step:        step,
			CompletedAt: time.Now(),
		})
	}

	o.saga.status = SagaStatusCompleted
	now := time.Now()
	o.saga.completedAt = &now
	return nil
}

// compensate runs compensation steps in reverse order
func (o *SagaOrchestrator) compensate(ctx context.Context) error {
	// Run compensations in reverse order
	for i := len(o.saga.compensations) - 1; i >= 0; i-- {
		if err := o.saga.compensations[i].Step.Compensate(ctx); err != nil {
			// Log compensation failure but continue
			continue
		}
	}
	return nil
}

// GetStatus returns the saga status
func (o *SagaOrchestrator) GetStatus() SagaStatus {
	return o.saga.status
}


