package mongodb

import (
	"context"
	"fmt"

	"github.com/bankzxcv/streamproject/internal/domain/article"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

// ArticleRepository implements article.Repository for MongoDB
type ArticleRepository struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

// NewArticleRepository creates a new MongoDB article repository
func NewArticleRepository(client *Client, logger *zap.Logger) *ArticleRepository {
	return &ArticleRepository{
		collection: client.GetCollection("articles"),
		logger:     logger,
	}
}

// Create stores a new article
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
	_, err := r.collection.InsertOne(ctx, art)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return article.ErrAlreadyExists
		}
		return fmt.Errorf("failed to insert article: %w", err)
	}
	return nil
}

// GetByID retrieves an article by ID
func (r *ArticleRepository) GetByID(ctx context.Context, id string) (*article.Article, error) {
	var art article.Article
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&art)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, article.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find article: %w", err)
	}
	return &art, nil
}

// GetAll retrieves articles with filtering
func (r *ArticleRepository) GetAll(ctx context.Context, filter article.Filter) ([]*article.Article, error) {
	// Build filter
	bsonFilter := bson.M{}
	if filter.Status != "" {
		bsonFilter["status"] = filter.Status
	}
	if filter.Author != "" {
		bsonFilter["author"] = filter.Author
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
		return nil, fmt.Errorf("failed to find articles: %w", err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var articles []*article.Article
	if err := cursor.All(ctx, &articles); err != nil {
		return nil, fmt.Errorf("failed to decode articles: %w", err)
	}

	return articles, nil
}

// Update updates an existing article
func (r *ArticleRepository) Update(ctx context.Context, art *article.Article) error {
	update := bson.M{
		"$set": bson.M{
			"title":      art.Title,
			"content":    art.Content,
			"author":     art.Author,
			"status":     art.Status,
			"tags":       art.Tags,
			"updated_at": art.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": art.ID}, update)
	if err != nil {
		return fmt.Errorf("failed to update article: %w", err)
	}

	if result.MatchedCount == 0 {
		return article.ErrNotFound
	}

	return nil
}

// Delete removes an article by ID
func (r *ArticleRepository) Delete(ctx context.Context, id string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete article: %w", err)
	}

	if result.DeletedCount == 0 {
		return article.ErrNotFound
	}

	return nil
}

// Count returns the total number of articles matching the filter
func (r *ArticleRepository) Count(ctx context.Context, filter article.Filter) (int64, error) {
	// Build filter
	bsonFilter := bson.M{}
	if filter.Status != "" {
		bsonFilter["status"] = filter.Status
	}
	if filter.Author != "" {
		bsonFilter["author"] = filter.Author
	}

	count, err := r.collection.CountDocuments(ctx, bsonFilter)
	if err != nil {
		return 0, fmt.Errorf("failed to count articles: %w", err)
	}

	return count, nil
}
