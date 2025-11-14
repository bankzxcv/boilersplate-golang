package mysql

import (
	"fmt"
	"time"

	"github.com/bankzxcv/streamproject/internal/domain/article"
	"github.com/bankzxcv/streamproject/internal/domain/item"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Client wraps the MySQL GORM client
type Client struct {
	db     *gorm.DB
	logger *zap.Logger
}

// Config holds MySQL connection configuration
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// NewClient creates a new MySQL client
func NewClient(cfg Config, log *zap.Logger) (*Client, error) {
	// Configure GORM logger
	gormLogger := logger.Default.LogMode(logger.Silent)

	// Open connection
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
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
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}

	log.Info("Connected to MySQL successfully")

	return &Client{
		db:     db,
		logger: log,
	}, nil
}

// Close closes the MySQL connection
func (c *Client) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Close(); err != nil {
		c.logger.Error("Failed to close MySQL connection", zap.Error(err))
		return err
	}

	c.logger.Info("Disconnected from MySQL")
	return nil
}

// GetDB returns the GORM database instance
func (c *Client) GetDB() *gorm.DB {
	return c.db
}

// AutoMigrate runs auto migration for all models
func (c *Client) AutoMigrate() error {
	c.logger.Info("Running MySQL auto migration")

	if err := c.db.AutoMigrate(
		&article.Article{},
		&item.Item{},
	); err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	c.logger.Info("MySQL auto migration completed")
	return nil
}
