package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/ecommerce-cqrs/pkg/cqrs"
)

const (
	EventCartCreated             = "CartCreated"
	EventItemAddedToCart         = "ItemAddedToCart"
	EventItemRemovedFromCart     = "ItemRemovedFromCart"
	EventCartItemQuantityUpdated = "CartItemQuantityUpdated"
	EventCartCleared             = "CartCleared"
	EventCouponApplied           = "CouponApplied"
	EventCouponRemoved           = "CouponRemoved"
)

type CartCreatedEvent struct {
	cqrs.BaseEvent
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

func NewCartCreatedEvent(cartID, userID, sessionID string) *CartCreatedEvent {
	return &CartCreatedEvent{
		BaseEvent: cqrs.NewBaseEvent(cartID, "Cart", EventCartCreated, 0),
		UserID:    userID,
		SessionID: sessionID,
	}
}

type ItemAddedToCartEvent struct {
	cqrs.BaseEvent
	ItemID     string            `json:"item_id"`
	ProductID  string            `json:"product_id"`
	SKU        string            `json:"sku"`
	Name       string            `json:"name"`
	Price      decimal.Decimal   `json:"price"`
	Quantity   int               `json:"quantity"`
	ImageURL   string            `json:"image_url"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

func NewItemAddedToCartEvent(cartID, itemID, productID, sku, name string, price decimal.Decimal, qty int, imageURL string, attrs map[string]string) *ItemAddedToCartEvent {
	return &ItemAddedToCartEvent{
		BaseEvent:  cqrs.NewBaseEvent(cartID, "Cart", EventItemAddedToCart, 0),
		ItemID:     itemID,
		ProductID:  productID,
		SKU:        sku,
		Name:       name,
		Price:      price,
		Quantity:   qty,
		ImageURL:   imageURL,
		Attributes: attrs,
	}
}

type ItemRemovedFromCartEvent struct {
	cqrs.BaseEvent
	ItemID    string `json:"item_id"`
	ProductID string `json:"product_id"`
}

func NewItemRemovedFromCartEvent(cartID, itemID, productID string) *ItemRemovedFromCartEvent {
	return &ItemRemovedFromCartEvent{
		BaseEvent: cqrs.NewBaseEvent(cartID, "Cart", EventItemRemovedFromCart, 0),
		ItemID:    itemID,
		ProductID: productID,
	}
}

type CartItemQuantityUpdatedEvent struct {
	cqrs.BaseEvent
	ItemID      string `json:"item_id"`
	OldQuantity int    `json:"old_quantity"`
	NewQuantity int    `json:"new_quantity"`
}

func NewCartItemQuantityUpdatedEvent(cartID, itemID string, oldQty, newQty int) *CartItemQuantityUpdatedEvent {
	return &CartItemQuantityUpdatedEvent{
		BaseEvent:   cqrs.NewBaseEvent(cartID, "Cart", EventCartItemQuantityUpdated, 0),
		ItemID:      itemID,
		OldQuantity: oldQty,
		NewQuantity: newQty,
	}
}

type CartClearedEvent struct {
	cqrs.BaseEvent
}

func NewCartClearedEvent(cartID string) *CartClearedEvent {
	return &CartClearedEvent{
		BaseEvent: cqrs.NewBaseEvent(cartID, "Cart", EventCartCleared, 0),
	}
}

type CouponAppliedEvent struct {
	cqrs.BaseEvent
	CouponCode    string          `json:"coupon_code"`
	DiscountType  string          `json:"discount_type"`
	DiscountValue decimal.Decimal `json:"discount_value"`
}

func NewCouponAppliedEvent(cartID, code, discountType string, value decimal.Decimal) *CouponAppliedEvent {
	return &CouponAppliedEvent{
		BaseEvent:     cqrs.NewBaseEvent(cartID, "Cart", EventCouponApplied, 0),
		CouponCode:    code,
		DiscountType:  discountType,
		DiscountValue: value,
	}
}

type CouponRemovedEvent struct {
	cqrs.BaseEvent
	CouponCode string `json:"coupon_code"`
}

func NewCouponRemovedEvent(cartID, code string) *CouponRemovedEvent {
	return &CouponRemovedEvent{
		BaseEvent:  cqrs.NewBaseEvent(cartID, "Cart", EventCouponRemoved, 0),
		CouponCode: code,
	}
}

func RegisterCartEvents(registry *cqrs.EventRegistry) {
	registry.Register(EventCartCreated, func() cqrs.Event { return &CartCreatedEvent{} })
	registry.Register(EventItemAddedToCart, func() cqrs.Event { return &ItemAddedToCartEvent{} })
	registry.Register(EventItemRemovedFromCart, func() cqrs.Event { return &ItemRemovedFromCartEvent{} })
	registry.Register(EventCartItemQuantityUpdated, func() cqrs.Event { return &CartItemQuantityUpdatedEvent{} })
	registry.Register(EventCartCleared, func() cqrs.Event { return &CartClearedEvent{} })
	registry.Register(EventCouponApplied, func() cqrs.Event { return &CouponAppliedEvent{} })
	registry.Register(EventCouponRemoved, func() cqrs.Event { return &CouponRemovedEvent{} })
}

// CartReadModel represents the read model for cart
type CartReadModel struct {
	ID        string            `json:"id" bson:"_id"`
	CartID    string            `json:"cart_id" bson:"cart_id"`
	UserID    string            `json:"user_id" bson:"user_id"`
	SessionID string            `json:"session_id" bson:"session_id"`
	Items     []CartItemRead    `json:"items" bson:"items"`
	Coupon    *AppliedCoupon    `json:"coupon,omitempty" bson:"coupon,omitempty"`
	SubTotal  string            `json:"subtotal" bson:"subtotal"`
	Discount  string            `json:"discount" bson:"discount"`
	Total     string            `json:"total" bson:"total"`
	ItemCount int               `json:"item_count" bson:"item_count"`
	CreatedAt time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time         `json:"updated_at" bson:"updated_at"`
	ExpiresAt time.Time         `json:"expires_at" bson:"expires_at"`
}

type CartItemRead struct {
	ID         string            `json:"id" bson:"id"`
	ProductID  string            `json:"product_id" bson:"product_id"`
	SKU        string            `json:"sku" bson:"sku"`
	Name       string            `json:"name" bson:"name"`
	Price      string            `json:"price" bson:"price"`
	Quantity   int               `json:"quantity" bson:"quantity"`
	Subtotal   string            `json:"subtotal" bson:"subtotal"`
	ImageURL   string            `json:"image_url" bson:"image_url"`
	Attributes map[string]string `json:"attributes,omitempty" bson:"attributes,omitempty"`
}


