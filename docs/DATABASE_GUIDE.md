# Database Guide

## Table of Contents

- [Introduction](#introduction)
- [Database Abstraction Overview](#database-abstraction-overview)
- [Repository Pattern](#repository-pattern)
- [Supported Databases](#supported-databases)
  - [MongoDB](#mongodb)
  - [PostgreSQL](#postgresql)
  - [MySQL](#mysql)
- [Switching Databases](#switching-databases)
- [Adding a New Database](#adding-a-new-database)
- [Connection Management](#connection-management)
- [Migrations](#migrations)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

---

## Introduction

One of the most powerful features of this hexagonal architecture implementation is **database agnosticism**. You can switch between MongoDB, PostgreSQL, and MySQL with a single configuration change - no code modifications required!

This guide explains:
- How the database abstraction works
- How to use each supported database
- How to add support for a new database
- Best practices for database management

---

## Database Abstraction Overview

### The Magic Behind Database Switching

```
┌─────────────────────────────────────────────────────────────┐
│  YOUR APPLICATION LOGIC                                      │
│  "I need to save an article"                                 │
└───────────────────────┬─────────────────────────────────────┘
                        │
                        │ Talks to interface (Port)
                        ▼
┌─────────────────────────────────────────────────────────────┐
│  REPOSITORY INTERFACE (Port)                                 │
│  File: internal/domain/article/repository.go                 │
│                                                              │
│  type Repository interface {                                 │
│      Create(ctx, *Article) error                             │
│      GetByID(ctx, id) (*Article, error)                      │
│      // ... other methods                                    │
│  }                                                            │
└───────────────────────┬─────────────────────────────────────┘
                        │
            ┌───────────┼───────────┐
            │           │           │
            ▼           ▼           ▼
┌────────────────┐ ┌──────────┐ ┌────────┐
│  MongoDB       │ │ Postgres │ │ MySQL  │
│  Adapter       │ │ Adapter  │ │ Adapter│
└────────────────┘ └──────────┘ └────────┘

ALL implement the SAME interface!
```

### How It Works

1. **Domain Layer** defines what operations are needed (the interface/port)
2. **Infrastructure Layer** provides multiple implementations (adapters)
3. **Main.go** chooses which adapter to use based on configuration
4. **Application Layer** uses the interface without knowing the concrete implementation

This is the **Strategy Pattern** combined with **Dependency Injection**.

---

## Repository Pattern

The Repository Pattern provides an abstraction layer between the domain/application layer and the data access layer.

### Repository Interface

**File**: `internal/domain/article/repository.go` (Lines 15-33)

```go
package article

import "context"

// Filter represents filtering options for querying articles
type Filter struct {
    Status string
    Author string
    Limit  int
    Offset int
}

// Repository defines the interface for article persistence operations
// This is a PORT in hexagonal architecture - implementations are adapters
type Repository interface {
    // Create stores a new article
    Create(ctx context.Context, article *Article) error

    // GetByID retrieves an article by its ID
    GetByID(ctx context.Context, id string) (*Article, error)

    // GetAll retrieves articles with optional filtering
    GetAll(ctx context.Context, filter Filter) ([]*Article, error)

    // Update updates an existing article
    Update(ctx context.Context, article *Article) error

    // Delete removes an article by ID
    Delete(ctx context.Context, id string) error

    // Count returns the total number of articles matching the filter
    Count(ctx context.Context, filter Filter) (int64, error)
}
```

### Key Characteristics

1. **Interface, not struct** - Allows multiple implementations
2. **Context-aware** - All methods accept `context.Context` for cancellation/timeout
3. **Domain types** - Uses `*Article` from domain, not DTOs
4. **Error handling** - Returns errors, not HTTP status codes
5. **No database specifics** - No MongoDB/SQL types in the interface

---

## Supported Databases

### MongoDB

#### Setup

**Docker Compose** (recommended for development):

```yaml
# docker-compose.yml
mongodb:
  image: mongo:latest
  container_name: boilerplate-mongodb
  ports:
    - "27017:27017"
  environment:
    MONGO_INITDB_DATABASE: boilerplate
  volumes:
    - mongodb_data:/data/db
```

Start MongoDB:
```bash
docker-compose up -d mongodb
```

#### Configuration

**File**: `config/config.yaml`

```yaml
database:
  driver: "mongodb"
  host: "localhost"
  port: 27017
  database: "boilerplate"
  username: ""      # Optional - for auth
  password: ""      # Optional - for auth
  # Alternative: use full URI
  uri: "mongodb://localhost:27017/boilerplate"
```

#### Implementation

**Connection**: `internal/infrastructure/persistence/mongodb/connection.go`

```go
// Lines 14-18
type Client struct {
    client   *mongo.Client
    database *mongo.Database
    logger   *zap.Logger
}

// Lines 21-48
func NewClient(uri, database string, logger *zap.Logger) (*Client, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Set client options
    clientOptions := options.Client().ApplyURI(uri)

    // Connect to MongoDB
    client, err := mongo.Connect(ctx, clientOptions)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
    }

    // Ping the database to verify connection
    if err := client.Ping(ctx, nil); err != nil {
        return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
    }

    logger.Info("Connected to MongoDB successfully",
        zap.String("database", database),
    )

    return &Client{
        client:   client,
        database: client.Database(database),
        logger:   logger,
    }, nil
}
```

**Repository Implementation**: `internal/infrastructure/persistence/mongodb/article_repository.go`

```go
// Lines 14-26
type ArticleRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}

func NewArticleRepository(client *Client, logger *zap.Logger) *ArticleRepository {
    return &ArticleRepository{
        collection: client.GetCollection("articles"),
        logger:     logger,
    }
}

// Lines 28-38 - Create method
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    _, err := r.collection.InsertOne(ctx, art)
    if err != nil {
        if mongo.IsDuplicateKeyError(err) {
            return article.ErrAlreadyExists
        }
        return fmt.Errorf("failed to insert article: %w", err)
    }
    return nil
}

// Lines 40-51 - GetByID method
func (r *ArticleRepository) GetByID(ctx context.Context, id string) (*article.Article, error) {
    var art article.Article
    err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&art)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            return nil, article.ErrNotFound
        }
        return nil, fmt.Errorf("failed to find article: %w", err)
    }
    return &art, nil
}

// Lines 53-88 - GetAll method with filtering
func (r *ArticleRepository) GetAll(ctx context.Context, filter article.Filter) ([]*article.Article, error) {
    // Build filter
    bsonFilter := bson.M{}
    if filter.Status != "" {
        bsonFilter["status"] = filter.Status
    }
    if filter.Author != "" {
        bsonFilter["author"] = filter.Author
    }

    // Build options
    opts := options.Find()
    if filter.Limit > 0 {
        opts.SetLimit(int64(filter.Limit))
    }
    if filter.Offset > 0 {
        opts.SetSkip(int64(filter.Offset))
    }
    opts.SetSort(bson.D{{Key: "created_at", Value: -1}})

    // Execute query
    cursor, err := r.collection.Find(ctx, bsonFilter, opts)
    if err != nil {
        return nil, fmt.Errorf("failed to find articles: %w", err)
    }
    defer cursor.Close(ctx)

    // Decode results
    var articles []*article.Article
    if err := cursor.All(ctx, &articles); err != nil {
        return nil, fmt.Errorf("failed to decode articles: %w", err)
    }

    return articles, nil
}
```

#### MongoDB-Specific Features

1. **Document-based storage** - Articles stored as JSON-like documents
2. **Flexible schema** - Can easily add fields without migrations
3. **Embedded arrays** - Tags stored as array in document
4. **BSON tags** - Use `bson:"field_name"` tags in entity struct

**Entity tags for MongoDB**:
```go
// internal/domain/article/entity.go
type Article struct {
    ID        string    `json:"id" bson:"_id" gorm:"primaryKey"`
    Title     string    `json:"title" bson:"title" gorm:"type:varchar(200)"`
    Tags      []string  `json:"tags,omitempty" bson:"tags,omitempty" gorm:"-"`
    CreatedAt time.Time `json:"created_at" bson:"created_at" gorm:"autoCreateTime"`
}
```

---

### PostgreSQL

#### Setup

**Docker Compose** (recommended for development):

```yaml
# docker-compose.yml
postgres:
  image: postgres:15
  container_name: boilerplate-postgres
  ports:
    - "5432:5432"
  environment:
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: password
    POSTGRES_DB: boilerplate
  volumes:
    - postgres_data:/var/lib/postgresql/data
```

Start PostgreSQL:
```bash
docker-compose up -d postgres
```

#### Configuration

**File**: `config/config.yaml`

```yaml
database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  database: "boilerplate"
  username: "postgres"
  password: "password"

  # Connection pool settings
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300  # seconds
```

#### Implementation

**Connection**: `internal/infrastructure/persistence/postgres/connection.go`

```go
// Lines 15-27
type Client struct {
    db     *gorm.DB
    logger *zap.Logger
}

type Config struct {
    DSN             string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

// Lines 29-64
func NewClient(cfg Config, log *zap.Logger) (*Client, error) {
    // Configure GORM logger (silent mode for production)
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

// Lines 87-100 - Auto Migration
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
```

**Repository Implementation**: `internal/infrastructure/persistence/postgres/article_repository.go`

```go
// Lines 12-24
type ArticleRepository struct {
    db     *gorm.DB
    logger *zap.Logger
}

func NewArticleRepository(client *Client, logger *zap.Logger) *ArticleRepository {
    return &ArticleRepository{
        db:     client.GetDB(),
        logger: logger,
    }
}

// Lines 26-35 - Create method
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    if err := r.db.WithContext(ctx).Create(art).Error; err != nil {
        if errors.Is(err, gorm.ErrDuplicatedKey) {
            return article.ErrAlreadyExists
        }
        return err
    }
    return nil
}

// Lines 37-47 - GetByID method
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

// Lines 49-79 - GetAll method with filtering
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
```

#### PostgreSQL-Specific Features

1. **ACID compliance** - Full transaction support
2. **Strong typing** - Schema enforced by database
3. **Auto migration** - GORM auto-creates tables
4. **Connection pooling** - Configurable pool settings
5. **JSON support** - Can store tags as JSONB column
6. **GORM tags** - Use `gorm:"..."` tags in entity struct

**Entity tags for PostgreSQL**:
```go
type Article struct {
    ID        string    `gorm:"primaryKey"`
    Title     string    `gorm:"type:varchar(200);not null"`
    Status    string    `gorm:"type:varchar(20);not null;default:'draft'"`
    CreatedAt time.Time `gorm:"autoCreateTime"`
    UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
```

---

### MySQL

#### Setup

**Docker Compose** (recommended for development):

```yaml
# docker-compose.yml
mysql:
  image: mysql:8
  container_name: boilerplate-mysql
  ports:
    - "3306:3306"
  environment:
    MYSQL_ROOT_PASSWORD: rootpassword
    MYSQL_DATABASE: boilerplate
    MYSQL_USER: user
    MYSQL_PASSWORD: password
  volumes:
    - mysql_data:/var/lib/mysql
```

Start MySQL:
```bash
docker-compose up -d mysql
```

#### Configuration

**File**: `config/config.yaml`

```yaml
database:
  driver: "mysql"
  host: "localhost"
  port: 3306
  database: "boilerplate"
  username: "user"
  password: "password"

  # Connection pool settings
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300  # seconds
```

#### Implementation

MySQL implementation is very similar to PostgreSQL since both use GORM. The main differences are:

1. **DSN format** (`internal/infrastructure/config/config.go` Lines 161-168):

```go
case "mysql":
    return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        c.Database.Username,
        c.Database.Password,
        c.Database.Host,
        c.Database.Port,
        c.Database.Database,
    )
```

2. **Driver import** (`internal/infrastructure/persistence/mysql/connection.go`):

```go
import (
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

func NewClient(cfg Config, log *zap.Logger) (*Client, error) {
    db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{
        Logger: gormLogger,
    })
    // ... rest is similar to PostgreSQL
}
```

#### MySQL-Specific Features

1. **InnoDB engine** - ACID compliance with row-level locking
2. **utf8mb4 charset** - Full UTF-8 support (including emojis)
3. **parseTime=True** - Automatically parse DATE/DATETIME to time.Time
4. **Auto migration** - GORM auto-creates tables

---

## Switching Databases

### Method 1: Configuration File

Edit `config/config.yaml`:

```yaml
# Switch to MongoDB
database:
  driver: "mongodb"
  host: "localhost"
  port: 27017
  database: "boilerplate"

# Or switch to PostgreSQL
database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  database: "boilerplate"
  username: "postgres"
  password: "password"

# Or switch to MySQL
database:
  driver: "mysql"
  host: "localhost"
  port: 3306
  database: "boilerplate"
  username: "user"
  password: "password"
```

Restart the application:
```bash
make run
```

### Method 2: Environment Variables

```bash
# Switch to MongoDB
export APP_DATABASE_DRIVER=mongodb
export APP_DATABASE_PORT=27017

# Switch to PostgreSQL
export APP_DATABASE_DRIVER=postgres
export APP_DATABASE_PORT=5432
export APP_DATABASE_USERNAME=postgres
export APP_DATABASE_PASSWORD=password

# Switch to MySQL
export APP_DATABASE_DRIVER=mysql
export APP_DATABASE_PORT=3306
export APP_DATABASE_USERNAME=user
export APP_DATABASE_PASSWORD=password

# Run
go run cmd/api/main.go
```

### Method 3: Makefile

```bash
# Run with specific database
make run-mongodb
make run-postgres
make run-mysql
```

### How It Works

**File**: `cmd/api/main.go` (Lines 53-68)

```go
var articleRepo article.Repository
var itemRepo item.Repository
var cleanup func()

// Factory pattern - choose adapter based on config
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

// Service uses the interface, doesn't know which adapter
articleService := service.NewArticleService(articleRepo, log)
```

---

## Adding a New Database

Let's add support for **SQLite** as an example.

### Step 1: Create Connection File

**File**: `internal/infrastructure/persistence/sqlite/connection.go`

```go
package sqlite

import (
    "fmt"
    "time"

    "github.com/bankzxcv/streamproject/internal/domain/article"
    "github.com/bankzxcv/streamproject/internal/domain/item"
    "go.uber.org/zap"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

type Client struct {
    db     *gorm.DB
    logger *zap.Logger
}

type Config struct {
    FilePath string  // e.g., "./data/boilerplate.db"
}

func NewClient(cfg Config, log *zap.Logger) (*Client, error) {
    // Configure GORM logger
    gormLogger := logger.Default.LogMode(logger.Silent)

    // Open SQLite connection
    db, err := gorm.Open(sqlite.Open(cfg.FilePath), &gorm.Config{
        Logger: gormLogger,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
    }

    log.Info("Connected to SQLite successfully", zap.String("file", cfg.FilePath))

    return &Client{
        db:     db,
        logger: log,
    }, nil
}

func (c *Client) Close() error {
    sqlDB, err := c.db.DB()
    if err != nil {
        return err
    }
    return sqlDB.Close()
}

func (c *Client) GetDB() *gorm.DB {
    return c.db
}

func (c *Client) AutoMigrate() error {
    c.logger.Info("Running SQLite auto migration")

    if err := c.db.AutoMigrate(
        &article.Article{},
        &item.Item{},
    ); err != nil {
        return fmt.Errorf("failed to auto migrate: %w", err)
    }

    c.logger.Info("SQLite auto migration completed")
    return nil
}
```

### Step 2: Create Repository Implementation

**File**: `internal/infrastructure/persistence/sqlite/article_repository.go`

```go
package sqlite

import (
    "context"
    "errors"

    "github.com/bankzxcv/streamproject/internal/domain/article"
    "go.uber.org/zap"
    "gorm.io/gorm"
)

type ArticleRepository struct {
    db     *gorm.DB
    logger *zap.Logger
}

func NewArticleRepository(client *Client, logger *zap.Logger) *ArticleRepository {
    return &ArticleRepository{
        db:     client.GetDB(),
        logger: logger,
    }
}

// Implement all methods from article.Repository interface
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    if err := r.db.WithContext(ctx).Create(art).Error; err != nil {
        if errors.Is(err, gorm.ErrDuplicatedKey) {
            return article.ErrAlreadyExists
        }
        return err
    }
    return nil
}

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

// ... implement other methods (GetAll, Update, Delete, Count)
```

### Step 3: Update Configuration

**File**: `internal/infrastructure/config/config.go`

Add SQLite DSN generation:

```go
func (c *Config) GetDatabaseDSN() string {
    switch c.Database.Driver {
    case "mongodb":
        // ... existing code ...

    case "postgres":
        // ... existing code ...

    case "mysql":
        // ... existing code ...

    case "sqlite":
        // For SQLite, return file path
        if c.Database.Database == "" {
            return "./data/boilerplate.db"
        }
        return c.Database.Database

    default:
        return ""
    }
}
```

Update validation:

```go
func validate(cfg *Config) error {
    validDrivers := map[string]bool{
        "mongodb":  true,
        "postgres": true,
        "mysql":    true,
        "sqlite":   true,  // Add SQLite
    }

    if !validDrivers[cfg.Database.Driver] {
        return fmt.Errorf("invalid database driver: %s", cfg.Database.Driver)
    }

    return nil
}
```

### Step 4: Wire Everything in main.go

**File**: `cmd/api/main.go`

Add initialization function:

```go
import (
    // ... existing imports ...
    "github.com/bankzxcv/streamproject/internal/infrastructure/persistence/sqlite"
)

func initSQLite(cfg *config.Config, log *zap.Logger, articleRepo *article.Repository, itemRepo *item.Repository) func() {
    dsn := cfg.GetDatabaseDSN()
    client, err := sqlite.NewClient(sqlite.Config{
        FilePath: dsn,
    }, log)
    if err != nil {
        log.Fatal("Failed to connect to SQLite", zap.Error(err))
    }

    // Run auto migration
    if err := client.AutoMigrate(); err != nil {
        log.Fatal("Failed to run auto migration", zap.Error(err))
    }

    *articleRepo = sqlite.NewArticleRepository(client, log)
    *itemRepo = sqlite.NewItemRepository(client, log)

    return func() {
        if err := client.Close(); err != nil {
            log.Error("Failed to close SQLite connection", zap.Error(err))
        }
    }
}
```

Add to switch statement:

```go
switch cfg.Database.Driver {
case "mongodb":
    cleanup = initMongoDB(cfg, log, &articleRepo, &itemRepo)
case "postgres":
    cleanup = initPostgreSQL(cfg, log, &articleRepo, &itemRepo)
case "mysql":
    cleanup = initMySQL(cfg, log, &articleRepo, &itemRepo)
case "sqlite":
    cleanup = initSQLite(cfg, log, &articleRepo, &itemRepo)
default:
    log.Fatal("Unsupported database driver", zap.String("driver", cfg.Database.Driver))
}
```

### Step 5: Add Dependencies

```bash
go get gorm.io/driver/sqlite
```

### Step 6: Use It

**Config**:
```yaml
database:
  driver: "sqlite"
  database: "./data/boilerplate.db"
```

**Run**:
```bash
make run
```

That's it! You've added a new database adapter!

---

## Connection Management

### Connection Pooling (SQL Databases)

For PostgreSQL and MySQL, connection pooling is configured:

**File**: `internal/infrastructure/persistence/postgres/connection.go` (Lines 48-51)

```go
sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)      // Maximum open connections
sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)      // Maximum idle connections
sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime) // Maximum lifetime
```

**Configuration**:
```yaml
database:
  max_open_conns: 25      # Maximum open connections
  max_idle_conns: 5       # Idle connections to keep
  conn_max_lifetime: 300  # Connection lifetime (seconds)
```

**Best Practices**:
- **max_open_conns**: Set based on your database server capacity
  - Development: 25
  - Production: 100-200 (depending on load)

- **max_idle_conns**: Set to 10-20% of max_open_conns
  - Keeps connections warm for quick reuse
  - Don't set too high (wastes resources)

- **conn_max_lifetime**: 300 seconds (5 minutes) is typical
  - Prevents stale connections
  - Allows connection pool rotation

### Graceful Shutdown

All database connections are properly closed on application shutdown:

**File**: `cmd/api/main.go` (Lines 68, 104-119)

```go
// Initialize database
switch cfg.Database.Driver {
case "mongodb":
    cleanup = initMongoDB(...)
// ... other cases ...
}
defer cleanup()  // Cleanup called on shutdown

// ... later in main ...

// Wait for interrupt signal
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

log.Info("Shutting down server...")

// Graceful shutdown with timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

if err := srv.Shutdown(ctx); err != nil {
    log.Fatal("Server forced to shutdown", zap.Error(err))
}
// cleanup() is called via defer, closing database connections

log.Info("Server exited")
```

### Context Timeout

All database operations use context with timeout:

```go
// Example from MongoDB connection
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

client, err := mongo.Connect(ctx, clientOptions)
```

---

## Migrations

### Auto Migration (GORM - PostgreSQL/MySQL/SQLite)

GORM automatically creates/updates tables:

```go
// Lines 87-100 in postgres/connection.go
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
```

**What auto migration does**:
- Creates tables if they don't exist
- Adds new columns
- Creates indexes
- **Does NOT** delete columns or tables (safe)

### Manual Migration (MongoDB)

MongoDB doesn't require schema migrations, but you can create indexes:

```go
// Example: Create index on email field
func (c *Client) CreateIndexes() error {
    collection := c.GetCollection("articles")

    indexModel := mongo.IndexModel{
        Keys: bson.D{{Key: "author", Value: 1}},
        Options: options.Index().SetUnique(false),
    }

    _, err := collection.Indexes().CreateOne(context.Background(), indexModel)
    return err
}
```

### Migration Tools

For more complex migrations, consider using:

1. **golang-migrate** - Database migration tool
   ```bash
   go get -u github.com/golang-migrate/migrate/v4
   ```

2. **goose** - Database migration tool
   ```bash
   go get -u github.com/pressly/goose/v3
   ```

---

## Best Practices

### 1. Always Use Context

```go
// ✓ GOOD
func (r *Repository) Create(ctx context.Context, art *article.Article) error {
    return r.db.WithContext(ctx).Create(art).Error
}

// ✗ BAD
func (r *Repository) Create(art *article.Article) error {
    return r.db.Create(art).Error  // No context!
}
```

### 2. Handle Database-Specific Errors

```go
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    if err := r.db.WithContext(ctx).Create(art).Error; err != nil {
        // Convert database-specific error to domain error
        if errors.Is(err, gorm.ErrDuplicatedKey) {
            return article.ErrAlreadyExists
        }
        return err
    }
    return nil
}
```

### 3. Use Prepared Statements

GORM automatically uses prepared statements:

```go
// This is parameterized (safe from SQL injection)
db.Where("status = ?", status).Find(&articles)

// ✗ NEVER do string concatenation
db.Where("status = '" + status + "'").Find(&articles)  // SQL injection risk!
```

### 4. Close Cursors (MongoDB)

```go
cursor, err := r.collection.Find(ctx, filter)
if err != nil {
    return nil, err
}
defer cursor.Close(ctx)  // ✓ Always close cursor
```

### 5. Use Transactions for Multiple Operations

```go
func (s *ArticleService) CreateWithTags(ctx context.Context, article *article.Article, tags []string) error {
    // Start transaction
    tx := s.db.Begin()

    // Create article
    if err := tx.Create(article).Error; err != nil {
        tx.Rollback()
        return err
    }

    // Create tags
    for _, tag := range tags {
        if err := tx.Create(&Tag{Name: tag, ArticleID: article.ID}).Error; err != nil {
            tx.Rollback()
            return err
        }
    }

    // Commit transaction
    return tx.Commit().Error
}
```

### 6. Log Slow Queries

```go
// Configure GORM logger for slow query logging
gormLogger := logger.New(
    log.New(os.Stdout, "\r\n", log.LstdFlags),
    logger.Config{
        SlowThreshold:             200 * time.Millisecond,  // Log queries slower than 200ms
        LogLevel:                  logger.Warn,
        IgnoreRecordNotFoundError: true,
    },
)

db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
    Logger: gormLogger,
})
```

---

## Troubleshooting

### Connection Issues

#### MongoDB

**Problem**: `failed to connect to MongoDB: connection refused`

**Solution**:
```bash
# Check if MongoDB is running
docker ps | grep mongo

# Check MongoDB logs
docker logs boilerplate-mongodb

# Verify connection string
# config/config.yaml
database:
  driver: "mongodb"
  host: "localhost"  # Try "127.0.0.1" if "localhost" fails
  port: 27017
```

#### PostgreSQL

**Problem**: `failed to connect to PostgreSQL: connection refused`

**Solution**:
```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Check PostgreSQL logs
docker logs boilerplate-postgres

# Verify credentials
# config/config.yaml
database:
  driver: "postgres"
  username: "postgres"
  password: "password"  # Must match docker-compose.yml
```

### Auto Migration Failures

**Problem**: `failed to auto migrate: ERROR: relation "articles" already exists`

**Solution**:
```bash
# Drop and recreate database
docker-compose down
docker volume rm boilersplate-golang_postgres_data
docker-compose up -d postgres
```

### Slow Queries

**Problem**: Queries are slow

**Solution**:
1. **Add indexes**:
```go
type Article struct {
    Author string `gorm:"index"`  // Add index
    Status string `gorm:"index"`
}
```

2. **Use pagination**:
```go
// Always use limit/offset for large result sets
filter := article.Filter{
    Limit:  100,
    Offset: 0,
}
```

3. **Enable query logging**:
```yaml
logger:
  level: "debug"  # See SQL queries
```

### Data Inconsistency

**Problem**: Data differs between databases

**Reminder**: Each database is **independent**. Switching databases doesn't migrate data.

**Solution** (for production): Use migration tools to transfer data:

```bash
# Export from MongoDB
mongodump --db boilerplate --out ./backup

# Import to PostgreSQL (using custom script)
go run scripts/migrate-mongo-to-postgres.go
```

---

## Summary

### Key Takeaways

1. **Repository Pattern** provides database abstraction
2. **Interface (Port)** defines what operations are needed
3. **Adapters** implement the interface for specific databases
4. **Switching databases** requires only configuration changes
5. **Adding new databases** follows a consistent pattern

### Supported Databases

| Database | Driver | ORM/Driver | Auto Migration |
|----------|--------|------------|----------------|
| MongoDB | `mongodb` | Official Driver | Manual indexes |
| PostgreSQL | `postgres` | GORM | Yes |
| MySQL | `mysql` | GORM | Yes |

### Quick Reference

**Switch to MongoDB**:
```yaml
database:
  driver: "mongodb"
  port: 27017
```

**Switch to PostgreSQL**:
```yaml
database:
  driver: "postgres"
  port: 5432
  username: "postgres"
  password: "password"
```

**Switch to MySQL**:
```yaml
database:
  driver: "mysql"
  port: 3306
  username: "user"
  password: "password"
```

---

For more information:
- [README.md](/home/user/boilersplate-golang/README.md) - Main documentation
- [ARCHITECTURE_GUIDE.md](ARCHITECTURE_GUIDE.md) - Architecture details
- [WORKFLOW_TUTORIAL.md](WORKFLOW_TUTORIAL.md) - Step-by-step tutorials
