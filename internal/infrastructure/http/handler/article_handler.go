package handler

import (
	"net/http"

	"github.com/bankzxcv/streamproject/internal/application/dto"
	"github.com/bankzxcv/streamproject/internal/infrastructure/http/middleware"
	"github.com/bankzxcv/streamproject/internal/pkg/validator"
	"github.com/gorilla/mux"
)

// ArticleHandler handles article-related HTTP requests
type ArticleHandler struct {
	validator *validator.Validator
}

// NewArticleHandler creates a new ArticleHandler
func NewArticleHandler(validator *validator.Validator) *ArticleHandler {
	return &ArticleHandler{
		validator: validator,
	}
}

// CreateArticle handles POST /articles
func (h *ArticleHandler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateArticleRequest

	// Validate request
	if err := middleware.ValidateRequest(h.validator, w, r, &req); err != nil {
		return
	}

	// Convert to entity
	article := req.ToEntity()

	// TODO: Save article to database
	// For now, just return the created article
	response := dto.FromArticleEntity(article)

	middleware.RespondWithJSON(w, http.StatusCreated, response)
}

// UpdateArticle handles PUT /articles/{id}
func (h *ArticleHandler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Article ID is required")
		return
	}

	var req dto.UpdateArticleRequest

	// Validate request
	if err := middleware.ValidateRequest(h.validator, w, r, &req); err != nil {
		return
	}

	// TODO: Update article in database
	// For now, just return success
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Article updated successfully",
		"id":      id,
	})
}

// GetArticle handles GET /articles/{id}
func (h *ArticleHandler) GetArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Article ID is required")
		return
	}

	// TODO: Fetch article from database
	// For now, return a mock response
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "Article fetched successfully",
	})
}

// ListArticles handles GET /articles
func (h *ArticleHandler) ListArticles(w http.ResponseWriter, r *http.Request) {
	// TODO: Fetch articles from database with pagination
	// For now, return empty list
	response := dto.ArticleListResponse{
		Articles: []dto.ArticleResponse{},
		Total:    0,
		Page:     1,
		PageSize: 10,
	}

	middleware.RespondWithJSON(w, http.StatusOK, response)
}

// DeleteArticle handles DELETE /articles/{id}
func (h *ArticleHandler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		middleware.RespondWithError(w, http.StatusBadRequest, "Article ID is required")
		return
	}

	// TODO: Delete article from database
	// For now, just return success
	middleware.RespondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Article deleted successfully",
		"id":      id,
	})
}
