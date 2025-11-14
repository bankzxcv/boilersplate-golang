package item

import (
	"time"

	"github.com/google/uuid"
)

// Item represents the core item entity in the domain
type Item struct {
	ID          string    `json:"id" bson:"_id" gorm:"primaryKey"`
	Name        string    `json:"name" bson:"name" gorm:"type:varchar(100);not null" validate:"required,min=2,max=100"`
	Description string    `json:"description" bson:"description" gorm:"type:text"`
	Price       float64   `json:"price" bson:"price" gorm:"type:decimal(10,2);not null" validate:"required,gte=0"`
	Quantity    int       `json:"quantity" bson:"quantity" gorm:"type:int;not null;default:0" validate:"gte=0"`
	SKU         string    `json:"sku" bson:"sku" gorm:"type:varchar(50);uniqueIndex"`
	Category    string    `json:"category" bson:"category" gorm:"type:varchar(50)"`
	IsActive    bool      `json:"is_active" bson:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at" gorm:"autoUpdateTime"`
}

// NewItem creates a new item with generated ID and timestamps
func NewItem(name, description string, price float64, quantity int) *Item {
	now := time.Now()
	return &Item{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Price:       price,
		Quantity:    quantity,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// IsInStock checks if the item is in stock
func (i *Item) IsInStock() bool {
	return i.Quantity > 0
}

// Activate sets the item as active
func (i *Item) Activate() {
	i.IsActive = true
	i.UpdatedAt = time.Now()
}

// Deactivate sets the item as inactive
func (i *Item) Deactivate() {
	i.IsActive = false
	i.UpdatedAt = time.Now()
}

// UpdateStock updates the item quantity
func (i *Item) UpdateStock(quantity int) error {
	if quantity < 0 {
		return ErrInvalidQuantity
	}
	i.Quantity = quantity
	i.UpdatedAt = time.Now()
	return nil
}

// UpdatePrice updates the item price
func (i *Item) UpdatePrice(price float64) error {
	if price < 0 {
		return ErrInvalidPrice
	}
	i.Price = price
	i.UpdatedAt = time.Now()
	return nil
}

// Update updates item fields and timestamp
func (i *Item) Update(name, description string, price float64, quantity int) {
	if name != "" {
		i.Name = name
	}
	if description != "" {
		i.Description = description
	}
	if price >= 0 {
		i.Price = price
	}
	if quantity >= 0 {
		i.Quantity = quantity
	}
	i.UpdatedAt = time.Now()
}

// TableName returns the table name for GORM
func (Item) TableName() string {
	return "items"
}
