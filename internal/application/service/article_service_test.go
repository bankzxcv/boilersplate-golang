package service

import (
	"context"
	"testing"

	"github.com/bankzxcv/streamproject/internal/application/dto"
	"github.com/bankzxcv/streamproject/internal/domain/article"
	"go.uber.org/zap"
)

// MockArticleRepository is a mock implementation of article.Repository
type MockArticleRepository struct {
	CreateFunc  func(ctx context.Context, art *article.Article) error
	GetByIDFunc func(ctx context.Context, id string) (*article.Article, error)
	GetAllFunc  func(ctx context.Context, filter article.Filter) ([]*article.Article, error)
	UpdateFunc  func(ctx context.Context, art *article.Article) error
	DeleteFunc  func(ctx context.Context, id string) error
	CountFunc   func(ctx context.Context, filter article.Filter) (int64, error)
}

func (m *MockArticleRepository) Create(ctx context.Context, art *article.Article) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, art)
	}
	return nil
}

func (m *MockArticleRepository) GetByID(ctx context.Context, id string) (*article.Article, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, article.ErrNotFound
}

func (m *MockArticleRepository) GetAll(ctx context.Context, filter article.Filter) ([]*article.Article, error) {
	if m.GetAllFunc != nil {
		return m.GetAllFunc(ctx, filter)
	}
	return []*article.Article{}, nil
}

func (m *MockArticleRepository) Update(ctx context.Context, art *article.Article) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, art)
	}
	return nil
}

func (m *MockArticleRepository) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockArticleRepository) Count(ctx context.Context, filter article.Filter) (int64, error) {
	if m.CountFunc != nil {
		return m.CountFunc(ctx, filter)
	}
	return 0, nil
}

func TestArticleService_Create(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	mockRepo := &MockArticleRepository{
		CreateFunc: func(ctx context.Context, art *article.Article) error {
			return nil
		},
	}

	service := NewArticleService(mockRepo, logger)

	req := &dto.CreateArticleRequest{
		Title:   "Test Article",
		Content: "This is a test article content",
		Author:  "Test Author",
		Status:  "draft",
	}

	result, err := service.Create(context.Background(), req)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result == nil {
		t.Error("Expected result, got nil")
	}

	if result.Title != req.Title {
		t.Errorf("Expected title %s, got %s", req.Title, result.Title)
	}
}

func TestArticleService_GetByID(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	testArticle := article.NewArticle("Test Article", "Content", "Author", "draft")

	mockRepo := &MockArticleRepository{
		GetByIDFunc: func(ctx context.Context, id string) (*article.Article, error) {
			if id == testArticle.ID {
				return testArticle, nil
			}
			return nil, article.ErrNotFound
		},
	}

	service := NewArticleService(mockRepo, logger)

	// Test successful retrieval
	result, err := service.GetByID(context.Background(), testArticle.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result.ID != testArticle.ID {
		t.Errorf("Expected ID %s, got %s", testArticle.ID, result.ID)
	}

	// Test not found
	_, err = service.GetByID(context.Background(), "nonexistent")
	if err != article.ErrNotFound {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}
