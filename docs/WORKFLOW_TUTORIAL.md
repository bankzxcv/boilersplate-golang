# Workflow Tutorials

## Table of Contents

- [Introduction](#introduction)
- [Tutorial 1: Understanding Request Flow](#tutorial-1-understanding-request-flow)
- [Tutorial 2: Adding a New Entity](#tutorial-2-adding-a-new-entity)
- [Tutorial 3: Adding a New Endpoint](#tutorial-3-adding-a-new-endpoint)
- [Tutorial 4: Switching Databases](#tutorial-4-switching-databases)
- [Tutorial 5: Adding Custom Validation](#tutorial-5-adding-custom-validation)
- [Tutorial 6: Implementing Search](#tutorial-6-implementing-search)
- [Tutorial 7: Adding Pagination](#tutorial-7-adding-pagination)

---

## Introduction

This guide provides **step-by-step tutorials** for common development tasks. Each tutorial includes:
- 📝 Step numbers
- 📁 Exact file paths
- 📍 Line number references
- 💻 Complete code examples
- 📊 Visual diagrams

Follow along to learn how to work with this hexagonal architecture!

---

## Tutorial 1: Understanding Request Flow

### Goal
Trace a complete HTTP request through all layers of the application.

### Scenario
User makes a GET request to retrieve an article by ID: `GET /api/v1/articles/123`

### Step 1: HTTP Request Arrives

The request first hits the server at `http://localhost:8080/api/v1/articles/123`

### Step 2: Router Matches Route

**File**: `internal/infrastructure/http/router.go` (Line 36)

```go
api.HandleFunc("/articles/{id}", cfg.ArticleHandler.GetByID).Methods("GET")
```

The router matches the URL pattern and forwards to `ArticleHandler.GetByID`.

### Step 3: Middleware Executes

**File**: `internal/infrastructure/http/router.go` (Lines 23-25)

```go
r.Use(middleware.Recovery(cfg.Logger))   // Step 3a: Panic recovery
r.Use(middleware.Logger(cfg.Logger))     // Step 3b: Request logging
r.Use(middleware.CORS())                 // Step 3c: CORS headers
```

**What happens**:
1. Recovery middleware wraps everything to catch panics
2. Logger middleware logs the incoming request
3. CORS middleware adds necessary headers

**Logs you'll see**:
```
INFO    HTTP Request    {"method": "GET", "path": "/api/v1/articles/123", "remote_addr": "127.0.0.1"}
```

### Step 4: Handler Processes Request

**File**: `internal/infrastructure/http/handler/article_handler.go`

Since this file might have a simplified implementation, here's what a complete `GetByID` would look like:

```go
func (h *ArticleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    // Step 4a: Extract ID from URL
    vars := mux.Vars(r)
    id := vars["id"]  // id = "123"

    if id == "" {
        response.Error(w, http.StatusBadRequest, errors.New("Article ID is required"))
        return
    }

    // Step 4b: Call service layer
    article, err := h.service.GetByID(r.Context(), id)
    if err != nil {
        if err == article.ErrNotFound {
            response.Error(w, http.StatusNotFound, err)
            return
        }
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    // Step 4c: Return HTTP response
    response.Success(w, http.StatusOK, article)
}
```

**What happens**:
- Extract article ID from URL path (`"123"`)
- Call service layer to get article
- Handle errors appropriately (404 vs 500)
- Return JSON response

### Step 5: Service Orchestrates Use Case

**File**: `internal/application/service/article_service.go` (Lines 46-60)

```go
func (s *ArticleService) GetByID(ctx context.Context, id string) (*dto.ArticleResponse, error) {
    s.logger.Info("Getting article", zap.String("id", id))

    // Step 5a: Call repository (through interface)
    art, err := s.repo.GetByID(ctx, id)
    if err != nil {
        if err == article.ErrNotFound {
            return nil, err
        }
        s.logger.Error("Failed to get article", zap.Error(err))
        return nil, fmt.Errorf("failed to get article: %w", err)
    }

    // Step 5b: Convert to DTO and return
    return s.toResponse(art), nil
}
```

**What happens**:
- Log the operation
- Call repository to fetch from database
- Handle domain errors (e.g., `ErrNotFound`)
- Convert domain entity to DTO (Data Transfer Object)

### Step 6: Repository Fetches from Database

**Depending on configured database**, one of these is used:

#### If using MongoDB:

**File**: `internal/infrastructure/persistence/mongodb/article_repository.go` (Lines 40-51)

```go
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
```

#### If using PostgreSQL:

**File**: `internal/infrastructure/persistence/postgres/article_repository.go` (Lines 37-47)

```go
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
```

**What happens**:
- Execute database query
- If not found, return domain error `ErrNotFound`
- If found, decode into domain entity
- Return entity to service layer

### Step 7: Response Bubbles Back Up

```
Database → Repository → Service → Handler → HTTP Response
```

**Service** returns DTO to handler:

```go
// internal/application/service/article_service.go (Lines 161-172)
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
```

**Handler** sends HTTP response:

```json
{
  "id": "123",
  "title": "Learning Hexagonal Architecture",
  "content": "Hexagonal architecture is...",
  "author": "john.doe@example.com",
  "status": "published",
  "tags": ["golang", "architecture"],
  "created_at": "2025-11-14T10:30:00Z",
  "updated_at": "2025-11-14T10:30:00Z"
}
```

### Complete Flow Diagram

```
┌──────────┐
│  Client  │ GET /api/v1/articles/123
└────┬─────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ Router (router.go:36)                        │
│ Matches route pattern                        │
└────┬────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ Middleware Chain (router.go:23-25)          │
│ 1. Recovery                                  │
│ 2. Logger → "INFO HTTP Request GET /..."    │
│ 3. CORS                                      │
└────┬────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ ArticleHandler.GetByID                       │
│ (article_handler.go)                         │
│                                              │
│ vars := mux.Vars(r)                          │
│ id := vars["id"]  // "123"                   │
└────┬────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ ArticleService.GetByID                       │
│ (article_service.go:46-60)                   │
│                                              │
│ s.logger.Info("Getting article", id)        │
│ art, err := s.repo.GetByID(ctx, id)          │
└────┬────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ ArticleRepository.GetByID                    │
│ (mongodb/postgres/mysql)                     │
│                                              │
│ MongoDB: collection.FindOne(...)            │
│ PostgreSQL: db.First(&art, "id = ?", id)    │
└────┬────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────┐
│ Database                                     │
│ Returns article data                         │
└────┬────────────────────────────────────────┘
     │
     │ Response bubbles back up
     ▼
┌──────────┐
│  Client  │ Receives JSON response
└──────────┘
```

### Exercise

Try it yourself!

1. **Start the application**:
```bash
make run-mongodb
```

2. **Create an article**:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Article",
    "content": "This is a test article to understand request flow.",
    "author": "student@example.com",
    "status": "published"
  }'
```

Save the returned `id`.

3. **Get the article**:
```bash
curl http://localhost:8080/api/v1/articles/{id}
```

4. **Watch the logs** in your terminal to see the request flow!

---

## Tutorial 2: Adding a New Entity

### Goal
Add a "Comment" entity that belongs to articles.

### Step 1: Create Domain Entity

Create directory:
```bash
mkdir -p internal/domain/comment
```

**File**: `internal/domain/comment/entity.go`

```go
package comment

import (
    "time"
    "github.com/google/uuid"
)

// Comment represents a comment on an article
type Comment struct {
    ID        string    `json:"id" bson:"_id" gorm:"primaryKey"`
    ArticleID string    `json:"article_id" bson:"article_id" gorm:"type:varchar(36);not null;index"`
    Author    string    `json:"author" bson:"author" gorm:"type:varchar(100);not null"`
    Content   string    `json:"content" bson:"content" gorm:"type:text;not null"`
    CreatedAt time.Time `json:"created_at" bson:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" bson:"updated_at" gorm:"autoUpdateTime"`
}

// NewComment creates a new comment
func NewComment(articleID, author, content string) *Comment {
    now := time.Now()
    return &Comment{
        ID:        uuid.New().String(),
        ArticleID: articleID,
        Author:    author,
        Content:   content,
        CreatedAt: now,
        UpdatedAt: now,
    }
}

// Validate checks if comment is valid
func (c *Comment) Validate() error {
    if c.ArticleID == "" {
        return ErrMissingArticleID
    }
    if c.Author == "" {
        return ErrMissingAuthor
    }
    if c.Content == "" || len(c.Content) < 3 {
        return ErrContentTooShort
    }
    return nil
}

// TableName returns the table name for GORM
func (Comment) TableName() string {
    return "comments"
}
```

### Step 2: Create Domain Errors

**File**: `internal/domain/comment/errors.go`

```go
package comment

import "errors"

var (
    ErrNotFound         = errors.New("comment not found")
    ErrAlreadyExists    = errors.New("comment already exists")
    ErrMissingArticleID = errors.New("article ID is required")
    ErrMissingAuthor    = errors.New("author is required")
    ErrContentTooShort  = errors.New("content must be at least 3 characters")
)
```

### Step 3: Define Repository Interface (Port)

**File**: `internal/domain/comment/repository.go`

```go
package comment

import "context"

// Filter represents filtering options for comments
type Filter struct {
    ArticleID string
    Author    string
    Limit     int
    Offset    int
}

// Repository defines the interface for comment persistence
type Repository interface {
    Create(ctx context.Context, comment *Comment) error
    GetByID(ctx context.Context, id string) (*Comment, error)
    GetAll(ctx context.Context, filter Filter) ([]*Comment, error)
    GetByArticleID(ctx context.Context, articleID string) ([]*Comment, error)
    Update(ctx context.Context, comment *Comment) error
    Delete(ctx context.Context, id string) error
    Count(ctx context.Context, filter Filter) (int64, error)
}
```

### Step 4: Create DTOs

**File**: `internal/application/dto/comment_dto.go`

```go
package dto

// CreateCommentRequest represents the request to create a comment
type CreateCommentRequest struct {
    ArticleID string `json:"article_id" validate:"required"`
    Author    string `json:"author" validate:"required,min=2,max=100"`
    Content   string `json:"content" validate:"required,min=3,max=1000"`
}

// UpdateCommentRequest represents the request to update a comment
type UpdateCommentRequest struct {
    Content string `json:"content" validate:"omitempty,min=3,max=1000"`
}

// CommentResponse represents the response for a comment
type CommentResponse struct {
    ID        string `json:"id"`
    ArticleID string `json:"article_id"`
    Author    string `json:"author"`
    Content   string `json:"content"`
    CreatedAt string `json:"created_at"`
    UpdatedAt string `json:"updated_at"`
}

// CommentListResponse represents a list of comments
type CommentListResponse struct {
    Comments []*CommentResponse `json:"comments"`
    Total    int64              `json:"total"`
    Limit    int                `json:"limit"`
    Offset   int                `json:"offset"`
}
```

### Step 5: Create Service

**File**: `internal/application/service/comment_service.go`

```go
package service

import (
    "context"
    "fmt"

    "github.com/bankzxcv/streamproject/internal/application/dto"
    "github.com/bankzxcv/streamproject/internal/domain/comment"
    "go.uber.org/zap"
)

type CommentService struct {
    repo   comment.Repository
    logger *zap.Logger
}

func NewCommentService(repo comment.Repository, logger *zap.Logger) *CommentService {
    return &CommentService{
        repo:   repo,
        logger: logger,
    }
}

func (s *CommentService) Create(ctx context.Context, req *dto.CreateCommentRequest) (*dto.CommentResponse, error) {
    s.logger.Info("Creating comment", zap.String("article_id", req.ArticleID))

    // Create domain entity
    comm := comment.NewComment(req.ArticleID, req.Author, req.Content)

    // Validate
    if err := comm.Validate(); err != nil {
        return nil, err
    }

    // Persist
    if err := s.repo.Create(ctx, comm); err != nil {
        s.logger.Error("Failed to create comment", zap.Error(err))
        return nil, fmt.Errorf("failed to create comment: %w", err)
    }

    s.logger.Info("Comment created successfully", zap.String("id", comm.ID))
    return s.toResponse(comm), nil
}

func (s *CommentService) GetByArticleID(ctx context.Context, articleID string) ([]*dto.CommentResponse, error) {
    comments, err := s.repo.GetByArticleID(ctx, articleID)
    if err != nil {
        return nil, err
    }

    responses := make([]*dto.CommentResponse, len(comments))
    for i, comm := range comments {
        responses[i] = s.toResponse(comm)
    }

    return responses, nil
}

func (s *CommentService) toResponse(comm *comment.Comment) *dto.CommentResponse {
    return &dto.CommentResponse{
        ID:        comm.ID,
        ArticleID: comm.ArticleID,
        Author:    comm.Author,
        Content:   comm.Content,
        CreatedAt: comm.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
        UpdatedAt: comm.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
    }
}
```

### Step 6: Implement Repository (MongoDB Example)

**File**: `internal/infrastructure/persistence/mongodb/comment_repository.go`

```go
package mongodb

import (
    "context"
    "fmt"

    "github.com/bankzxcv/streamproject/internal/domain/comment"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.uber.org/zap"
)

type CommentRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}

func NewCommentRepository(client *Client, logger *zap.Logger) *CommentRepository {
    return &CommentRepository{
        collection: client.GetCollection("comments"),
        logger:     logger,
    }
}

func (r *CommentRepository) Create(ctx context.Context, comm *comment.Comment) error {
    _, err := r.collection.InsertOne(ctx, comm)
    if err != nil {
        if mongo.IsDuplicateKeyError(err) {
            return comment.ErrAlreadyExists
        }
        return fmt.Errorf("failed to insert comment: %w", err)
    }
    return nil
}

func (r *CommentRepository) GetByArticleID(ctx context.Context, articleID string) ([]*comment.Comment, error) {
    cursor, err := r.collection.Find(ctx, bson.M{"article_id": articleID})
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)

    var comments []*comment.Comment
    if err := cursor.All(ctx, &comments); err != nil {
        return nil, err
    }

    return comments, nil
}

// ... implement other methods (GetByID, GetAll, Update, Delete, Count)
```

### Step 7: Create HTTP Handler

**File**: `internal/infrastructure/http/handler/comment_handler.go`

```go
package handler

import (
    "net/http"

    "github.com/bankzxcv/streamproject/internal/application/dto"
    "github.com/bankzxcv/streamproject/internal/application/service"
    "github.com/bankzxcv/streamproject/internal/pkg/response"
    "github.com/bankzxcv/streamproject/internal/pkg/validator"
    "github.com/gorilla/mux"
    "go.uber.org/zap"
)

type CommentHandler struct {
    service   *service.CommentService
    validator *validator.Validator
    logger    *zap.Logger
}

func NewCommentHandler(service *service.CommentService, validator *validator.Validator, logger *zap.Logger) *CommentHandler {
    return &CommentHandler{
        service:   service,
        validator: validator,
        logger:    logger,
    }
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateCommentRequest

    if err := h.validator.ValidateRequest(r, &req); err != nil {
        response.Error(w, http.StatusBadRequest, err)
        return
    }

    comment, err := h.service.Create(r.Context(), &req)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusCreated, comment)
}

func (h *CommentHandler) GetByArticleID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    articleID := vars["article_id"]

    comments, err := h.service.GetByArticleID(r.Context(), articleID)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusOK, comments)
}
```

### Step 8: Wire Everything in main.go

**File**: `cmd/api/main.go`

Add to imports:
```go
import (
    // ... existing imports ...
    "github.com/bankzxcv/streamproject/internal/domain/comment"
    mongoComment "github.com/bankzxcv/streamproject/internal/infrastructure/persistence/mongodb"
)
```

Modify `initMongoDB` function:
```go
func initMongoDB(cfg *config.Config, log *zap.Logger, articleRepo *article.Repository, itemRepo *item.Repository, commentRepo *comment.Repository) func() {
    dsn := cfg.GetDatabaseDSN()
    client, err := mongodb.NewClient(dsn, cfg.Database.Database, log)
    if err != nil {
        log.Fatal("Failed to connect to MongoDB", zap.Error(err))
    }

    *articleRepo = mongodb.NewArticleRepository(client, log)
    *itemRepo = mongodb.NewItemRepository(client, log)
    *commentRepo = mongodb.NewCommentRepository(client, log)  // Add this

    return func() {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()
        if err := client.Close(ctx); err != nil {
            log.Error("Failed to close MongoDB connection", zap.Error(err))
        }
    }
}
```

In `main` function:
```go
// Initialize database and repositories
var articleRepo article.Repository
var itemRepo item.Repository
var commentRepo comment.Repository  // Add this
var cleanup func()

switch cfg.Database.Driver {
case "mongodb":
    cleanup = initMongoDB(cfg, log, &articleRepo, &itemRepo, &commentRepo)
// ... other cases ...
}

// Initialize services
articleService := service.NewArticleService(articleRepo, log)
itemService := service.NewItemService(itemRepo, log)
commentService := service.NewCommentService(commentRepo, log)  // Add this

// Initialize handlers
healthHandler := handler.NewHealthHandler()
articleHandler := handler.NewArticleHandler(articleService, valid, log)
itemHandler := handler.NewItemHandler(itemService, valid, log)
commentHandler := handler.NewCommentHandler(commentService, valid, log)  // Add this

// Create router
router := httpServer.NewRouter(httpServer.RouterConfig{
    HealthHandler:  healthHandler,
    ArticleHandler: articleHandler,
    ItemHandler:    itemHandler,
    CommentHandler: commentHandler,  // Add this
    Logger:         log,
})
```

### Step 9: Add Routes

**File**: `internal/infrastructure/http/router.go`

Add to `RouterConfig`:
```go
type RouterConfig struct {
    HealthHandler  *handler.HealthHandler
    ArticleHandler *handler.ArticleHandler
    ItemHandler    *handler.ItemHandler
    CommentHandler *handler.CommentHandler  // Add this
    Logger         *zap.Logger
}
```

Add routes:
```go
// Comment routes
api.HandleFunc("/comments", cfg.CommentHandler.Create).Methods("POST")
api.HandleFunc("/articles/{article_id}/comments", cfg.CommentHandler.GetByArticleID).Methods("GET")
```

### Step 10: Test It!

1. **Create an article**:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Article",
    "content": "Article content",
    "author": "john@example.com",
    "status": "published"
  }'
```

Save the `article_id`.

2. **Create a comment**:
```bash
curl -X POST http://localhost:8080/api/v1/comments \
  -H "Content-Type: application/json" \
  -d '{
    "article_id": "{article_id}",
    "author": "Jane Doe",
    "content": "Great article!"
  }'
```

3. **Get comments for article**:
```bash
curl http://localhost:8080/api/v1/articles/{article_id}/comments
```

Congratulations! You've added a new entity to the system! 🎉

---

## Tutorial 3: Adding a New Endpoint

### Goal
Add a "publish article" endpoint that changes article status to "published".

### Step 1: Add Domain Method

**File**: `internal/domain/article/entity.go`

Add method (if not already present):
```go
// Lines 41-45
func (a *Article) Publish() {
    a.Status = "published"
    a.UpdatedAt = time.Now()
}
```

### Step 2: Add Service Method

**File**: `internal/application/service/article_service.go`

Add at the end of the file:
```go
// Publish publishes an article
func (s *ArticleService) Publish(ctx context.Context, id string) (*dto.ArticleResponse, error) {
    s.logger.Info("Publishing article", zap.String("id", id))

    // Get existing article
    art, err := s.repo.GetByID(ctx, id)
    if err != nil {
        if err == article.ErrNotFound {
            return nil, err
        }
        s.logger.Error("Failed to get article for publishing", zap.Error(err))
        return nil, fmt.Errorf("failed to get article: %w", err)
    }

    // Publish (domain logic)
    art.Publish()

    // Persist
    if err := s.repo.Update(ctx, art); err != nil {
        s.logger.Error("Failed to update article", zap.Error(err))
        return nil, fmt.Errorf("failed to update article: %w", err)
    }

    s.logger.Info("Article published successfully", zap.String("id", id))
    return s.toResponse(art), nil
}
```

### Step 3: Add Handler Method

**File**: `internal/infrastructure/http/handler/article_handler.go`

Add method:
```go
// Publish publishes an article
func (h *ArticleHandler) Publish(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]

    if id == "" {
        response.Error(w, http.StatusBadRequest, errors.New("Article ID is required"))
        return
    }

    article, err := h.service.Publish(r.Context(), id)
    if err != nil {
        if err == article.ErrNotFound {
            response.Error(w, http.StatusNotFound, err)
            return
        }
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusOK, article)
}
```

### Step 4: Add Route

**File**: `internal/infrastructure/http/router.go`

Add route:
```go
// Article routes
api.HandleFunc("/articles", cfg.ArticleHandler.Create).Methods("POST")
api.HandleFunc("/articles", cfg.ArticleHandler.GetAll).Methods("GET")
api.HandleFunc("/articles/{id}", cfg.ArticleHandler.GetByID).Methods("GET")
api.HandleFunc("/articles/{id}", cfg.ArticleHandler.Update).Methods("PUT")
api.HandleFunc("/articles/{id}", cfg.ArticleHandler.Delete).Methods("DELETE")
api.HandleFunc("/articles/{id}/publish", cfg.ArticleHandler.Publish).Methods("POST")  // Add this
```

### Step 5: Test It!

1. **Create a draft article**:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Draft Article",
    "content": "This is a draft",
    "author": "author@example.com",
    "status": "draft"
  }'
```

Note the `id`.

2. **Publish the article**:
```bash
curl -X POST http://localhost:8080/api/v1/articles/{id}/publish
```

3. **Verify it's published**:
```bash
curl http://localhost:8080/api/v1/articles/{id}
```

Should show `"status": "published"`!

---

## Tutorial 4: Switching Databases

### Goal
Switch from MongoDB to PostgreSQL while keeping all data.

### Step 1: Start PostgreSQL

```bash
docker-compose up -d postgres
```

Wait for it to start:
```bash
docker logs boilerplate-postgres
# Wait for: "database system is ready to accept connections"
```

### Step 2: Update Configuration

**File**: `config/config.yaml`

Change:
```yaml
database:
  driver: "mongodb"
  port: 27017
```

To:
```yaml
database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  database: "boilerplate"
  username: "postgres"
  password: "password"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300
```

### Step 3: Restart Application

```bash
# Stop current instance (Ctrl+C)

# Start with new config
make run
```

You should see:
```
INFO    Connected to PostgreSQL successfully
INFO    Running PostgreSQL auto migration
INFO    PostgreSQL auto migration completed
INFO    Server listening        {"address": "0.0.0.0:8080"}
```

### Step 4: Verify Tables Created

Connect to PostgreSQL:
```bash
docker exec -it boilerplate-postgres psql -U postgres -d boilerplate
```

Check tables:
```sql
\dt
```

Should show:
```
         List of relations
 Schema |   Name   | Type  |  Owner
--------+----------+-------+----------
 public | articles | table | postgres
 public | items    | table | postgres
```

View schema:
```sql
\d articles
```

### Step 5: Test API

Create an article:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "PostgreSQL Article",
    "content": "This article is stored in PostgreSQL!",
    "author": "postgres@example.com",
    "status": "published"
  }'
```

Verify in database:
```sql
SELECT id, title, status FROM articles;
```

### Step 6: Switch Back to MongoDB

**Config**:
```yaml
database:
  driver: "mongodb"
  port: 27017
```

**Restart**:
```bash
make run-mongodb
```

**Note**: Data in PostgreSQL and MongoDB are **independent**. Switching databases doesn't migrate data.

---

## Tutorial 5: Adding Custom Validation

### Goal
Add a custom validator to ensure article title doesn't contain forbidden words.

### Step 1: Create Custom Validator

**File**: `internal/pkg/validator/custom.go` (create if doesn't exist)

```go
package validator

import (
    "strings"

    "github.com/go-playground/validator/v10"
)

// forbiddenWords checks if string contains forbidden words
func forbiddenWords(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    value = strings.ToLower(value)

    forbidden := []string{"spam", "advertisement", "click here", "buy now"}

    for _, word := range forbidden {
        if strings.Contains(value, word) {
            return false
        }
    }

    return true
}

// articleStatus validates article status values
func articleStatus(fl validator.FieldLevel) bool {
    status := fl.Field().String()
    validStatuses := []string{"draft", "published", "archived"}

    for _, valid := range validStatuses {
        if status == valid {
            return true
        }
    }

    return false
}
```

### Step 2: Register Custom Validators

**File**: `internal/pkg/validator/validator.go`

```go
package validator

import (
    "github.com/go-playground/validator/v10"
)

type Validator struct {
    validate *validator.Validate
}

func New() *Validator {
    v := validator.New()

    // Register custom validators
    v.RegisterValidation("forbidden_words", forbiddenWords)
    v.RegisterValidation("article_status", articleStatus)

    return &Validator{
        validate: v,
    }
}

func (v *Validator) Struct(s interface{}) error {
    return v.validate.Struct(s)
}
```

### Step 3: Use Custom Validator in DTO

**File**: `internal/application/dto/article_dto.go`

Update:
```go
type CreateArticleRequest struct {
    Title   string   `json:"title" validate:"required,min=3,max=200,forbidden_words"`
    Content string   `json:"content" validate:"required,min=10,max=10000,forbidden_words"`
    Author  string   `json:"author" validate:"required,email"`
    Status  string   `json:"status" validate:"required,article_status"`
    Tags    []string `json:"tags" validate:"max=10,dive,min=2,max=30"`
}
```

### Step 4: Test It!

Try to create an article with forbidden word:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Click here for amazing deals!",
    "content": "Buy now!",
    "author": "spam@example.com",
    "status": "draft"
  }'
```

Should get validation error:
```json
{
  "success": false,
  "error": {
    "message": "Validation failed",
    "details": {
      "title": "Title failed validation for 'forbidden_words'",
      "content": "Content failed validation for 'forbidden_words'"
    }
  }
}
```

---

## Tutorial 6: Implementing Search

### Goal
Add full-text search for articles by title and content.

### Step 1: Update Repository Interface

**File**: `internal/domain/article/repository.go`

Add method:
```go
type Repository interface {
    // ... existing methods ...

    // Search performs full-text search
    Search(ctx context.Context, query string, limit, offset int) ([]*Article, error)
}
```

### Step 2: Implement Search (MongoDB)

**File**: `internal/infrastructure/persistence/mongodb/article_repository.go`

```go
func (r *ArticleRepository) Search(ctx context.Context, query string, limit, offset int) ([]*article.Article, error) {
    // Create text search filter
    filter := bson.M{
        "$or": []bson.M{
            {"title": bson.M{"$regex": query, "$options": "i"}},
            {"content": bson.M{"$regex": query, "$options": "i"}},
        },
    }

    // Set options
    opts := options.Find()
    if limit > 0 {
        opts.SetLimit(int64(limit))
    }
    if offset > 0 {
        opts.SetSkip(int64(offset))
    }
    opts.SetSort(bson.D{{Key: "created_at", Value: -1}})

    // Execute query
    cursor, err := r.collection.Find(ctx, filter, opts)
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)

    // Decode results
    var articles []*article.Article
    if err := cursor.All(ctx, &articles); err != nil {
        return nil, err
    }

    return articles, nil
}
```

### Step 3: Implement Search (PostgreSQL)

**File**: `internal/infrastructure/persistence/postgres/article_repository.go`

```go
func (r *ArticleRepository) Search(ctx context.Context, query string, limit, offset int) ([]*article.Article, error) {
    var articles []*article.Article

    db := r.db.WithContext(ctx)

    // PostgreSQL full-text search
    db = db.Where("title ILIKE ? OR content ILIKE ?", "%"+query+"%", "%"+query+"%")

    if limit > 0 {
        db = db.Limit(limit)
    }
    if offset > 0 {
        db = db.Offset(offset)
    }

    db = db.Order("created_at DESC")

    if err := db.Find(&articles).Error; err != nil {
        return nil, err
    }

    return articles, nil
}
```

### Step 4: Add Service Method

**File**: `internal/application/service/article_service.go`

```go
// Search searches articles by query
func (s *ArticleService) Search(ctx context.Context, query string, limit, offset int) (*dto.ArticleListResponse, error) {
    s.logger.Info("Searching articles", zap.String("query", query))

    if limit <= 0 {
        limit = 10
    }
    if offset < 0 {
        offset = 0
    }

    articles, err := s.repo.Search(ctx, query, limit, offset)
    if err != nil {
        s.logger.Error("Failed to search articles", zap.Error(err))
        return nil, err
    }

    // Convert to responses
    responses := make([]*dto.ArticleResponse, len(articles))
    for i, art := range articles {
        responses[i] = s.toResponse(art)
    }

    return &dto.ArticleListResponse{
        Articles: responses,
        Total:    int64(len(responses)),
        Limit:    limit,
        Offset:   offset,
    }, nil
}
```

### Step 5: Add Handler Method

**File**: `internal/infrastructure/http/handler/article_handler.go`

```go
// Search searches articles
func (h *ArticleHandler) Search(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    if query == "" {
        response.Error(w, http.StatusBadRequest, errors.New("Search query is required"))
        return
    }

    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

    articles, err := h.service.Search(r.Context(), query, limit, offset)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusOK, articles)
}
```

### Step 6: Add Route

**File**: `internal/infrastructure/http/router.go`

```go
api.HandleFunc("/articles/search", cfg.ArticleHandler.Search).Methods("GET")
```

### Step 7: Test It!

Search for articles:
```bash
curl "http://localhost:8080/api/v1/articles/search?q=golang&limit=10"
```

---

## Tutorial 7: Adding Pagination

### Goal
Add proper pagination with total count to article listing.

### Step 1: Update DTO

**File**: `internal/application/dto/article_dto.go`

Update `ArticleListResponse`:
```go
type ArticleListResponse struct {
    Articles   []*ArticleResponse `json:"articles"`
    Total      int64              `json:"total"`
    Limit      int                `json:"limit"`
    Offset     int                `json:"offset"`
    Page       int                `json:"page"`
    TotalPages int                `json:"total_pages"`
}
```

### Step 2: Update Service

**File**: `internal/application/service/article_service.go`

Update `GetAll` method:
```go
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

    // Get articles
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

    // Calculate pagination
    page := (filter.Offset / filter.Limit) + 1
    totalPages := int(total) / filter.Limit
    if int(total)%filter.Limit > 0 {
        totalPages++
    }

    return &dto.ArticleListResponse{
        Articles:   responses,
        Total:      total,
        Limit:      filter.Limit,
        Offset:     filter.Offset,
        Page:       page,
        TotalPages: totalPages,
    }, nil
}
```

### Step 3: Test It!

Get first page:
```bash
curl "http://localhost:8080/api/v1/articles?limit=5&offset=0"
```

Response:
```json
{
  "articles": [...],
  "total": 25,
  "limit": 5,
  "offset": 0,
  "page": 1,
  "total_pages": 5
}
```

Get second page:
```bash
curl "http://localhost:8080/api/v1/articles?limit=5&offset=5"
```

Response:
```json
{
  "articles": [...],
  "total": 25,
  "limit": 5,
  "offset": 5,
  "page": 2,
  "total_pages": 5
}
```

---

## Summary

Congratulations! You've completed all tutorials and learned:

1. ✅ How to trace request flow through layers
2. ✅ How to add a new entity (Comment)
3. ✅ How to add new endpoints (Publish)
4. ✅ How to switch databases (MongoDB ↔ PostgreSQL)
5. ✅ How to add custom validation
6. ✅ How to implement search
7. ✅ How to add pagination

### Key Patterns You've Learned

- **Domain Layer**: Business entities and rules
- **Application Layer**: Use cases and orchestration
- **Infrastructure Layer**: Technical implementations
- **Dependency Injection**: Wiring everything in main.go
- **Repository Pattern**: Database abstraction
- **DTO Pattern**: Request/response objects

### Next Steps

- Read [ARCHITECTURE_GUIDE.md](ARCHITECTURE_GUIDE.md) for deeper understanding
- Read [DATABASE_GUIDE.md](DATABASE_GUIDE.md) for database details
- Explore [WEBSOCKET_GUIDE.md](WEBSOCKET_GUIDE.md) for real-time features
- Check [QUICK_START.md](QUICK_START.md) for quick reference

Happy coding! 🚀
