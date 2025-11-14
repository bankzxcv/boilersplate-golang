package service

import (
	"context"
	"fmt"

	"github.com/bankzxcv/streamproject/internal/application/dto"
	"github.com/bankzxcv/streamproject/internal/domain/item"
	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	"go.uber.org/zap"
)

// ItemService implements item use cases
type ItemService struct {
	repo   item.Repository
	logger *zap.Logger
	hub    websocket.Hub
}

// NewItemService creates a new item service
func NewItemService(repo item.Repository, logger *zap.Logger, hub websocket.Hub) *ItemService {
	return &ItemService{
		repo:   repo,
		logger: logger,
		hub:    hub,
	}
}

// Create creates a new item
func (s *ItemService) Create(ctx context.Context, req *dto.CreateItemRequest) (*dto.ItemResponse, error) {
	s.logger.Info("Creating item", zap.String("name", req.Name))

	// Create domain entity
	itm := item.NewItem(req.Name, req.Description, req.Price, req.Quantity)
	itm.SKU = req.SKU
	itm.Category = req.Category

	// Persist
	if err := s.repo.Create(ctx, itm); err != nil {
		s.logger.Error("Failed to create item", zap.Error(err))
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	s.logger.Info("Item created successfully", zap.String("id", itm.ID))

	// Broadcast WebSocket event
	if s.hub != nil {
		response := s.toResponse(itm)
		message := websocket.NewMessage(websocket.MessageTypeItemCreated, response)
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted item.created event", zap.String("id", itm.ID))
	}

	return s.toResponse(itm), nil
}

// GetByID retrieves an item by ID
func (s *ItemService) GetByID(ctx context.Context, id string) (*dto.ItemResponse, error) {
	s.logger.Info("Getting item", zap.String("id", id))

	itm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == item.ErrNotFound {
			return nil, err
		}
		s.logger.Error("Failed to get item", zap.Error(err))
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	return s.toResponse(itm), nil
}

// GetAll retrieves all items with filtering
func (s *ItemService) GetAll(ctx context.Context, filter *dto.ItemFilter) (*dto.ItemListResponse, error) {
	s.logger.Info("Getting all items", zap.Any("filter", filter))

	// Set defaults
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	// Convert to domain filter
	domainFilter := item.Filter{
		Category: filter.Category,
		IsActive: filter.IsActive,
		MinPrice: filter.MinPrice,
		MaxPrice: filter.MaxPrice,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	}

	items, err := s.repo.GetAll(ctx, domainFilter)
	if err != nil {
		s.logger.Error("Failed to get items", zap.Error(err))
		return nil, fmt.Errorf("failed to get items: %w", err)
	}

	// Get total count
	total, err := s.repo.Count(ctx, domainFilter)
	if err != nil {
		s.logger.Error("Failed to count items", zap.Error(err))
		total = 0
	}

	// Convert to response
	responses := make([]*dto.ItemResponse, len(items))
	for i, itm := range items {
		responses[i] = s.toResponse(itm)
	}

	return &dto.ItemListResponse{
		Items:  responses,
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}, nil
}

// Update updates an existing item
func (s *ItemService) Update(ctx context.Context, id string, req *dto.UpdateItemRequest) (*dto.ItemResponse, error) {
	s.logger.Info("Updating item", zap.String("id", id))

	// Get existing item
	itm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == item.ErrNotFound {
			return nil, err
		}
		s.logger.Error("Failed to get item for update", zap.Error(err))
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	// Update fields
	if req.Name != "" {
		itm.Name = req.Name
	}
	if req.Description != "" {
		itm.Description = req.Description
	}
	if req.Price != nil {
		if err := itm.UpdatePrice(*req.Price); err != nil {
			return nil, err
		}
	}
	if req.Quantity != nil {
		if err := itm.UpdateStock(*req.Quantity); err != nil {
			return nil, err
		}
	}
	if req.SKU != "" {
		itm.SKU = req.SKU
	}
	if req.Category != "" {
		itm.Category = req.Category
	}
	if req.IsActive != nil {
		itm.IsActive = *req.IsActive
	}

	// Persist
	if err := s.repo.Update(ctx, itm); err != nil {
		s.logger.Error("Failed to update item", zap.Error(err))
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	s.logger.Info("Item updated successfully", zap.String("id", id))

	// Broadcast WebSocket event
	if s.hub != nil {
		response := s.toResponse(itm)
		message := websocket.NewMessage(websocket.MessageTypeItemUpdated, response)
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted item.updated event", zap.String("id", id))
	}

	return s.toResponse(itm), nil
}

// Delete deletes an item
func (s *ItemService) Delete(ctx context.Context, id string) error {
	s.logger.Info("Deleting item", zap.String("id", id))

	if err := s.repo.Delete(ctx, id); err != nil {
		if err == item.ErrNotFound {
			return err
		}
		s.logger.Error("Failed to delete item", zap.Error(err))
		return fmt.Errorf("failed to delete item: %w", err)
	}

	s.logger.Info("Item deleted successfully", zap.String("id", id))

	// Broadcast WebSocket event
	if s.hub != nil {
		message := websocket.NewMessage(websocket.MessageTypeItemDeleted, map[string]string{
			"id": id,
		})
		s.hub.Broadcast(message)
		s.logger.Info("Broadcasted item.deleted event", zap.String("id", id))
	}

	return nil
}

// toResponse converts domain entity to DTO response
func (s *ItemService) toResponse(itm *item.Item) *dto.ItemResponse {
	return &dto.ItemResponse{
		ID:          itm.ID,
		Name:        itm.Name,
		Description: itm.Description,
		Price:       itm.Price,
		Quantity:    itm.Quantity,
		SKU:         itm.SKU,
		Category:    itm.Category,
		IsActive:    itm.IsActive,
		CreatedAt:   itm.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   itm.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
