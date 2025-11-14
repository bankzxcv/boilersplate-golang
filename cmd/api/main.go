package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bankzxcv/streamproject/internal/application/service"
	"github.com/bankzxcv/streamproject/internal/domain/article"
	"github.com/bankzxcv/streamproject/internal/domain/item"
	"github.com/bankzxcv/streamproject/internal/infrastructure/config"
	httpServer "github.com/bankzxcv/streamproject/internal/infrastructure/http"
	"github.com/bankzxcv/streamproject/internal/infrastructure/http/handler"
	"github.com/bankzxcv/streamproject/internal/infrastructure/persistence/mongodb"
	"github.com/bankzxcv/streamproject/internal/infrastructure/persistence/mysql"
	"github.com/bankzxcv/streamproject/internal/infrastructure/persistence/postgres"
	"github.com/bankzxcv/streamproject/internal/infrastructure/websocket"
	"github.com/bankzxcv/streamproject/internal/pkg/logger"
	"github.com/bankzxcv/streamproject/internal/pkg/validator"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.NewLogger(logger.Config{
		Level:       cfg.Logger.Level,
		Development: cfg.Logger.Development,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting application",
		zap.String("server", cfg.GetServerAddress()),
		zap.String("database", cfg.Database.Driver),
	)

	// Initialize validator
	valid := validator.New()

	// Initialize database and repositories based on driver
	var articleRepo article.Repository
	var itemRepo item.Repository
	var cleanup func()

	switch cfg.Database.Driver {
	case "mongodb":
		cleanup = initMongoDB(cfg, log, &articleRepo, &itemRepo)
	case "postgres":
		cleanup = initPostgreSQL(cfg, log, &articleRepo, &itemRepo)
	case "mysql":
		cleanup = initMySQL(cfg, log, &articleRepo, &itemRepo)
	default:
		log.Fatal("Unsupported database driver", zap.String("driver", cfg.Database.Driver))
	}
	defer cleanup()

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(log)

	// Start WebSocket hub in goroutine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go wsHub.Run(ctx)

	log.Info("WebSocket hub started")

	// Initialize services with WebSocket hub
	articleService := service.NewArticleService(articleRepo, log, wsHub)
	itemService := service.NewItemService(itemRepo, log, wsHub)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler()
	articleHandler := handler.NewArticleHandler(articleService, valid, log)
	itemHandler := handler.NewItemHandler(itemService, valid, log)
	wsHandler := websocket.NewHandler(wsHub, log)

	// Create router
	router := httpServer.NewRouter(httpServer.RouterConfig{
		HealthHandler:  healthHandler,
		ArticleHandler: articleHandler,
		ItemHandler:    itemHandler,
		WSHandler:      wsHandler,
		Logger:         log,
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Info("Server listening", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Stop WebSocket hub
	if err := wsHub.Shutdown(); err != nil {
		log.Error("Failed to shutdown WebSocket hub", zap.Error(err))
	}

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}

// initMongoDB initializes MongoDB connection and repositories
func initMongoDB(cfg *config.Config, log *zap.Logger, articleRepo *article.Repository, itemRepo *item.Repository) func() {
	dsn := cfg.GetDatabaseDSN()
	client, err := mongodb.NewClient(dsn, cfg.Database.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}

	*articleRepo = mongodb.NewArticleRepository(client, log)
	*itemRepo = mongodb.NewItemRepository(client, log)

	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Close(ctx); err != nil {
			log.Error("Failed to close MongoDB connection", zap.Error(err))
		}
	}
}

// initPostgreSQL initializes PostgreSQL connection and repositories
func initPostgreSQL(cfg *config.Config, log *zap.Logger, articleRepo *article.Repository, itemRepo *item.Repository) func() {
	dsn := cfg.GetDatabaseDSN()
	client, err := postgres.NewClient(postgres.Config{
		DSN:             dsn,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: time.Duration(cfg.Database.ConnMaxLifetime) * time.Second,
	}, log)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL", zap.Error(err))
	}

	// Run auto migration
	if err := client.AutoMigrate(); err != nil {
		log.Fatal("Failed to run auto migration", zap.Error(err))
	}

	*articleRepo = postgres.NewArticleRepository(client, log)
	*itemRepo = postgres.NewItemRepository(client, log)

	return func() {
		if err := client.Close(); err != nil {
			log.Error("Failed to close PostgreSQL connection", zap.Error(err))
		}
	}
}

// initMySQL initializes MySQL connection and repositories
func initMySQL(cfg *config.Config, log *zap.Logger, articleRepo *article.Repository, itemRepo *item.Repository) func() {
	dsn := cfg.GetDatabaseDSN()
	client, err := mysql.NewClient(mysql.Config{
		DSN:             dsn,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: time.Duration(cfg.Database.ConnMaxLifetime) * time.Second,
	}, log)
	if err != nil {
		log.Fatal("Failed to connect to MySQL", zap.Error(err))
	}

	// Run auto migration
	if err := client.AutoMigrate(); err != nil {
		log.Fatal("Failed to run auto migration", zap.Error(err))
	}

	*articleRepo = mysql.NewArticleRepository(client, log)
	*itemRepo = mysql.NewItemRepository(client, log)

	return func() {
		if err := client.Close(); err != nil {
			log.Error("Failed to close MySQL connection", zap.Error(err))
		}
	}
}
