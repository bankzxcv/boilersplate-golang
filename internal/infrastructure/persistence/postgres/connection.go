package postgres

import (
	"fmt"
	"time"

	"github.com/bankzxcv/streamproject/internal/domain/article"
	"github.com/bankzxcv/streamproject/internal/domain/item"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Client wraps the PostgreSQL GORM client
type Client struct {
	db     *gorm.DB
	logger *zap.Logger
}

// Config holds PostgreSQL connection configuration
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// NewClient creates a new PostgreSQL client
func NewClient(cfg Config, log *zap.Logger) (*Client, error) {
	// Configure GORM logger
	gormLogger := logger.Default.LogMode(logger.Silent)

	// Open connection
	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// Get underlying SQL DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying SQL DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	log.Info("Connected to PostgreSQL successfully")

	return &Client{
		db:     db,
		logger: log,
	}, nil
}

// Close closes the PostgreSQL connection
func (c *Client) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Close(); err != nil {
		c.logger.Error("Failed to close PostgreSQL connection", zap.Error(err))
		return err
	}

	c.logger.Info("Disconnected from PostgreSQL")
	return nil
}

// GetDB returns the GORM database instance
func (c *Client) GetDB() *gorm.DB {
	return c.db
}

// AutoMigrate runs auto migration for all models
func (c *Client) AutoMigrate() error {
	c.logger.Info("Running PostgreSQL auto migration")

	if err := c.db.AutoMigrate(
		&article.Article{},
		&item.Item{},
	); err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	c.logger.Info("PostgreSQL auto migration completed")
	return nil
}
