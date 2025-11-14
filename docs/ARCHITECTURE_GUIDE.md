# Hexagonal Architecture Guide

## Table of Contents

- [Introduction](#introduction)
- [What is Hexagonal Architecture?](#what-is-hexagonal-architecture)
- [Core Principles](#core-principles)
- [The Three Layers](#the-three-layers)
- [Ports and Adapters](#ports-and-adapters)
- [Dependency Rule](#dependency-rule)
- [Benefits](#benefits)
- [Real-World Implementation](#real-world-implementation)
- [Design Patterns](#design-patterns)
- [Common Mistakes](#common-mistakes)
- [Best Practices](#best-practices)

---

## Introduction

Hexagonal Architecture, also known as **Ports and Adapters**, is an architectural pattern created by Alistair Cockburn. It's designed to create loosely coupled application components that can be easily connected to their software environment through **ports** and **adapters**.

### Why "Hexagonal"?

The hexagon is just a visual metaphor. It's not about having six sides. The key idea is that your application is at the **center**, surrounded by **ports** (interfaces) and **adapters** (implementations). You could draw it as a circle, square, or any shape - the hexagon just looks nice!

```
                    ┌─────────────────────┐
                    │   HTTP Adapter      │
                    └──────────┬──────────┘
                               │
            ┌──────────────────▼───────────────────┐
            │         ╔═══════════════╗             │
            │    ┌────║  APPLICATION  ║────┐        │
            │    │    ║     CORE      ║    │        │
            │    │    ╚═══════════════╝    │        │
   ┌────────▼────┴──────────────────────────┴─────▼────────┐
   │  DB Adapter                          Message Adapter  │
   └──────────────────────────────────────────────────────┘
```

---

## What is Hexagonal Architecture?

Hexagonal Architecture is based on three key concepts:

1. **Separation of Concerns**: Separate what the application does (business logic) from how it does it (technical details)

2. **Dependency Inversion**: Business logic doesn't depend on infrastructure; infrastructure depends on business logic

3. **Ports and Adapters**:
   - **Ports** = Interfaces (the contract)
   - **Adapters** = Implementations (the concrete code)

### The Big Picture

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                  │
│  Traditional "Layered" Architecture Problems:                   │
│  ✗ UI depends on Business Logic                                 │
│  ✗ Business Logic depends on Database                           │
│  ✗ Hard to test                                                 │
│  ✗ Hard to change databases/frameworks                          │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘

                            VS

┌─────────────────────────────────────────────────────────────────┐
│                                                                  │
│  Hexagonal Architecture Benefits:                               │
│  ✓ Business Logic is isolated and independent                   │
│  ✓ Infrastructure depends on Business Logic (not vice versa)    │
│  ✓ Easy to test (mock adapters)                                 │
│  ✓ Easy to swap implementations                                 │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Core Principles

### 1. Business Logic Independence

Your business logic should NOT know about:
- Databases (MongoDB, Postgres, MySQL)
- HTTP frameworks (Gin, Echo, Gorilla)
- Message queues (Kafka, RabbitMQ)
- File systems
- External APIs

**Example from our codebase**:

```go
// ✓ GOOD - Domain entity is independent
// File: internal/domain/article/entity.go (Lines 10-19)

type Article struct {
    ID        string    `json:"id" bson:"_id" gorm:"primaryKey"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    Author    string    `json:"author"`
    Status    string    `json:"status"`
    Tags      []string  `json:"tags,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

Notice:
- It has tags for different databases (`bson`, `gorm`), but the entity itself doesn't import any database packages
- Business logic methods don't reference infrastructure:

```go
// Lines 41-45
func (a *Article) Publish() {
    a.Status = "published"
    a.UpdatedAt = time.Now()
}
```

### 2. Dependency Inversion Principle (DIP)

"High-level modules should not depend on low-level modules. Both should depend on abstractions."

```
┌─────────────────────────────────────────────────────────────┐
│  WRONG (Traditional Approach)                                │
│                                                              │
│  ┌──────────────┐                                           │
│  │   Service    │                                           │
│  │  (Business)  │                                           │
│  └──────┬───────┘                                           │
│         │                                                    │
│         │ depends on (imports)                              │
│         ▼                                                    │
│  ┌──────────────┐                                           │
│  │  PostgreSQL  │                                           │
│  │  Repository  │                                           │
│  └──────────────┘                                           │
│                                                              │
│  Problem: Can't easily switch to MongoDB!                   │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  CORRECT (Hexagonal Approach)                               │
│                                                              │
│  ┌──────────────┐         ┌────────────────┐               │
│  │   Service    │────────▶│  Repository    │               │
│  │  (Business)  │         │  Interface     │               │
│  └──────────────┘         │  (Port)        │               │
│                           └────────┬───────┘               │
│                                    │                        │
│                                    │ implements             │
│                                    ▼                        │
│                           ┌────────────────┐               │
│                           │  PostgreSQL    │               │
│                           │  Repository    │               │
│                           │  (Adapter)     │               │
│                           └────────────────┘               │
│                                                              │
│  Benefit: Service doesn't know about PostgreSQL!            │
│  Can easily add MongoDB, MySQL, Redis, etc.                 │
└─────────────────────────────────────────────────────────────┘
```

**Example from our codebase**:

```go
// Domain layer defines the interface (Port)
// File: internal/domain/article/repository.go (Lines 15-33)

type Repository interface {
    Create(ctx context.Context, article *Article) error
    GetByID(ctx context.Context, id string) (*Article, error)
    GetAll(ctx context.Context, filter Filter) ([]*Article, error)
    Update(ctx context.Context, article *Article) error
    Delete(ctx context.Context, id string) error
    Count(ctx context.Context, filter Filter) (int64, error)
}
```

```go
// Service depends on the interface, not the implementation
// File: internal/application/service/article_service.go (Lines 12-16)

type ArticleService struct {
    repo   article.Repository  // ← Interface, not concrete type!
    logger *zap.Logger
}
```

```go
// Infrastructure provides the implementation (Adapter)
// File: internal/infrastructure/persistence/mongodb/article_repository.go (Lines 14-18)

type ArticleRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}

// This implements article.Repository interface
```

### 3. Testability

Because business logic depends on interfaces, you can easily create **test doubles** (mocks, stubs, fakes).

```go
// Example: Mock repository for testing

type mockArticleRepository struct {
    articles map[string]*article.Article
}

func (m *mockArticleRepository) Create(ctx context.Context, art *article.Article) error {
    m.articles[art.ID] = art
    return nil
}

func (m *mockArticleRepository) GetByID(ctx context.Context, id string) (*article.Article, error) {
    if art, exists := m.articles[id]; exists {
        return art, nil
    }
    return nil, article.ErrNotFound
}

// Now test the service without a real database!
func TestArticleService_Create(t *testing.T) {
    mockRepo := &mockArticleRepository{
        articles: make(map[string]*article.Article),
    }

    logger, _ := zap.NewDevelopment()
    service := service.NewArticleService(mockRepo, logger)

    // Test without MongoDB, Postgres, or MySQL!
}
```

---

## The Three Layers

Hexagonal Architecture typically has three layers:

```
┌─────────────────────────────────────────────────────────────┐
│                    INFRASTRUCTURE LAYER                      │
│         (Adapters - The "How" of your application)           │
│                                                              │
│  • HTTP Handlers (Gorilla, Gin, Echo)                       │
│  • Database Repositories (MongoDB, PostgreSQL, MySQL)       │
│  • Message Queue Consumers (Kafka, RabbitMQ)                │
│  • File System Access                                        │
│  • External API Clients                                      │
│                                                              │
└───────────────────────┬──────────────────────────────────────┘
                        │ depends on ↓
┌───────────────────────▼──────────────────────────────────────┐
│                    APPLICATION LAYER                         │
│         (Use Cases - The "What" of your application)         │
│                                                              │
│  • Services (Business workflows)                             │
│  • DTOs (Data Transfer Objects)                              │
│  • Use Case orchestration                                    │
│                                                              │
└───────────────────────┬──────────────────────────────────────┘
                        │ depends on ↓
┌───────────────────────▼──────────────────────────────────────┐
│                      DOMAIN LAYER                            │
│           (Core - The "Why" of your application)             │
│                                                              │
│  • Entities (Business objects)                               │
│  • Value Objects                                             │
│  • Domain Events                                             │
│  • Repository Interfaces (Ports)                             │
│  • Business Rules                                            │
│                                                              │
│  ⚠️  NO DEPENDENCIES ON OTHER LAYERS!                        │
└─────────────────────────────────────────────────────────────┘
```

### 1. Domain Layer (Core)

**Location**: `internal/domain/`

**Responsibility**: Contains pure business logic

**What belongs here**:
- Entities with business behavior
- Value objects
- Domain events
- Repository interfaces (ports)
- Domain-specific errors
- Business validation rules

**What DOESN'T belong here**:
- HTTP handlers
- Database code
- JSON serialization/deserialization
- External API calls
- Framework-specific code

**Example**:

```go
// File: internal/domain/article/entity.go

package article

import (
    "time"
    "github.com/google/uuid"
)

// Entity - represents a business concept
type Article struct {
    ID        string
    Title     string
    Content   string
    Author    string
    Status    string
    Tags      []string
    CreatedAt time.Time
    UpdatedAt time.Time
}

// Business logic - what can an article do?
func (a *Article) Publish() {
    a.Status = "published"
    a.UpdatedAt = time.Now()
}

func (a *Article) Archive() {
    a.Status = "archived"
    a.UpdatedAt = time.Now()
}

func (a *Article) IsPublished() bool {
    return a.Status == "published"
}

// Domain validation
func (a *Article) Validate() error {
    if a.Title == "" {
        return ErrEmptyTitle
    }
    if len(a.Title) < 3 {
        return ErrTitleTooShort
    }
    return nil
}
```

### 2. Application Layer (Use Cases)

**Location**: `internal/application/`

**Responsibility**: Orchestrates domain objects to implement use cases

**What belongs here**:
- Service layer (use case implementations)
- DTOs (request/response objects)
- Application-specific validation
- Transaction management
- Workflow coordination

**What DOESN'T belong here**:
- Business rules (those go in domain)
- Database queries (those go in infrastructure)
- HTTP headers/status codes
- Framework-specific code

**Example**:

```go
// File: internal/application/service/article_service.go (Lines 12-44)

package service

import (
    "context"
    "github.com/bankzxcv/streamproject/internal/domain/article"
    "github.com/bankzxcv/streamproject/internal/application/dto"
    "go.uber.org/zap"
)

type ArticleService struct {
    repo   article.Repository  // Port (interface)
    logger *zap.Logger
}

// Use case: Create an article
func (s *ArticleService) Create(ctx context.Context, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
    s.logger.Info("Creating article", zap.String("title", req.Title))

    // 1. Create domain entity (using domain layer)
    art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)
    if req.Tags != nil {
        art.Tags = req.Tags
    }

    // 2. Validate (domain rules)
    if err := art.Validate(); err != nil {
        return nil, err
    }

    // 3. Persist (using port)
    if err := s.repo.Create(ctx, art); err != nil {
        s.logger.Error("Failed to create article", zap.Error(err))
        return nil, err
    }

    // 4. Return DTO
    return s.toResponse(art), nil
}
```

### 3. Infrastructure Layer (Adapters)

**Location**: `internal/infrastructure/`

**Responsibility**: Implements the ports with concrete technologies

**What belongs here**:
- HTTP handlers (REST, GraphQL, gRPC)
- Database repositories
- Message queue publishers/consumers
- File system access
- External API clients
- Configuration loading
- Logging setup

**Example - HTTP Adapter**:

```go
// File: internal/infrastructure/http/handler/article_handler.go

package handler

import (
    "net/http"
    "github.com/bankzxcv/streamproject/internal/application/service"
    "github.com/bankzxcv/streamproject/internal/application/dto"
)

type ArticleHandler struct {
    service   *service.ArticleService
    validator *validator.Validator
    logger    *zap.Logger
}

// HTTP adapter - converts HTTP to service calls
func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateArticleRequest

    // 1. Parse HTTP request
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    // 2. Validate
    if err := h.validator.Struct(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // 3. Call service (application layer)
    article, err := h.service.Create(r.Context(), &req)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // 4. Return HTTP response
    w.Header().Set("Content-Type", "application/json")
    w.WriteStatus(http.StatusCreated)
    json.NewEncoder(w).Encode(article)
}
```

**Example - Database Adapter**:

```go
// File: internal/infrastructure/persistence/mongodb/article_repository.go

package mongodb

import (
    "context"
    "github.com/bankzxcv/streamproject/internal/domain/article"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

// This implements article.Repository (the port)
type ArticleRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}

// Implementation of the Create method from the port
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    _, err := r.collection.InsertOne(ctx, art)
    if err != nil {
        if mongo.IsDuplicateKeyError(err) {
            return article.ErrAlreadyExists
        }
        return err
    }
    return nil
}

// Other methods implementing the Repository interface...
```

---

## Ports and Adapters

### What are Ports?

**Ports** are interfaces defined by the domain/application layer. They define **what** the application needs, not **how** it's implemented.

```
Port = Interface = Contract = Specification
```

**Example ports in our codebase**:

```go
// File: internal/domain/article/repository.go (Lines 15-33)

// This is a PORT (interface)
type Repository interface {
    Create(ctx context.Context, article *Article) error
    GetByID(ctx context.Context, id string) (*Article, error)
    GetAll(ctx context.Context, filter Filter) ([]*Article, error)
    Update(ctx context.Context, article *Article) error
    Delete(ctx context.Context, id string) error
    Count(ctx context.Context, filter Filter) (int64, error)
}
```

### What are Adapters?

**Adapters** are concrete implementations of ports. They **adapt** external technologies to work with your application.

```
Adapter = Implementation = Concrete Class = Technology-Specific Code
```

**Example adapters in our codebase**:

1. **MongoDB Adapter**:
```go
// File: internal/infrastructure/persistence/mongodb/article_repository.go
type ArticleRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}
// Implements article.Repository using MongoDB
```

2. **PostgreSQL Adapter**:
```go
// File: internal/infrastructure/persistence/postgres/article_repository.go
type ArticleRepository struct {
    db     *gorm.DB
    logger *zap.Logger
}
// Implements article.Repository using PostgreSQL
```

3. **MySQL Adapter**:
```go
// File: internal/infrastructure/persistence/mysql/article_repository.go
type ArticleRepository struct {
    db     *gorm.DB
    logger *zap.Logger
}
// Implements article.Repository using MySQL
```

All three adapters implement the **same port** (`article.Repository`), so the application layer doesn't care which one you use!

### Types of Ports

#### 1. Primary/Driving Ports (Input Ports)

These **drive** the application (e.g., HTTP requests, CLI commands).

```
User/System → Adapter → Port → Application
```

**Example**: HTTP Handler

```go
// The application expects something that can handle HTTP
// (but doesn't care if it's Gorilla, Gin, or Echo)

type HTTPHandler interface {
    Create(w http.ResponseWriter, r *http.Request)
    Update(w http.ResponseWriter, r *http.Request)
    // ...
}
```

#### 2. Secondary/Driven Ports (Output Ports)

These are **driven** by the application (e.g., database, message queue).

```
Application → Port → Adapter → External System
```

**Example**: Repository (database access)

```go
// The application needs to save articles
// (but doesn't care if it's MongoDB, Postgres, or MySQL)

type Repository interface {
    Create(ctx context.Context, article *Article) error
    GetByID(ctx context.Context, id string) (*Article, error)
}
```

---

## Dependency Rule

The **Dependency Rule** is the most important rule in hexagonal architecture:

```
RULE: Dependencies ALWAYS point INWARD
      (toward the domain)

┌─────────────────────────────────────────────────────────────┐
│  Infrastructure Layer                                        │
│  ────────────────────────────────────────────────────────▶  │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           │ depends on
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Application Layer                                           │
│  ────────────────────────────────────────────────────────▶  │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           │ depends on
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Domain Layer                                                │
│  ⚠️  DEPENDS ON NOTHING!                                     │
└─────────────────────────────────────────────────────────────┘
```

### What This Means in Practice

#### ✓ CORRECT Dependencies

```go
// Infrastructure depends on Application
package handler

import (
    "github.com/bankzxcv/streamproject/internal/application/service"  // ✓
)
```

```go
// Application depends on Domain
package service

import (
    "github.com/bankzxcv/streamproject/internal/domain/article"  // ✓
)
```

#### ✗ WRONG Dependencies

```go
// Domain depends on Infrastructure - WRONG!
package article

import (
    "go.mongodb.org/mongo-driver/mongo"  // ✗ NO!
    "gorm.io/gorm"                        // ✗ NO!
)
```

```go
// Domain depends on Application - WRONG!
package article

import (
    "github.com/bankzxcv/streamproject/internal/application/dto"  // ✗ NO!
)
```

### How to Verify Dependencies

Use Go's `go mod graph` or tools like `goda`:

```bash
# Check what domain layer depends on
go list -f '{{.ImportPath}}: {{join .Imports ", "}}' ./internal/domain/article

# Should NOT import anything from:
# - internal/infrastructure/*
# - internal/application/*
# - Any database drivers
# - Any HTTP frameworks
```

---

## Benefits

### 1. Technology Independence

Switch technologies without touching business logic.

**Example**: In our codebase, switching from MongoDB to PostgreSQL:

```yaml
# Change one line in config.yaml
database:
  driver: "postgres"  # was "mongodb"
```

That's it! No code changes needed.

### 2. Testability

Test business logic without infrastructure.

```go
// Mock the port
type mockRepo struct {
    articles map[string]*article.Article
}

func (m *mockRepo) Create(ctx context.Context, art *article.Article) error {
    m.articles[art.ID] = art
    return nil
}

// Test service with mock - no real database needed!
service := service.NewArticleService(mockRepo, logger)
```

### 3. Maintainability

Changes in one layer don't affect others.

```
Change MongoDB query → Only affects MongoDB adapter
Change HTTP framework → Only affects HTTP adapter
Change business rule → Only affects domain layer
```

### 4. Parallel Development

Teams can work independently:

- **Team A**: Works on domain/application layers
- **Team B**: Works on HTTP adapter
- **Team C**: Works on database adapter

They only need to agree on the **interface** (port).

### 5. Framework Independence

Your business logic doesn't depend on frameworks:

```go
// NO framework-specific code in domain!
func (a *Article) Publish() {
    a.Status = "published"
    a.UpdatedAt = time.Now()
}

// This works with ANY framework:
// - Gorilla Mux
// - Gin
// - Echo
// - chi
// - etc.
```

---

## Real-World Implementation

Let's trace a complete request through our architecture:

### Request Flow: Create an Article

```
Step 1: HTTP Request
────────────────────
POST /api/v1/articles
{
  "title": "Learning Go",
  "content": "Go is awesome!",
  "author": "john@example.com",
  "status": "draft"
}

Step 2: Router matches route
────────────────────
File: internal/infrastructure/http/router.go (Line 34)

api.HandleFunc("/articles", cfg.ArticleHandler.Create).Methods("POST")

Step 3: Middleware executes
────────────────────
File: internal/infrastructure/http/router.go (Lines 23-25)

1. Recovery middleware (catches panics)
2. Logger middleware (logs request)
3. CORS middleware

Step 4: Handler receives request
────────────────────
File: internal/infrastructure/http/handler/article_handler.go

func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Parse JSON
    var req dto.CreateArticleRequest
    json.NewDecoder(r.Body).Decode(&req)

    // Validate
    h.validator.Struct(&req)

    // Call service layer
    article, err := h.service.Create(r.Context(), &req)

    // Return HTTP response
    json.NewEncoder(w).Encode(article)
}

Step 5: Service orchestrates use case
────────────────────
File: internal/application/service/article_service.go (Lines 26-44)

func (s *ArticleService) Create(ctx, req) {
    // Create domain entity
    art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)

    // Apply business rules
    art.Validate()

    // Persist using port
    s.repo.Create(ctx, art)

    // Return DTO
    return s.toResponse(art)
}

Step 6: Repository adapter saves to database
────────────────────
File: internal/infrastructure/persistence/mongodb/article_repository.go
OR
File: internal/infrastructure/persistence/postgres/article_repository.go
OR
File: internal/infrastructure/persistence/mysql/article_repository.go

func (r *ArticleRepository) Create(ctx, art) {
    // MongoDB version:
    r.collection.InsertOne(ctx, art)

    // PostgreSQL/MySQL version:
    r.db.Create(art)
}

Step 7: Response bubbles back up
────────────────────
Service → Handler → HTTP Response

{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Learning Go",
  "content": "Go is awesome!",
  "author": "john@example.com",
  "status": "draft",
  "created_at": "2025-11-14T10:30:00Z"
}
```

---

## Design Patterns

Hexagonal Architecture works well with several design patterns:

### 1. Repository Pattern

**Purpose**: Abstracts data access

**Implementation**: The port/adapter for databases

```go
// Port (interface)
type Repository interface {
    Create(ctx context.Context, article *Article) error
    GetByID(ctx context.Context, id string) (*Article, error)
}

// Adapter (implementation)
type MongoRepository struct { /* ... */ }
type PostgresRepository struct { /* ... */ }
```

### 2. Dependency Injection

**Purpose**: Provide dependencies from outside

**Implementation**: In `main.go` (Lines 53-77)

```go
// Create dependencies
articleRepo := mongodb.NewArticleRepository(client, log)
articleService := service.NewArticleService(articleRepo, log)
articleHandler := handler.NewArticleHandler(articleService, valid, log)

// Inject into router
router := httpServer.NewRouter(httpServer.RouterConfig{
    ArticleHandler: articleHandler,
    Logger:         log,
})
```

### 3. Factory Pattern

**Purpose**: Create objects without specifying exact class

**Implementation**: Database initialization (Lines 58-67)

```go
switch cfg.Database.Driver {
case "mongodb":
    cleanup = initMongoDB(cfg, log, &articleRepo, &itemRepo)
case "postgres":
    cleanup = initPostgreSQL(cfg, log, &articleRepo, &itemRepo)
case "mysql":
    cleanup = initMySQL(cfg, log, &articleRepo, &itemRepo)
}
```

### 4. Adapter Pattern

**Purpose**: Convert one interface to another

**Implementation**: Each database adapter

```go
// MongoDB adapter adapts MongoDB driver to Repository interface
type ArticleRepository struct {
    collection *mongo.Collection
}

func (r *ArticleRepository) Create(ctx, art) error {
    // Adapts MongoDB's InsertOne to our Create method
    _, err := r.collection.InsertOne(ctx, art)
    return err
}
```

---

## Common Mistakes

### Mistake 1: Leaking Infrastructure into Domain

```go
// ✗ WRONG
package article

import "go.mongodb.org/mongo-driver/bson"

type Article struct {
    ID bson.ObjectId  // ✗ MongoDB-specific type!
}
```

```go
// ✓ CORRECT
package article

type Article struct {
    ID string  // ✓ Generic type
}
```

### Mistake 2: Putting Business Logic in Infrastructure

```go
// ✗ WRONG - business logic in handler
func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
    // ... parse request ...

    // ✗ Business logic here!
    if article.Title == "" || len(article.Title) < 3 {
        return errors.New("Title too short")
    }

    h.service.Create(article)
}
```

```go
// ✓ CORRECT - business logic in domain
package article

func (a *Article) Validate() error {
    if a.Title == "" || len(a.Title) < 3 {
        return ErrTitleTooShort
    }
    return nil
}
```

### Mistake 3: Using DTOs in Domain

```go
// ✗ WRONG
package article

import "github.com/yourapp/internal/application/dto"

func (a *Article) UpdateFromDTO(dto *dto.UpdateArticleRequest) {
    // ✗ Domain depends on application layer!
}
```

```go
// ✓ CORRECT
package article

func (a *Article) Update(title, content, author string) {
    // ✓ Domain uses primitives
    if title != "" {
        a.Title = title
    }
    if content != "" {
        a.Content = content
    }
}
```

### Mistake 4: Fat Service Layer

```go
// ✗ WRONG - too much logic in service
func (s *ArticleService) Create(ctx, req) error {
    // ✗ All business logic here!
    if req.Title == "" {
        return errors.New("title required")
    }
    if len(req.Title) < 3 {
        return errors.New("title too short")
    }
    if !strings.Contains(req.Author, "@") {
        return errors.New("invalid email")
    }

    art := &article.Article{
        Title: req.Title,
        // ...
    }

    return s.repo.Create(ctx, art)
}
```

```go
// ✓ CORRECT - delegate to domain
func (s *ArticleService) Create(ctx, req) error {
    // Create entity (domain)
    art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)

    // Validate (domain)
    if err := art.Validate(); err != nil {
        return err
    }

    // Persist
    return s.repo.Create(ctx, art)
}
```

---

## Best Practices

### 1. Keep Domain Pure

```go
// Domain should have NO external dependencies
// Check imports - should only be standard library + domain types

package article

import (
    "time"          // ✓ OK
    "github.com/google/uuid"  // ✓ OK for IDs
)
```

### 2. Use Interfaces for Ports

```go
// Always define ports as interfaces
type Repository interface {
    Create(ctx context.Context, article *Article) error
    // ...
}

// Never use concrete types
type Repository struct {  // ✗ WRONG
    db *gorm.DB
}
```

### 3. Name Things Clearly

```go
// Port names end with interface behavior
type Repository interface { }
type Notifier interface { }
type Cache interface { }

// Adapter names describe implementation
type MongoRepository struct { }
type EmailNotifier struct { }
type RedisCache struct { }
```

### 4. One Port, Multiple Adapters

```go
// One port:
type Repository interface { /* ... */ }

// Multiple adapters:
type MongoRepository struct { }     // Adapter 1
type PostgresRepository struct { }   // Adapter 2
type MySQLRepository struct { }      // Adapter 3
type InMemoryRepository struct { }   // Adapter 4 (for tests!)
```

### 5. Keep Adapters Thin

```go
// Adapters should just translate, not contain business logic

func (r *MongoRepository) Create(ctx, art) error {
    // ✓ GOOD - just translation
    _, err := r.collection.InsertOne(ctx, art)
    return err
}

func (r *MongoRepository) Create(ctx, art) error {
    // ✗ BAD - business logic in adapter
    if art.Title == "" {
        return errors.New("title required")
    }
    _, err := r.collection.InsertOne(ctx, art)
    return err
}
```

### 6. Use Dependency Injection

```go
// Inject dependencies, don't create them inside

// ✓ GOOD
type ArticleService struct {
    repo article.Repository  // Injected
}

func NewArticleService(repo article.Repository) *ArticleService {
    return &ArticleService{repo: repo}
}

// ✗ BAD
type ArticleService struct {
    repo *MongoRepository
}

func NewArticleService() *ArticleService {
    client := mongo.Connect(...)  // ✗ Creating dependency inside!
    return &ArticleService{
        repo: &MongoRepository{client: client},
    }
}
```

### 7. Test Each Layer Independently

```go
// Domain layer tests - no mocks needed
func TestArticle_Publish(t *testing.T) {
    art := article.NewArticle("Title", "Content", "author@email.com", "draft")
    art.Publish()
    assert.Equal(t, "published", art.Status)
}

// Application layer tests - mock the port
func TestArticleService_Create(t *testing.T) {
    mockRepo := &MockRepository{}
    service := service.NewArticleService(mockRepo, logger)
    // Test without real database
}

// Infrastructure layer tests - test adapter with real tech
func TestMongoRepository_Create(t *testing.T) {
    client := setupTestMongoDB(t)
    repo := mongodb.NewArticleRepository(client, logger)
    // Test with real MongoDB
}
```

---

## Summary

Hexagonal Architecture provides:

✅ **Separation of Concerns** - Each layer has a clear responsibility
✅ **Testability** - Easy to test without infrastructure
✅ **Flexibility** - Easy to swap implementations
✅ **Maintainability** - Changes are isolated
✅ **Technology Independence** - Business logic is framework-agnostic

Key Concepts:
- **Ports** = Interfaces (the contract)
- **Adapters** = Implementations (the concrete code)
- **Dependency Rule** = Always point inward (toward domain)
- **Layers** = Domain → Application → Infrastructure

Remember: The hexagon shape is just a metaphor. What matters is:
1. Business logic is isolated in the center
2. Everything else depends on it (not vice versa)
3. External systems connect through adapters

---

For more examples and tutorials, see:
- [README.md](/home/user/boilersplate-golang/README.md) - Main documentation
- [DATABASE_GUIDE.md](DATABASE_GUIDE.md) - Database implementation details
- [WORKFLOW_TUTORIAL.md](WORKFLOW_TUTORIAL.md) - Step-by-step tutorials
