package service

import (
	"context"
	"fmt"

	"github.com/bankzxcv/streamproject/internal/application/dto"
	"github.com/bankzxcv/streamproject/internal/domain/article"
	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	"go.uber.org/zap"
)

// ArticleService implements article use cases
type ArticleService struct {
	repo   article.Repository
	logger *zap.Logger
	hub    websocket.Hub
}

// NewArticleService creates a new article service
func NewArticleService(repo article.Repository, logger *zap.Logger, hub websocket.Hub) *ArticleService {
	return &ArticleService{
		repo:   repo,
		logger: logger,
		hub:    hub,
	}
}

// Create creates a new article
func (s *ArticleService) Create(ctx context.Context, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	s.logger.Info("Creating article", zap.String("title", req.Title))

	// Create domain entity
	art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)
	if req.Tags != nil {
		art.Tags = req.Tags
	}

	// Persist
	if err := s.repo.Create(ctx, art); err != nil {
		s.logger.Error("Failed to create article", zap.Error(err))
		return nil, fmt.Errorf("failed to create article: %w", err)
	}

	s.logger.Info("Article created successfully", zap.String("id", art.ID))

	// Broadcast WebSocket event
	if s.hub != nil {
		response := s.toResponse(art)
		message := websocket.NewMessage(websocket.MessageTypeArticleCreated, response)
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted article.created event", zap.String("id", art.ID))
	}

	return s.toResponse(art), nil
}

// GetByID retrieves an article by ID
func (s *ArticleService) GetByID(ctx context.Context, id string) (*dto.ArticleResponse, error) {
	s.logger.Info("Getting article", zap.String("id", id))

	art, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == article.ErrNotFound {
			return nil, err
		}
		s.logger.Error("Failed to get article", zap.Error(err))
		return nil, fmt.Errorf("failed to get article: %w", err)
	}

	return s.toResponse(art), nil
}

// GetAll retrieves all articles with filtering
func (s *ArticleService) GetAll(ctx context.Context, filter *dto.ArticleFilter) (*dto.ArticleListResponse, error) {
	s.logger.Info("Getting all articles", zap.Any("filter", filter))

	// Set defaults
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	// Convert to domain filter
	domainFilter := article.Filter{
		Status: filter.Status,
		Author: filter.Author,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}

	articles, err := s.repo.GetAll(ctx, domainFilter)
	if err != nil {
		s.logger.Error("Failed to get articles", zap.Error(err))
		return nil, fmt.Errorf("failed to get articles: %w", err)
	}

	// Get total count
	total, err := s.repo.Count(ctx, domainFilter)
	if err != nil {
		s.logger.Error("Failed to count articles", zap.Error(err))
		total = 0
	}

	// Convert to response
	responses := make([]*dto.ArticleResponse, len(articles))
	for i, art := range articles {
		responses[i] = s.toResponse(art)
	}

	return &dto.ArticleListResponse{
		Articles: responses,
		Total:    total,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	}, nil
}

// Update updates an existing article
func (s *ArticleService) Update(ctx context.Context, id string, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	s.logger.Info("Updating article", zap.String("id", id))

	// Get existing article
	art, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == article.ErrNotFound {
			return nil, err
		}
		s.logger.Error("Failed to get article for update", zap.Error(err))
		return nil, fmt.Errorf("failed to get article: %w", err)
	}

	// Update fields
	if req.Title != "" || req.Content != "" || req.Author != "" {
		art.Update(req.Title, req.Content, req.Author)
	}
	if req.Status != "" {
		art.Status = req.Status
	}
	if req.Tags != nil {
		art.Tags = req.Tags
	}

	// Persist
	if err := s.repo.Update(ctx, art); err != nil {
		s.logger.Error("Failed to update article", zap.Error(err))
		return nil, fmt.Errorf("failed to update article: %w", err)
	}

	s.logger.Info("Article updated successfully", zap.String("id", id))

	// Broadcast WebSocket event
	if s.hub != nil {
		response := s.toResponse(art)
		message := websocket.NewMessage(websocket.MessageTypeArticleUpdated, response)
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted article.updated event", zap.String("id", id))
	}

	return s.toResponse(art), nil
}

// Delete deletes an article
func (s *ArticleService) Delete(ctx context.Context, id string) error {
	s.logger.Info("Deleting article", zap.String("id", id))

	if err := s.repo.Delete(ctx, id); err != nil {
		if err == article.ErrNotFound {
			return err
		}
		s.logger.Error("Failed to delete article", zap.Error(err))
		return fmt.Errorf("failed to delete article: %w", err)
	}

	s.logger.Info("Article deleted successfully", zap.String("id", id))

	// Broadcast WebSocket event
	if s.hub != nil {
		message := websocket.NewMessage(websocket.MessageTypeArticleDeleted, map[string]string{
			"id": id,
		})
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted article.deleted event", zap.String("id", id))
	}

	return nil
}

// toResponse converts domain entity to DTO response
func (s *ArticleService) toResponse(art *article.Article) *dto.ArticleResponse {
	return &dto.ArticleResponse{
		ID:        art.ID,
		Title:     art.Title,
		Content:   art.Content,
		Author:    art.Author,
		Status:    art.Status,
		Tags:      art.Tags,
		CreatedAt: art.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: art.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
