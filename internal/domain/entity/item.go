package entity

import "time"

// Item represents an item entity with validation rules
type Item struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Name        string    `json:"name" bson:"name" validate:"required,min=2,max=100"`
	Description string    `json:"description" bson:"description" validate:"max=500"`
	Price       float64   `json:"price" bson:"price" validate:"required,gte=0,lte=1000000"`
	Quantity    int       `json:"quantity" bson:"quantity" validate:"gte=0,lte=100000"`
	SKU         string    `json:"sku" bson:"sku" validate:"omitempty,min=3,max=50"`
	Category    string    `json:"category" bson:"category" validate:"omitempty,min=2,max=50"`
	Status      string    `json:"status" bson:"status" validate:"required,item_status"`
	ImageURL    string    `json:"image_url" bson:"image_url" validate:"omitempty,url"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

// NewItem creates a new Item instance
func NewItem(name, description string, price float64, quantity int, status string) *Item {
	now := time.Now()
	return &Item{
		Name:        name,
		Description: description,
		Price:       price,
		Quantity:    quantity,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Update updates item fields
func (i *Item) Update(name, description string, price float64, quantity int, status string) {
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
	if status != "" {
		i.Status = status
	}
	i.UpdatedAt = time.Now()
}

// UpdateQuantity updates the item quantity
func (i *Item) UpdateQuantity(quantity int) {
	i.Quantity = quantity
	i.UpdatedAt = time.Now()
}

// UpdatePrice updates the item price
func (i *Item) UpdatePrice(price float64) {
	i.Price = price
	i.UpdatedAt = time.Now()
}

// IsActive checks if the item is active
func (i *Item) IsActive() bool {
	return i.Status == "active"
}

// IsInactive checks if the item is inactive
func (i *Item) IsInactive() bool {
	return i.Status == "inactive"
}

// IsDiscontinued checks if the item is discontinued
func (i *Item) IsDiscontinued() bool {
	return i.Status == "discontinued"
}

// IsInStock checks if the item is in stock
func (i *Item) IsInStock() bool {
	return i.Quantity > 0
}

// IsOutOfStock checks if the item is out of stock
func (i *Item) IsOutOfStock() bool {
	return i.Quantity == 0
}
