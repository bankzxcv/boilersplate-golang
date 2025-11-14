package postgres

import (
	"context"
	"errors"

	"github.com/bankzxcv/streamproject/internal/domain/item"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ItemRepository implements item.Repository for PostgreSQL
type ItemRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewItemRepository creates a new PostgreSQL item repository
func NewItemRepository(client *Client, logger *zap.Logger) *ItemRepository {
	return &ItemRepository{
		db:     client.GetDB(),
		logger: logger,
	}
}

// Create stores a new item
func (r *ItemRepository) Create(ctx context.Context, itm *item.Item) error {
	if err := r.db.WithContext(ctx).Create(itm).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return item.ErrAlreadyExists
		}
		return err
	}
	return nil
}

// GetByID retrieves an item by ID
func (r *ItemRepository) GetByID(ctx context.Context, id string) (*item.Item, error) {
	var itm item.Item
	if err := r.db.WithContext(ctx).First(&itm, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, item.ErrNotFound
		}
		return nil, err
	}
	return &itm, nil
}

// GetBySKU retrieves an item by SKU
func (r *ItemRepository) GetBySKU(ctx context.Context, sku string) (*item.Item, error) {
	var itm item.Item
	if err := r.db.WithContext(ctx).First(&itm, "sku = ?", sku).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, item.ErrNotFound
		}
		return nil, err
	}
	return &itm, nil
}

// GetAll retrieves items with filtering
func (r *ItemRepository) GetAll(ctx context.Context, filter item.Filter) ([]*item.Item, error) {
	var items []*item.Item

	query := r.db.WithContext(ctx)

	// Apply filters
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.MinPrice != nil {
		query = query.Where("price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("price <= ?", *filter.MaxPrice)
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	// Order by created_at descending
	query = query.Order("created_at DESC")

	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

// Update updates an existing item
func (r *ItemRepository) Update(ctx context.Context, itm *item.Item) error {
	result := r.db.WithContext(ctx).Save(itm)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return item.ErrNotFound
	}
	return nil
}

// Delete removes an item by ID
func (r *ItemRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&item.Item{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return item.ErrNotFound
	}
	return nil
}

// Count returns the total number of items matching the filter
func (r *ItemRepository) Count(ctx context.Context, filter item.Filter) (int64, error) {
	var count int64

	query := r.db.WithContext(ctx).Model(&item.Item{})

	// Apply filters
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.MinPrice != nil {
		query = query.Where("price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("price <= ?", *filter.MaxPrice)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}
