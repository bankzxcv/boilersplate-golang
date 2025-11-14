package handler

import (
	"net/http"

	"github.com/bankzxcv/streamproject/internal/application/dto"
	"github.com/bankzxcv/streamproject/internal/infrastructure/http/middleware"
	"github.com/bankzxcv/streamproject/internal/pkg/validator"
	"github.com/gorilla/mux"
)

// ItemHandler handles item-related HTTP requests
type ItemHandler struct {
	validator *validator.Validator
}

// NewItemHandler creates a new ItemHandler
func NewItemHandler(validator *validator.Validator) *ItemHandler {
	return &ItemHandler{
		validator: validator,
	}
}

// CreateItem handles POST /items
func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateItemRequest

	// Validate request
	if err := middleware.ValidateRequest(h.validator, w, r, &req); err != nil {
		return
	}

	// Convert to entity
	item := req.ToEntity()

	// TODO: Save item to database
	// For now, just return the created item
	response := dto.FromItemEntity(item)

	middleware.RespondWithJSON(w, http.StatusCreated, response)
}

// UpdateItem handles PUT /items/{id}
func (h *ItemHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Item ID is required")
		return
	}

	var req dto.UpdateItemRequest

	// Validate request
	if err := middleware.ValidateRequest(h.validator, w, r, &req); err != nil {
		return
	}

	// TODO: Update item in database
	// For now, just return success
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Item updated successfully",
		"id":      id,
	})
}

// GetItem handles GET /items/{id}
func (h *ItemHandler) GetItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Item ID is required")
		return
	}

	// TODO: Fetch item from database
	// For now, return a mock response
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "Item fetched successfully",
	})
}

// ListItems handles GET /items
func (h *ItemHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	// TODO: Fetch items from database with pagination
	// For now, return empty list
	response := dto.ItemListResponse{
		Items:    []dto.ItemResponse{},
		Total:    0,
		Page:     1,
		PageSize: 10,
	}

	middleware.RespondWithJSON(w, http.StatusOK, response)
}

// DeleteItem handles DELETE /items/{id}
func (h *ItemHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Item ID is required")
		return
	}

	// TODO: Delete item from database
	// For now, just return success
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Item deleted successfully",
		"id":      id,
	})
}
