package domain

import (
	"time"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// Event types
const (
	EventProductCreated         = "ProductCreated"
	EventProductUpdated         = "ProductUpdated"
	EventProductDeleted         = "ProductDeleted"
	EventProductStatusChanged   = "ProductStatusChanged"
	EventProductImageAdded      = "ProductImageAdded"
	EventProductCategoryChanged = "ProductCategoryChanged"
	EventProductAttributeSet    = "ProductAttributeSet"
	EventCategoryCreated        = "CategoryCreated"
	EventCategoryUpdated        = "CategoryUpdated"
)

// ProductCreatedEvent is published when a new product is created
type ProductCreatedEvent struct {
	cqrs.BaseEvent
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       string `json:"price"`
	CategoryID  string `json:"category_id"`
}

// NewProductCreatedEvent creates a new ProductCreatedEvent
func NewProductCreatedEvent(productID, sku, name, description, price, categoryID string) *ProductCreatedEvent {
	return &ProductCreatedEvent{
		BaseEvent:   cqrs.NewBaseEvent(productID, "Product", EventProductCreated, 0),
		SKU:         sku,
		Name:        name,
		Description: description,
		Price:       price,
		CategoryID:  categoryID,
	}
}

// ProductUpdatedEvent is published when a product is updated
type ProductUpdatedEvent struct {
	cqrs.BaseEvent
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Price       string `json:"price,omitempty"`
}

// NewProductUpdatedEvent creates a new ProductUpdatedEvent
func NewProductUpdatedEvent(productID, name, description, price string) *ProductUpdatedEvent {
	return &ProductUpdatedEvent{
		BaseEvent:   cqrs.NewBaseEvent(productID, "Product", EventProductUpdated, 0),
		Name:        name,
		Description: description,
		Price:       price,
	}
}

// ProductDeletedEvent is published when a product is deleted
type ProductDeletedEvent struct {
	cqrs.BaseEvent
}

// NewProductDeletedEvent creates a new ProductDeletedEvent
func NewProductDeletedEvent(productID string) *ProductDeletedEvent {
	return &ProductDeletedEvent{
		BaseEvent: cqrs.NewBaseEvent(productID, "Product", EventProductDeleted, 0),
	}
}

// ProductStatusChangedEvent is published when a product's status changes
type ProductStatusChangedEvent struct {
	cqrs.BaseEvent
	NewStatus string `json:"new_status"`
}

// NewProductStatusChangedEvent creates a new ProductStatusChangedEvent
func NewProductStatusChangedEvent(productID, newStatus string) *ProductStatusChangedEvent {
	return &ProductStatusChangedEvent{
		BaseEvent: cqrs.NewBaseEvent(productID, "Product", EventProductStatusChanged, 0),
		NewStatus: newStatus,
	}
}

// ProductImageAddedEvent is published when an image is added to a product
type ProductImageAddedEvent struct {
	cqrs.BaseEvent
	ImageID   string `json:"image_id"`
	URL       string `json:"url"`
	AltText   string `json:"alt_text"`
	Position  int    `json:"position"`
	IsPrimary bool   `json:"is_primary"`
}

// NewProductImageAddedEvent creates a new ProductImageAddedEvent
func NewProductImageAddedEvent(productID, imageID, url, altText string, position int, isPrimary bool) *ProductImageAddedEvent {
	return &ProductImageAddedEvent{
		BaseEvent: cqrs.NewBaseEvent(productID, "Product", EventProductImageAdded, 0),
		ImageID:   imageID,
		URL:       url,
		AltText:   altText,
		Position:  position,
		IsPrimary: isPrimary,
	}
}

// ProductCategoryChangedEvent is published when a product's category changes
type ProductCategoryChangedEvent struct {
	cqrs.BaseEvent
	OldCategoryID string `json:"old_category_id"`
	NewCategoryID string `json:"new_category_id"`
}

// NewProductCategoryChangedEvent creates a new ProductCategoryChangedEvent
func NewProductCategoryChangedEvent(productID, oldCategoryID, newCategoryID string) *ProductCategoryChangedEvent {
	return &ProductCategoryChangedEvent{
		BaseEvent:     cqrs.NewBaseEvent(productID, "Product", EventProductCategoryChanged, 0),
		OldCategoryID: oldCategoryID,
		NewCategoryID: newCategoryID,
	}
}

// ProductAttributeSetEvent is published when a product attribute is set
type ProductAttributeSetEvent struct {
	cqrs.BaseEvent
	Key   string `json:"key"`
	Value string `json:"value"`
}

// NewProductAttributeSetEvent creates a new ProductAttributeSetEvent
func NewProductAttributeSetEvent(productID, key, value string) *ProductAttributeSetEvent {
	return &ProductAttributeSetEvent{
		BaseEvent: cqrs.NewBaseEvent(productID, "Product", EventProductAttributeSet, 0),
		Key:       key,
		Value:     value,
	}
}

// RegisterProductEvents registers all product events with the registry
func RegisterProductEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventProductCreated, func() cqrs.Event { return &ProductCreatedEvent{} })
	registry.Register(EventProductUpdated, func() cqrs.Event { return &ProductUpdatedEvent{} })
	registry.Register(EventProductDeleted, func() cqrs.Event { return &ProductDeletedEvent{} })
	registry.Register(EventProductStatusChanged, func() cqrs.Event { return &ProductStatusChangedEvent{} })
	registry.Register(EventProductImageAdded, func() cqrs.Event { return &ProductImageAddedEvent{} })
	registry.Register(EventProductCategoryChanged, func() cqrs.Event { return &ProductCategoryChangedEvent{} })
	registry.Register(EventProductAttributeSet, func() cqrs.Event { return &ProductAttributeSetEvent{} })
}

// ProductReadModel represents the read model for a product
type ProductReadModel struct {
	ID           string            `json:"id" bson:"_id"`
	ProductID    string            `json:"product_id" bson:"product_id"`
	SKU          string            `json:"sku" bson:"sku"`
	Name         string            `json:"name" bson:"name"`
	Description  string            `json:"description" bson:"description"`
	Price        string            `json:"price" bson:"price"`
	ComparePrice string            `json:"compare_price,omitempty" bson:"compare_price,omitempty"`
	Category     CategoryInfo      `json:"category" bson:"category"`
	Brand        BrandInfo         `json:"brand,omitempty" bson:"brand,omitempty"`
	Images       []ProductImage    `json:"images" bson:"images"`
	Attributes   map[string]string `json:"attributes" bson:"attributes"`
	Tags         []string          `json:"tags" bson:"tags"`
	Status       string            `json:"status" bson:"status"`
	StockLevel   int               `json:"stock_level" bson:"stock_level"`
	Rating       RatingInfo        `json:"rating" bson:"rating"`
	CreatedAt    time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at" bson:"updated_at"`
}

// CategoryInfo represents embedded category info
type CategoryInfo struct {
	ID   string `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
	Slug string `json:"slug" bson:"slug"`
}

// BrandInfo represents embedded brand info
type BrandInfo struct {
	ID   string `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
}

// RatingInfo represents product rating info
type RatingInfo struct {
	Average float64 `json:"average" bson:"average"`
	Count   int     `json:"count" bson:"count"`
}

// CategoryReadModel represents the read model for a category
type CategoryReadModel struct {
	ID          string    `json:"id" bson:"_id"`
	CategoryID  string    `json:"category_id" bson:"category_id"`
	Name        string    `json:"name" bson:"name"`
	Slug        string    `json:"slug" bson:"slug"`
	Description string    `json:"description" bson:"description"`
	ParentID    string    `json:"parent_id,omitempty" bson:"parent_id,omitempty"`
	ImageURL    string    `json:"image_url,omitempty" bson:"image_url,omitempty"`
	Position    int       `json:"position" bson:"position"`
	IsActive    bool      `json:"is_active" bson:"is_active"`
	ProductCount int      `json:"product_count" bson:"product_count"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}


