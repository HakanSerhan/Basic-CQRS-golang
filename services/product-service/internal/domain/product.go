package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// Product errors
var (
	ErrInvalidProductName  = errors.New("product name must be at least 3 characters")
	ErrInvalidPrice        = errors.New("price must be greater than 0")
	ErrProductNotFound     = errors.New("product not found")
	ErrCategoryNotFound    = errors.New("category not found")
	ErrInvalidSKU          = errors.New("invalid SKU format")
)

// ProductStatus represents the status of a product
type ProductStatus string

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusActive    ProductStatus = "active"
	ProductStatusInactive  ProductStatus = "inactive"
	ProductStatusArchived  ProductStatus = "archived"
)

// Product is the aggregate root for product domain
type Product struct {
	*cqrs.BaseAggregate
	SKU          string
	Name         string
	Description  string
	Price        decimal.Decimal
	ComparePrice decimal.Decimal
	CategoryID   string
	BrandID      string
	Images       []ProductImage
	Attributes   map[string]string
	Tags         []string
	Status       ProductStatus
	Weight       float64
	Dimensions   Dimensions
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ProductImage represents a product image
type ProductImage struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	AltText   string `json:"alt_text"`
	Position  int    `json:"position"`
	IsPrimary bool   `json:"is_primary"`
}

// Dimensions represents product dimensions
type Dimensions struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Unit   string  `json:"unit"` // cm, in
}

// NewProduct creates a new product
func NewProduct(sku, name, description string, price decimal.Decimal, categoryID string) (*Product, error) {
	if len(name) < 3 {
		return nil, ErrInvalidProductName
	}
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPrice
	}
	if sku == "" {
		sku = generateSKU()
	}

	product := &Product{
		BaseAggregate: cqrs.NewBaseAggregate("Product"),
		SKU:           sku,
		Name:          name,
		Description:   description,
		Price:         price,
		CategoryID:    categoryID,
		Images:        make([]ProductImage, 0),
		Attributes:    make(map[string]string),
		Tags:          make([]string, 0),
		Status:        ProductStatusDraft,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	event := NewProductCreatedEvent(product.GetID(), sku, name, description, price.String(), categoryID)
	product.ApplyChange(event, product.Apply)

	return product, nil
}

// NewProductFromID creates a product with a specific ID
func NewProductFromID(id string) *Product {
	return &Product{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "Product"),
		Images:        make([]ProductImage, 0),
		Attributes:    make(map[string]string),
		Tags:          make([]string, 0),
	}
}

// Apply applies an event to the product aggregate
func (p *Product) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *ProductCreatedEvent:
		p.SKU = e.SKU
		p.Name = e.Name
		p.Description = e.Description
		p.Price, _ = decimal.NewFromString(e.Price)
		p.CategoryID = e.CategoryID
		p.Status = ProductStatusDraft
		p.CreatedAt = e.OccurredAt()
		p.UpdatedAt = e.OccurredAt()

	case *ProductUpdatedEvent:
		if e.Name != "" {
			p.Name = e.Name
		}
		if e.Description != "" {
			p.Description = e.Description
		}
		if e.Price != "" {
			p.Price, _ = decimal.NewFromString(e.Price)
		}
		p.UpdatedAt = e.OccurredAt()

	case *ProductStatusChangedEvent:
		p.Status = ProductStatus(e.NewStatus)
		p.UpdatedAt = e.OccurredAt()

	case *ProductImageAddedEvent:
		p.Images = append(p.Images, ProductImage{
			ID:        e.ImageID,
			URL:       e.URL,
			AltText:   e.AltText,
			Position:  e.Position,
			IsPrimary: e.IsPrimary,
		})
		p.UpdatedAt = e.OccurredAt()

	case *ProductCategoryChangedEvent:
		p.CategoryID = e.NewCategoryID
		p.UpdatedAt = e.OccurredAt()

	case *ProductAttributeSetEvent:
		if p.Attributes == nil {
			p.Attributes = make(map[string]string)
		}
		p.Attributes[e.Key] = e.Value
		p.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// Update updates product details
func (p *Product) Update(name, description string, price decimal.Decimal) error {
	if name != "" && len(name) < 3 {
		return ErrInvalidProductName
	}
	if !price.IsZero() && price.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPrice
	}

	priceStr := ""
	if !price.IsZero() {
		priceStr = price.String()
	}

	event := NewProductUpdatedEvent(p.GetID(), name, description, priceStr)
	return p.ApplyChange(event, p.Apply)
}

// Activate activates the product
func (p *Product) Activate() error {
	if p.Status == ProductStatusActive {
		return nil
	}
	event := NewProductStatusChangedEvent(p.GetID(), string(ProductStatusActive))
	return p.ApplyChange(event, p.Apply)
}

// Deactivate deactivates the product
func (p *Product) Deactivate() error {
	if p.Status == ProductStatusInactive {
		return nil
	}
	event := NewProductStatusChangedEvent(p.GetID(), string(ProductStatusInactive))
	return p.ApplyChange(event, p.Apply)
}

// Archive archives the product
func (p *Product) Archive() error {
	if p.Status == ProductStatusArchived {
		return nil
	}
	event := NewProductStatusChangedEvent(p.GetID(), string(ProductStatusArchived))
	return p.ApplyChange(event, p.Apply)
}

// AddImage adds an image to the product
func (p *Product) AddImage(url, altText string, position int, isPrimary bool) error {
	imageID := uuid.New().String()
	event := NewProductImageAddedEvent(p.GetID(), imageID, url, altText, position, isPrimary)
	return p.ApplyChange(event, p.Apply)
}

// ChangeCategory changes the product category
func (p *Product) ChangeCategory(newCategoryID string) error {
	if p.CategoryID == newCategoryID {
		return nil
	}
	event := NewProductCategoryChangedEvent(p.GetID(), p.CategoryID, newCategoryID)
	return p.ApplyChange(event, p.Apply)
}

// SetAttribute sets a product attribute
func (p *Product) SetAttribute(key, value string) error {
	event := NewProductAttributeSetEvent(p.GetID(), key, value)
	return p.ApplyChange(event, p.Apply)
}

// GetPrimaryImage returns the primary image
func (p *Product) GetPrimaryImage() *ProductImage {
	for i, img := range p.Images {
		if img.IsPrimary {
			return &p.Images[i]
		}
	}
	if len(p.Images) > 0 {
		return &p.Images[0]
	}
	return nil
}

// IsOnSale checks if the product is on sale
func (p *Product) IsOnSale() bool {
	return !p.ComparePrice.IsZero() && p.ComparePrice.GreaterThan(p.Price)
}

// generateSKU generates a unique SKU
func generateSKU() string {
	return "SKU-" + uuid.New().String()[:8]
}

// Category represents a product category
type Category struct {
	*cqrs.BaseAggregate
	Name        string
	Slug        string
	Description string
	ParentID    string
	ImageURL    string
	Position    int
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewCategory creates a new category
func NewCategory(name, slug, description, parentID string) (*Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}
	if slug == "" {
		slug = generateSlug(name)
	}

	category := &Category{
		BaseAggregate: cqrs.NewBaseAggregate("Category"),
		Name:          name,
		Slug:          slug,
		Description:   description,
		ParentID:      parentID,
		IsActive:      true,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	return category, nil
}

// generateSlug generates a URL-friendly slug
func generateSlug(name string) string {
	// Simple slug generation - in production use a proper slugify library
	return name
}


