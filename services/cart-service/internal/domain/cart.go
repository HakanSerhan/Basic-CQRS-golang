package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

var (
	ErrCartNotFound     = errors.New("cart not found")
	ErrItemNotInCart    = errors.New("item not in cart")
	ErrInvalidQuantity  = errors.New("quantity must be greater than 0")
	ErrCartEmpty        = errors.New("cart is empty")
)

// Cart is the aggregate root for shopping cart domain
type Cart struct {
	*cqrs.BaseAggregate
	UserID     string
	SessionID  string
	Items      []CartItem
	Coupon     *AppliedCoupon
	Notes      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ExpiresAt  time.Time
}

// CartItem represents an item in the cart
type CartItem struct {
	ID          string          `json:"id"`
	ProductID   string          `json:"product_id"`
	SKU         string          `json:"sku"`
	Name        string          `json:"name"`
	Price       decimal.Decimal `json:"price"`
	Quantity    int             `json:"quantity"`
	ImageURL    string          `json:"image_url"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	AddedAt     time.Time       `json:"added_at"`
}

// AppliedCoupon represents an applied coupon
type AppliedCoupon struct {
	Code       string          `json:"code"`
	Type       string          `json:"type"` // percentage, fixed
	Value      decimal.Decimal `json:"value"`
	AppliedAt  time.Time       `json:"applied_at"`
}

// NewCart creates a new cart
func NewCart(userID, sessionID string) *Cart {
	cart := &Cart{
		BaseAggregate: cqrs.NewBaseAggregate("Cart"),
		UserID:        userID,
		SessionID:     sessionID,
		Items:         make([]CartItem, 0),
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}

	event := NewCartCreatedEvent(cart.GetID(), userID, sessionID)
	cart.ApplyChange(event, cart.Apply)

	return cart
}

// NewCartFromID creates a cart with a specific ID
func NewCartFromID(id string) *Cart {
	return &Cart{
		BaseAggregate: cqrs.NewBaseAggregateWithID(id, "Cart"),
		Items:         make([]CartItem, 0),
	}
}

// Apply applies an event to the cart aggregate
func (c *Cart) Apply(event cqrs.Event) error {
	switch e := event.(type) {
	case *CartCreatedEvent:
		c.UserID = e.UserID
		c.SessionID = e.SessionID
		c.CreatedAt = e.OccurredAt()
		c.UpdatedAt = e.OccurredAt()

	case *ItemAddedToCartEvent:
		c.Items = append(c.Items, CartItem{
			ID:         e.ItemID,
			ProductID:  e.ProductID,
			SKU:        e.SKU,
			Name:       e.Name,
			Price:      e.Price,
			Quantity:   e.Quantity,
			ImageURL:   e.ImageURL,
			Attributes: e.Attributes,
			AddedAt:    e.OccurredAt(),
		})
		c.UpdatedAt = e.OccurredAt()

	case *ItemRemovedFromCartEvent:
		for i, item := range c.Items {
			if item.ID == e.ItemID {
				c.Items = append(c.Items[:i], c.Items[i+1:]...)
				break
			}
		}
		c.UpdatedAt = e.OccurredAt()

	case *CartItemQuantityUpdatedEvent:
		for i := range c.Items {
			if c.Items[i].ID == e.ItemID {
				c.Items[i].Quantity = e.NewQuantity
				break
			}
		}
		c.UpdatedAt = e.OccurredAt()

	case *CartClearedEvent:
		c.Items = make([]CartItem, 0)
		c.Coupon = nil
		c.UpdatedAt = e.OccurredAt()

	case *CouponAppliedEvent:
		c.Coupon = &AppliedCoupon{
			Code:      e.CouponCode,
			Type:      e.DiscountType,
			Value:     e.DiscountValue,
			AppliedAt: e.OccurredAt(),
		}
		c.UpdatedAt = e.OccurredAt()

	case *CouponRemovedEvent:
		c.Coupon = nil
		c.UpdatedAt = e.OccurredAt()
	}

	return nil
}

// AddItem adds an item to the cart
func (c *Cart) AddItem(productID, sku, name string, price decimal.Decimal, quantity int, imageURL string, attrs map[string]string) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	// Check if product already in cart
	for i := range c.Items {
		if c.Items[i].ProductID == productID {
			newQty := c.Items[i].Quantity + quantity
			event := NewCartItemQuantityUpdatedEvent(c.GetID(), c.Items[i].ID, c.Items[i].Quantity, newQty)
			return c.ApplyChange(event, c.Apply)
		}
	}

	itemID := uuid.New().String()
	event := NewItemAddedToCartEvent(c.GetID(), itemID, productID, sku, name, price, quantity, imageURL, attrs)
	return c.ApplyChange(event, c.Apply)
}

// RemoveItem removes an item from the cart
func (c *Cart) RemoveItem(itemID string) error {
	for _, item := range c.Items {
		if item.ID == itemID {
			event := NewItemRemovedFromCartEvent(c.GetID(), itemID, item.ProductID)
			return c.ApplyChange(event, c.Apply)
		}
	}
	return ErrItemNotInCart
}

// UpdateQuantity updates the quantity of an item
func (c *Cart) UpdateQuantity(itemID string, quantity int) error {
	if quantity <= 0 {
		return c.RemoveItem(itemID)
	}

	for _, item := range c.Items {
		if item.ID == itemID {
			event := NewCartItemQuantityUpdatedEvent(c.GetID(), itemID, item.Quantity, quantity)
			return c.ApplyChange(event, c.Apply)
		}
	}
	return ErrItemNotInCart
}

// Clear clears the cart
func (c *Cart) Clear() error {
	if len(c.Items) == 0 {
		return nil
	}

	event := NewCartClearedEvent(c.GetID())
	return c.ApplyChange(event, c.Apply)
}

// ApplyCoupon applies a coupon to the cart
func (c *Cart) ApplyCoupon(code, discountType string, value decimal.Decimal) error {
	event := NewCouponAppliedEvent(c.GetID(), code, discountType, value)
	return c.ApplyChange(event, c.Apply)
}

// RemoveCoupon removes the coupon from the cart
func (c *Cart) RemoveCoupon() error {
	if c.Coupon == nil {
		return nil
	}

	event := NewCouponRemovedEvent(c.GetID(), c.Coupon.Code)
	return c.ApplyChange(event, c.Apply)
}

// SubTotal calculates the subtotal
func (c *Cart) SubTotal() decimal.Decimal {
	total := decimal.Zero
	for _, item := range c.Items {
		total = total.Add(item.Price.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}
	return total
}

// Discount calculates the discount
func (c *Cart) Discount() decimal.Decimal {
	if c.Coupon == nil {
		return decimal.Zero
	}

	subtotal := c.SubTotal()
	if c.Coupon.Type == "percentage" {
		return subtotal.Mul(c.Coupon.Value).Div(decimal.NewFromInt(100))
	}
	return c.Coupon.Value
}

// Total calculates the total
func (c *Cart) Total() decimal.Decimal {
	return c.SubTotal().Sub(c.Discount())
}

// ItemCount returns the total number of items
func (c *Cart) ItemCount() int {
	count := 0
	for _, item := range c.Items {
		count += item.Quantity
	}
	return count
}

// IsEmpty checks if the cart is empty
func (c *Cart) IsEmpty() bool {
	return len(c.Items) == 0
}


