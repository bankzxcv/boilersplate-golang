package http

import (
	"github.com/bankzxcv/streamproject/internal/infrastructure/http/handler"
	"github.com/bankzxcv/streamproject/internal/infrastructure/http/middleware"
	"github.com/bankzxcv/streamproject/internal/infrastructure/websocket"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

// RouterConfig holds router configuration
type RouterConfig struct {
	HealthHandler  *handler.HealthHandler
	ArticleHandler *handler.ArticleHandler
	ItemHandler    *handler.ItemHandler
	WSHandler      *websocket.Handler
	Logger         *zap.Logger
}

// NewRouter creates a new HTTP router with all routes
func NewRouter(cfg RouterConfig) *mux.Router {
	r := mux.NewRouter()

	// Apply global middleware
	r.Use(middleware.Recovery(cfg.Logger))
	r.Use(middleware.Logger(cfg.Logger))
	r.Use(middleware.CORS())

	// API v1 routes
	api := r.PathPrefix("/api/v1").Subrouter()

	// Health check
	api.HandleFunc("/health", cfg.HealthHandler.Check).Methods("GET")

	// Article routes
	api.HandleFunc("/articles", cfg.ArticleHandler.Create).Methods("POST")
	api.HandleFunc("/articles", cfg.ArticleHandler.GetAll).Methods("GET")
	api.HandleFunc("/articles/{id}", cfg.ArticleHandler.GetByID).Methods("GET")
	api.HandleFunc("/articles/{id}", cfg.ArticleHandler.Update).Methods("PUT")
	api.HandleFunc("/articles/{id}", cfg.ArticleHandler.Delete).Methods("DELETE")

	// Item routes
	api.HandleFunc("/items", cfg.ItemHandler.Create).Methods("POST")
	api.HandleFunc("/items", cfg.ItemHandler.GetAll).Methods("GET")
	api.HandleFunc("/items/{id}", cfg.ItemHandler.GetByID).Methods("GET")
	api.HandleFunc("/items/{id}", cfg.ItemHandler.Update).Methods("PUT")
	api.HandleFunc("/items/{id}", cfg.ItemHandler.Delete).Methods("DELETE")

	// WebSocket endpoint
	api.HandleFunc("/ws", cfg.WSHandler.ServeWS)

	return r
}
