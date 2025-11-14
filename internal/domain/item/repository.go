package item

import "context"

// Filter represents filtering options for querying items
type Filter struct {
	Category string
	IsActive *bool
	MinPrice *float64
	MaxPrice *float64
	Limit    int
	Offset   int
}

// Repository defines the interface for item persistence operations
// This is a port in hexagonal architecture - implementations are adapters
type Repository interface {
	// Create stores a new item
	Create(ctx context.Context, item *Item) error

	// GetByID retrieves an item by its ID
	GetByID(ctx context.Context, id string) (*Item, error)

	// GetBySKU retrieves an item by its SKU
	GetBySKU(ctx context.Context, sku string) (*Item, error)

	// GetAll retrieves items with optional filtering
	GetAll(ctx context.Context, filter Filter) ([]*Item, error)

	// Update updates an existing item
	Update(ctx context.Context, item *Item) error

	// Delete removes an item by ID
	Delete(ctx context.Context, id string) error

	// Count returns the total number of items matching the filter
	Count(ctx context.Context, filter Filter) (int64, error)
}
