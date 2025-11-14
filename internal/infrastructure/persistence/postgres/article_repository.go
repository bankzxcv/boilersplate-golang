package postgres

import (
	"context"
	"errors"

	"github.com/bankzxcv/streamproject/internal/domain/article"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ArticleRepository implements article.Repository for PostgreSQL
type ArticleRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewArticleRepository creates a new PostgreSQL article repository
func NewArticleRepository(client *Client, logger *zap.Logger) *ArticleRepository {
	return &ArticleRepository{
		db:     client.GetDB(),
		logger: logger,
	}
}

// Create stores a new article
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
	if err := r.db.WithContext(ctx).Create(art).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return article.ErrAlreadyExists
		}
		return err
	}
	return nil
}

// GetByID retrieves an article by ID
func (r *ArticleRepository) GetByID(ctx context.Context, id string) (*article.Article, error) {
	var art article.Article
	if err := r.db.WithContext(ctx).First(&art, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, article.ErrNotFound
		}
		return nil, err
	}
	return &art, nil
}

// GetAll retrieves articles with filtering
func (r *ArticleRepository) GetAll(ctx context.Context, filter article.Filter) ([]*article.Article, error) {
	var articles []*article.Article

	query := r.db.WithContext(ctx)

	// Apply filters
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Author != "" {
		query = query.Where("author = ?", filter.Author)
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

	if err := query.Find(&articles).Error; err != nil {
		return nil, err
	}

	return articles, nil
}

// Update updates an existing article
func (r *ArticleRepository) Update(ctx context.Context, art *article.Article) error {
	result := r.db.WithContext(ctx).Save(art)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return article.ErrNotFound
	}
	return nil
}

// Delete removes an article by ID
func (r *ArticleRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&article.Article{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return article.ErrNotFound
	}
	return nil
}

// Count returns the total number of articles matching the filter
func (r *ArticleRepository) Count(ctx context.Context, filter article.Filter) (int64, error) {
	var count int64

	query := r.db.WithContext(ctx).Model(&article.Article{})

	// Apply filters
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Author != "" {
		query = query.Where("author = ?", filter.Author)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}
