package mongodb

import (
	"context"
	"fmt"

	"github.com/bankzxcv/streamproject/internal/domain/item"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

// ItemRepository implements item.Repository for MongoDB
type ItemRepository struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

// NewItemRepository creates a new MongoDB item repository
func NewItemRepository(client *Client, logger *zap.Logger) *ItemRepository {
	return &ItemRepository{
		collection: client.GetCollection("items"),
		logger:     logger,
	}
}

// Create stores a new item
func (r *ItemRepository) Create(ctx context.Context, itm *item.Item) error {
	_, err := r.collection.InsertOne(ctx, itm)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return item.ErrAlreadyExists
		}
		return fmt.Errorf("failed to insert item: %w", err)
	}
	return nil
}

// GetByID retrieves an item by ID
func (r *ItemRepository) GetByID(ctx context.Context, id string) (*item.Item, error) {
	var itm item.Item
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&itm)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, item.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find item: %w", err)
	}
	return &itm, nil
}

// GetBySKU retrieves an item by SKU
func (r *ItemRepository) GetBySKU(ctx context.Context, sku string) (*item.Item, error) {
	var itm item.Item
	err := r.collection.FindOne(ctx, bson.M{"sku": sku}).Decode(&itm)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, item.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find item by SKU: %w", err)
	}
	return &itm, nil
}

// GetAll retrieves items with filtering
func (r *ItemRepository) GetAll(ctx context.Context, filter item.Filter) ([]*item.Item, error) {
	// Build filter
	bsonFilter := bson.M{}
	if filter.Category != "" {
		bsonFilter["category"] = filter.Category
	}
	if filter.IsActive != nil {
		bsonFilter["is_active"] = *filter.IsActive
	}
	if filter.MinPrice != nil || filter.MaxPrice != nil {
		priceFilter := bson.M{}
		if filter.MinPrice != nil {
			priceFilter["$gte"] = *filter.MinPrice
		}
		if filter.MaxPrice != nil {
			priceFilter["$lte"] = *filter.MaxPrice
		}
		bsonFilter["price"] = priceFilter
	}

	// Build options
	opts := options.Find()
	if filter.Limit > 0 {
		opts.SetLimit(int64(filter.Limit))
	}
	if filter.Offset > 0 {
		opts.SetSkip(int64(filter.Offset))
	}
	opts.SetSort(bson.D{{Key: "created_at", Value: -1}})

	// Execute query
	cursor, err := r.collection.Find(ctx, bsonFilter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find items: %w", err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var items []*item.Item
	if err := cursor.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("failed to decode items: %w", err)
	}

	return items, nil
}

// Update updates an existing item
func (r *ItemRepository) Update(ctx context.Context, itm *item.Item) error {
	update := bson.M{
		"$set": bson.M{
			"name":        itm.Name,
			"description": itm.Description,
			"price":       itm.Price,
			"quantity":    itm.Quantity,
			"sku":         itm.SKU,
			"category":    itm.Category,
			"is_active":   itm.IsActive,
			"updated_at":  itm.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": itm.ID}, update)
	if err != nil {
		return fmt.Errorf("failed to update item: %w", err)
	}

	if result.MatchedCount == 0 {
		return item.ErrNotFound
	}

	return nil
}

// Delete removes an item by ID
func (r *ItemRepository) Delete(ctx context.Context, id string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	if result.DeletedCount == 0 {
		return item.ErrNotFound
	}

	return nil
}

// Count returns the total number of items matching the filter
func (r *ItemRepository) Count(ctx context.Context, filter item.Filter) (int64, error) {
	// Build filter
	bsonFilter := bson.M{}
	if filter.Category != "" {
		bsonFilter["category"] = filter.Category
	}
	if filter.IsActive != nil {
		bsonFilter["is_active"] = *filter.IsActive
	}
	if filter.MinPrice != nil || filter.MaxPrice != nil {
		priceFilter := bson.M{}
		if filter.MinPrice != nil {
			priceFilter["$gte"] = *filter.MinPrice
		}
		if filter.MaxPrice != nil {
			priceFilter["$lte"] = *filter.MaxPrice
		}
		bsonFilter["price"] = priceFilter
	}

	count, err := r.collection.CountDocuments(ctx, bsonFilter)
	if err != nil {
		return 0, fmt.Errorf("failed to count items: %w", err)
	}

	return count, nil
}
