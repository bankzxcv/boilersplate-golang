package article

import "context"

// Filter represents filtering options for querying articles
type Filter struct {
	Status string
	Author string
	Limit  int
	Offset int
}

// Repository defines the interface for article persistence operations
// This is a port in hexagonal architecture - implementations are adapters
type Repository interface {
	// Create stores a new article
	Create(ctx context.Context, article *Article) error

	// GetByID retrieves an article by its ID
	GetByID(ctx context.Context, id string) (*Article, error)

	// GetAll retrieves articles with optional filtering
	GetAll(ctx context.Context, filter Filter) ([]*Article, error)

	// Update updates an existing article
	Update(ctx context.Context, article *Article) error

	// Delete removes an article by ID
	Delete(ctx context.Context, id string) error

	// Count returns the total number of articles matching the filter
	Count(ctx context.Context, filter Filter) (int64, error)
}
