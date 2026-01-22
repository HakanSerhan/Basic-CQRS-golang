package domain

import (
	"context"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

// ProductRepository is the write-side repository for products
type ProductRepository interface {
	Save(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	Exists(ctx context.Context, sku string) (bool, error)
}

// ProductReadRepository is the read-side repository for products
type ProductReadRepository interface {
	GetByID(ctx context.Context, id string) (*ProductReadModel, error)
	GetBySKU(ctx context.Context, sku string) (*ProductReadModel, error)
	List(ctx context.Context, pagination cqrs.Pagination, filters ProductFilters) (*cqrs.PaginatedResult[ProductReadModel], error)
	Search(ctx context.Context, query string, pagination cqrs.Pagination) (*cqrs.PaginatedResult[ProductReadModel], error)
	GetByCategory(ctx context.Context, categoryID string, pagination cqrs.Pagination) (*cqrs.PaginatedResult[ProductReadModel], error)
	Save(ctx context.Context, product *ProductReadModel) error
	Update(ctx context.Context, productID string, updates map[string]interface{}) error
	Delete(ctx context.Context, productID string) error
	UpdateStockLevel(ctx context.Context, productID string, stockLevel int) error
}

// ProductFilters represents filters for listing products
type ProductFilters struct {
	CategoryID  string   `json:"category_id,omitempty"`
	BrandID     string   `json:"brand_id,omitempty"`
	Status      string   `json:"status,omitempty"`
	MinPrice    string   `json:"min_price,omitempty"`
	MaxPrice    string   `json:"max_price,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	InStock     *bool    `json:"in_stock,omitempty"`
}

// CategoryRepository is the write-side repository for categories
type CategoryRepository interface {
	Save(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id string) (*Category, error)
	GetBySlug(ctx context.Context, slug string) (*Category, error)
}

// CategoryReadRepository is the read-side repository for categories
type CategoryReadRepository interface {
	GetByID(ctx context.Context, id string) (*CategoryReadModel, error)
	GetBySlug(ctx context.Context, slug string) (*CategoryReadModel, error)
	List(ctx context.Context) ([]CategoryReadModel, error)
	GetChildren(ctx context.Context, parentID string) ([]CategoryReadModel, error)
	GetTree(ctx context.Context) ([]CategoryTreeNode, error)
	Save(ctx context.Context, category *CategoryReadModel) error
	Update(ctx context.Context, categoryID string, updates map[string]interface{}) error
	Delete(ctx context.Context, categoryID string) error
	IncrementProductCount(ctx context.Context, categoryID string, delta int) error
}

// CategoryTreeNode represents a category in the tree
type CategoryTreeNode struct {
	CategoryReadModel
	Children []CategoryTreeNode `json:"children,omitempty"`
}

// ProductProjection projects product events to the read model
type ProductProjection struct {
	productReadRepo  ProductReadRepository
	categoryReadRepo CategoryReadRepository
}

// NewProductProjection creates a new product projection
func NewProductProjection(productReadRepo ProductReadRepository, categoryReadRepo CategoryReadRepository) *ProductProjection {
	return &ProductProjection{
		productReadRepo:  productReadRepo,
		categoryReadRepo: categoryReadRepo,
	}
}

// ProjectionName returns the projection name
func (p *ProductProjection) ProjectionName() string {
	return "product-projection"
}

// SupportedEvents returns the event types this projection handles
func (p *ProductProjection) SupportedEvents() []string {
	return []string{
		EventProductCreated,
		EventProductUpdated,
		EventProductDeleted,
		EventProductStatusChanged,
		EventProductImageAdded,
		EventProductCategoryChanged,
		EventProductAttributeSet,
	}
}

// Handle handles an event
func (p *ProductProjection) Handle(ctx context.Context, event cqrs.Event) error {
	switch e := event.(type) {
	case *ProductCreatedEvent:
		return p.handleProductCreated(ctx, e)
	case *ProductUpdatedEvent:
		return p.handleProductUpdated(ctx, e)
	case *ProductDeletedEvent:
		return p.handleProductDeleted(ctx, e)
	case *ProductStatusChangedEvent:
		return p.handleProductStatusChanged(ctx, e)
	case *ProductImageAddedEvent:
		return p.handleProductImageAdded(ctx, e)
	case *ProductCategoryChangedEvent:
		return p.handleProductCategoryChanged(ctx, e)
	case *ProductAttributeSetEvent:
		return p.handleProductAttributeSet(ctx, e)
	}
	return nil
}

func (p *ProductProjection) handleProductCreated(ctx context.Context, e *ProductCreatedEvent) error {
	// Get category info
	var categoryInfo CategoryInfo
	if e.CategoryID != "" {
		if cat, err := p.categoryReadRepo.GetByID(ctx, e.CategoryID); err == nil {
			categoryInfo = CategoryInfo{
				ID:   cat.CategoryID,
				Name: cat.Name,
				Slug: cat.Slug,
			}
		}
	}

	product := &ProductReadModel{
		ProductID:   e.AggregateID(),
		SKU:         e.SKU,
		Name:        e.Name,
		Description: e.Description,
		Price:       e.Price,
		Category:    categoryInfo,
		Images:      make([]ProductImage, 0),
		Attributes:  make(map[string]string),
		Tags:        make([]string, 0),
		Status:      string(ProductStatusDraft),
		StockLevel:  0,
		Rating:      RatingInfo{Average: 0, Count: 0},
		CreatedAt:   e.OccurredAt(),
		UpdatedAt:   e.OccurredAt(),
	}

	if err := p.productReadRepo.Save(ctx, product); err != nil {
		return err
	}

	// Increment category product count
	if e.CategoryID != "" {
		_ = p.categoryReadRepo.IncrementProductCount(ctx, e.CategoryID, 1)
	}

	return nil
}

func (p *ProductProjection) handleProductUpdated(ctx context.Context, e *ProductUpdatedEvent) error {
	updates := make(map[string]interface{})
	if e.Name != "" {
		updates["name"] = e.Name
	}
	if e.Description != "" {
		updates["description"] = e.Description
	}
	if e.Price != "" {
		updates["price"] = e.Price
	}
	updates["updated_at"] = e.OccurredAt()
	return p.productReadRepo.Update(ctx, e.AggregateID(), updates)
}

func (p *ProductProjection) handleProductDeleted(ctx context.Context, e *ProductDeletedEvent) error {
	return p.productReadRepo.Delete(ctx, e.AggregateID())
}

func (p *ProductProjection) handleProductStatusChanged(ctx context.Context, e *ProductStatusChangedEvent) error {
	updates := map[string]interface{}{
		"status":     e.NewStatus,
		"updated_at": e.OccurredAt(),
	}
	return p.productReadRepo.Update(ctx, e.AggregateID(), updates)
}

func (p *ProductProjection) handleProductImageAdded(ctx context.Context, e *ProductImageAddedEvent) error {
	product, err := p.productReadRepo.GetByID(ctx, e.AggregateID())
	if err != nil {
		return err
	}

	product.Images = append(product.Images, ProductImage{
		ID:        e.ImageID,
		URL:       e.URL,
		AltText:   e.AltText,
		Position:  e.Position,
		IsPrimary: e.IsPrimary,
	})
	product.UpdatedAt = e.OccurredAt()

	return p.productReadRepo.Save(ctx, product)
}

func (p *ProductProjection) handleProductCategoryChanged(ctx context.Context, e *ProductCategoryChangedEvent) error {
	// Get new category info
	var categoryInfo CategoryInfo
	if e.NewCategoryID != "" {
		if cat, err := p.categoryReadRepo.GetByID(ctx, e.NewCategoryID); err == nil {
			categoryInfo = CategoryInfo{
				ID:   cat.CategoryID,
				Name: cat.Name,
				Slug: cat.Slug,
			}
		}
	}

	updates := map[string]interface{}{
		"category":   categoryInfo,
		"updated_at": e.OccurredAt(),
	}

	// Update category product counts
	if e.OldCategoryID != "" {
		_ = p.categoryReadRepo.IncrementProductCount(ctx, e.OldCategoryID, -1)
	}
	if e.NewCategoryID != "" {
		_ = p.categoryReadRepo.IncrementProductCount(ctx, e.NewCategoryID, 1)
	}

	return p.productReadRepo.Update(ctx, e.AggregateID(), updates)
}

func (p *ProductProjection) handleProductAttributeSet(ctx context.Context, e *ProductAttributeSetEvent) error {
	product, err := p.productReadRepo.GetByID(ctx, e.AggregateID())
	if err != nil {
		return err
	}

	if product.Attributes == nil {
		product.Attributes = make(map[string]string)
	}
	product.Attributes[e.Key] = e.Value
	product.UpdatedAt = e.OccurredAt()

	return p.productReadRepo.Save(ctx, product)
}


