# Go Boilerplate - Hexagonal Architecture

## Table of Contents

- [Introduction](#introduction)
- [What is Hexagonal Architecture?](#what-is-hexagonal-architecture)
- [Project Overview](#project-overview)
- [Key Features](#key-features)
- [Architecture Deep Dive](#architecture-deep-dive)
  - [Visual Architecture Diagram](#visual-architecture-diagram)
  - [Request Flow Diagram](#request-flow-diagram)
  - [Layer Responsibilities](#layer-responsibilities)
- [Project Structure](#project-structure)
  - [Directory Tree](#directory-tree)
  - [Directory Explanations](#directory-explanations)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
  - [Configuration](#configuration)
  - [Running the Application](#running-the-application)
- [Database Support](#database-support)
  - [MongoDB Setup](#mongodb-setup)
  - [PostgreSQL Setup](#postgresql-setup)
  - [MySQL Setup](#mysql-setup)
  - [Switching Databases](#switching-databases)
- [API Documentation](#api-documentation)
- [Code Examples](#code-examples)
- [Development Workflow](#development-workflow)
- [Testing](#testing)
- [Production Deployment](#production-deployment)
- [Additional Resources](#additional-resources)

---

## Introduction

Welcome to the **Go Boilerplate with Hexagonal Architecture**! This is a production-ready, beginner-friendly Go application that demonstrates clean architecture principles using the Hexagonal Architecture (also known as Ports and Adapters) pattern.

### What Problems Does This Solve?

1. **Tight Coupling**: Traditional applications often tightly couple business logic with infrastructure (databases, HTTP, etc.)
2. **Hard to Test**: When business logic is mixed with infrastructure, unit testing becomes difficult
3. **Inflexibility**: Changing databases or frameworks requires rewriting large portions of code
4. **Poor Maintainability**: Changes in one area ripple through the entire codebase

### What is This Project?

This is a learning-focused boilerplate that shows you how to:
- Structure a Go application using hexagonal architecture
- Build database-agnostic applications
- Implement clean separation of concerns
- Write testable, maintainable code
- Switch between MongoDB, PostgreSQL, and MySQL without changing business logic

---

## What is Hexagonal Architecture?

Hexagonal Architecture (created by Alistair Cockburn) is a design pattern that separates your application into three main layers:

```
┌─────────────────────────────────────────────────────────────────┐
│                    HEXAGONAL ARCHITECTURE                        │
└─────────────────────────────────────────────────────────────────┘

                          ╔══════════════╗
                          ║   EXTERNAL   ║
                          ║    WORLD     ║
                          ╚══════════════╝
                                 │
                    ┌────────────┼────────────┐
                    │                         │
            ┌───────▼────────┐       ┌───────▼────────┐
            │  HTTP CLIENT   │       │   DATABASES    │
            │   (Browser)    │       │  (Mongo/SQL)   │
            └───────┬────────┘       └───────┬────────┘
                    │                         │
        ┌───────────▼─────────────────────────▼───────────┐
        │         INFRASTRUCTURE LAYER                     │
        │  (Adapters - How we talk to the outside)        │
        │                                                  │
        │  ┌──────────────┐      ┌──────────────────────┐ │
        │  │   Handlers   │      │    Repositories      │ │
        │  │   (HTTP)     │      │  (Mongo/Postgres)    │ │
        │  └──────────────┘      └──────────────────────┘ │
        └───────────┬──────────────────────┬──────────────┘
                    │                      │
        ┌───────────▼──────────────────────▼──────────────┐
        │         APPLICATION LAYER                        │
        │  (Use Cases - What the app does)                 │
        │                                                  │
        │  ┌──────────────┐      ┌──────────────────────┐ │
        │  │   Services   │      │       DTOs           │ │
        │  │ (Business    │      │ (Data Transfer)      │ │
        │  │  Logic)      │      │                      │ │
        │  └──────────────┘      └──────────────────────┘ │
        └───────────┬──────────────────────────────────────┘
                    │
        ┌───────────▼──────────────────────────────────────┐
        │            DOMAIN LAYER                           │
        │  (Core Business - The heart of your app)          │
        │                                                   │
        │  ┌──────────────┐      ┌──────────────────────┐  │
        │  │   Entities   │      │  Repository Ports    │  │
        │  │  (Article,   │      │   (Interfaces)       │  │
        │  │   Item)      │      │                      │  │
        │  └──────────────┘      └──────────────────────┘  │
        └───────────────────────────────────────────────────┘

KEY PRINCIPLE: Dependencies point INWARD
Infrastructure → Application → Domain
```

### The Three Layers:

1. **Domain Layer** (Core)
   - Contains business entities and rules
   - Defines interfaces (ports) for external dependencies
   - Has NO dependencies on other layers
   - Example: `Article`, `Item` entities

2. **Application Layer** (Use Cases)
   - Implements business use cases
   - Orchestrates domain objects
   - Depends only on Domain layer
   - Example: `ArticleService`, `ItemService`

3. **Infrastructure Layer** (Adapters)
   - Implements the ports defined by Domain
   - Handles external communication (HTTP, Database, etc.)
   - Depends on Application and Domain layers
   - Example: HTTP handlers, Database repositories

---

## Project Overview

This boilerplate implements a RESTful API for managing **Articles** and **Items**, demonstrating:
- Clean architecture principles
- Multiple database support (MongoDB, PostgreSQL, MySQL)
- Proper error handling and validation
- Structured logging
- Graceful shutdown
- Production-ready configuration

---

## Key Features

✅ **Hexagonal Architecture** - Clean separation of concerns with clear boundaries
✅ **Database Agnostic** - Switch between MongoDB, PostgreSQL, MySQL with one config change
✅ **RESTful API** - Well-designed REST endpoints following best practices
✅ **Dependency Injection** - Clean DI in main.go
✅ **Configuration Management** - Flexible config via YAML and environment variables
✅ **Structured Logging** - Production-ready logging with Zap
✅ **Request Validation** - Comprehensive validation using go-playground/validator
✅ **Error Handling** - Standardized error responses with panic recovery
✅ **CORS Support** - Built-in CORS middleware
✅ **Docker Support** - Docker Compose for all databases
✅ **Graceful Shutdown** - Proper cleanup and shutdown handling
✅ **Auto Migration** - Database schema auto-migration for SQL databases

---

## Architecture Deep Dive

### Visual Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         REQUEST FLOW EXAMPLE                             │
│                    (Creating an Article via HTTP)                        │
└─────────────────────────────────────────────────────────────────────────┘

Step 1: HTTP Request comes in
┌─────────────────────────────────────────────────────────────┐
│  POST /api/v1/articles                                       │
│  Content-Type: application/json                              │
│  {                                                            │
│    "title": "Learning Go",                                   │
│    "content": "Go is awesome...",                            │
│    "author": "john@example.com",                             │
│    "status": "draft"                                         │
│  }                                                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  INFRASTRUCTURE LAYER - HTTP Handler                         │
│  📄 File: internal/infrastructure/http/handler/              │
│          article_handler.go                                  │
│  📍 Lines: 24-41 (Create method)                            │
│                                                              │
│  func (h *ArticleHandler) Create(w, r) {                    │
│    1. Parse JSON request                                     │
│    2. Validate using validator                               │
│    3. Call service.Create()                                  │
│    4. Return HTTP response                                   │
│  }                                                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  APPLICATION LAYER - Service                                 │
│  📄 File: internal/application/service/article_service.go   │
│  📍 Lines: 26-44 (Create method)                            │
│                                                              │
│  func (s *ArticleService) Create(ctx, req) {                │
│    1. Convert DTO to domain entity                           │
│    2. Apply business rules                                   │
│    3. Call repository.Create()                               │
│    4. Return DTO response                                    │
│  }                                                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  DOMAIN LAYER - Repository Interface (Port)                  │
│  📄 File: internal/domain/article/repository.go             │
│  📍 Lines: 15-33                                             │
│                                                              │
│  type Repository interface {                                 │
│    Create(ctx, *Article) error                               │
│    GetByID(ctx, id) (*Article, error)                        │
│    // ... other methods                                      │
│  }                                                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  INFRASTRUCTURE LAYER - Repository Implementation (Adapter)  │
│                                                              │
│  Choose one based on config:                                 │
│                                                              │
│  📄 MongoDB: internal/infrastructure/persistence/           │
│              mongodb/article_repository.go                   │
│  📍 Lines: 28-38 (Create method)                            │
│                                                              │
│  📄 PostgreSQL: internal/infrastructure/persistence/        │
│                 postgres/article_repository.go               │
│  📍 Lines: 26-35 (Create method)                            │
│                                                              │
│  📄 MySQL: internal/infrastructure/persistence/             │
│            mysql/article_repository.go                       │
│  📍 Lines: 26-35 (Create method)                            │
│                                                              │
│  func (r *ArticleRepository) Create(ctx, article) {         │
│    // Database-specific implementation                       │
│    // MongoDB: collection.InsertOne()                        │
│    // Postgres/MySQL: db.Create()                            │
│  }                                                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  DATABASE                                                     │
│  (MongoDB, PostgreSQL, or MySQL)                             │
│                                                              │
│  Article saved successfully!                                 │
└─────────────────────────────────────────────────────────────┘
```

### Request Flow Diagram

Let's trace a complete request from HTTP to database:

```
CLIENT → ROUTER → MIDDLEWARE → HANDLER → SERVICE → REPOSITORY → DATABASE

┌──────────┐
│  Client  │  Makes HTTP request: POST /api/v1/articles
└────┬─────┘
     │
     ▼
┌─────────────────────────────────────────────────────────────┐
│  Router (internal/infrastructure/http/router.go:34)         │
│  Matches route and forwards to handler                       │
└────┬────────────────────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────────────────────┐
│  Middleware Chain (Lines 23-25)                              │
│  1. Recovery middleware (catches panics)                     │
│  2. Logger middleware (logs request)                         │
│  3. CORS middleware (handles CORS)                           │
└────┬────────────────────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────────────────────┐
│  ArticleHandler.Create()                                     │
│  📄 internal/infrastructure/http/handler/article_handler.go │
│                                                              │
│  Line 26: Parse and validate request                         │
│  Line 34: Convert to domain entity                           │
│  Line 37: Call service layer                                 │
│  Line 43: Return response                                    │
└────┬────────────────────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────────────────────┐
│  ArticleService.Create()                                     │
│  📄 internal/application/service/article_service.go         │
│                                                              │
│  Line 31: Create domain entity with business rules           │
│  Line 37: Call repository to persist                         │
│  Line 43: Convert to response DTO                            │
└────┬────────────────────────────────────────────────────────┘
     │
     ▼
┌─────────────────────────────────────────────────────────────┐
│  Repository Interface                                        │
│  📄 internal/domain/article/repository.go:17                │
│                                                              │
│  interface Repository {                                      │
│    Create(ctx, *Article) error                               │
│  }                                                            │
└────┬────────────────────────────────────────────────────────┘
     │
     ├── MongoDB Implementation ──────────┐
     ├── PostgreSQL Implementation ───────┤
     └── MySQL Implementation ────────────┘
                    │
                    ▼
┌─────────────────────────────────────────────────────────────┐
│  Database                                                     │
│  Stores the article                                          │
└─────────────────────────────────────────────────────────────┘
```

### Layer Responsibilities

#### 1. Domain Layer (`internal/domain/`)

**Purpose**: Contains core business logic and entities

**Files**:
- `internal/domain/article/entity.go` (Lines 1-71)
  - Defines `Article` struct with business rules
  - Methods: `NewArticle()`, `Publish()`, `Archive()`, `Update()`

- `internal/domain/article/repository.go` (Lines 1-34)
  - Defines Repository interface (the PORT)
  - No implementation, just the contract

- `internal/domain/article/errors.go`
  - Domain-specific errors

**Key Characteristics**:
- NO external dependencies
- NO database or HTTP knowledge
- Pure business logic
- Defines interfaces for what it needs

**Example** (from entity.go):
```go
// Lines 22-34
func NewArticle(title, content, author, status string) *Article {
    now := time.Now()
    return &Article{
        ID:        uuid.New().String(),  // Business rule: UUID for ID
        Title:     title,
        Content:   content,
        Author:    author,
        Status:    status,
        Tags:      make([]string, 0),
        CreatedAt: now,
        UpdatedAt: now,
    }
}
```

#### 2. Application Layer (`internal/application/`)

**Purpose**: Implements use cases and orchestrates domain objects

**Files**:
- `internal/application/service/article_service.go` (Lines 1-173)
  - Implements business use cases
  - Coordinates between domain and infrastructure

- `internal/application/dto/article_dto.go` (Lines 1-79)
  - Data Transfer Objects for API requests/responses
  - Validation rules

**Key Characteristics**:
- Depends only on Domain layer
- Implements business workflows
- Converts between DTOs and domain entities
- Handles transaction coordination

**Example** (from article_service.go):
```go
// Lines 26-44
func (s *ArticleService) Create(ctx context.Context, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
    s.logger.Info("Creating article", zap.String("title", req.Title))

    // Create domain entity (using domain layer)
    art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)
    if req.Tags != nil {
        art.Tags = req.Tags
    }

    // Persist (using repository port)
    if err := s.repo.Create(ctx, art); err != nil {
        s.logger.Error("Failed to create article", zap.Error(err))
        return nil, fmt.Errorf("failed to create article: %w", err)
    }

    s.logger.Info("Article created successfully", zap.String("id", art.ID))
    return s.toResponse(art), nil
}
```

#### 3. Infrastructure Layer (`internal/infrastructure/`)

**Purpose**: Implements adapters for external systems

**Files**:

**HTTP Adapters**:
- `internal/infrastructure/http/handler/article_handler.go`
  - HTTP request handlers
  - Converts HTTP to service calls

- `internal/infrastructure/http/router.go` (Lines 1-49)
  - Route definitions
  - Middleware setup

**Database Adapters** (Implements Repository interface):
- `internal/infrastructure/persistence/mongodb/article_repository.go` (Lines 1-147)
  - MongoDB implementation

- `internal/infrastructure/persistence/postgres/article_repository.go` (Lines 1-125)
  - PostgreSQL implementation

- `internal/infrastructure/persistence/mysql/article_repository.go`
  - MySQL implementation

**Key Characteristics**:
- Implements domain interfaces (ports)
- Handles all external communication
- Database-specific code isolated here
- HTTP-specific code isolated here

---

## Project Structure

### Directory Tree

```
/home/user/boilersplate-golang/
│
├── 📁 cmd/                                    # Application entry points
│   └── 📁 api/
│       └── 📄 main.go                         # Main application (Lines 1-197)
│                                              # - Dependency injection
│                                              # - Database initialization
│                                              # - Server setup
│
├── 📁 internal/                               # Private application code
│   │
│   ├── 📁 domain/                             # 🎯 DOMAIN LAYER (Core)
│   │   ├── 📁 article/
│   │   │   ├── 📄 entity.go                   # Article entity (Lines 1-71)
│   │   │   ├── 📄 repository.go               # Repository interface (Lines 1-34)
│   │   │   └── 📄 errors.go                   # Domain errors
│   │   └── 📁 item/
│   │       ├── 📄 entity.go                   # Item entity
│   │       ├── 📄 repository.go               # Repository interface
│   │       └── 📄 errors.go                   # Domain errors
│   │
│   ├── 📁 application/                        # 🎯 APPLICATION LAYER (Use Cases)
│   │   ├── 📁 service/
│   │   │   ├── 📄 article_service.go          # Article use cases (Lines 1-173)
│   │   │   └── 📄 item_service.go             # Item use cases
│   │   └── 📁 dto/
│   │       ├── 📄 article_dto.go              # Article DTOs (Lines 1-79)
│   │       └── 📄 item_dto.go                 # Item DTOs
│   │
│   ├── 📁 infrastructure/                     # 🎯 INFRASTRUCTURE LAYER (Adapters)
│   │   │
│   │   ├── 📁 http/                           # HTTP Adapter (Input Port)
│   │   │   ├── 📁 handler/
│   │   │   │   ├── 📄 article_handler.go      # Article HTTP handlers
│   │   │   │   ├── 📄 item_handler.go         # Item HTTP handlers
│   │   │   │   └── 📄 health_handler.go       # Health check
│   │   │   ├── 📁 middleware/
│   │   │   │   ├── 📄 logger.go               # Request logging
│   │   │   │   ├── 📄 error_handler.go        # Error handling
│   │   │   │   ├── 📄 cors.go                 # CORS support
│   │   │   │   └── 📄 validator.go            # Request validation
│   │   │   └── 📄 router.go                   # Route configuration (Lines 1-49)
│   │   │
│   │   ├── 📁 persistence/                    # Database Adapters (Output Ports)
│   │   │   │
│   │   │   ├── 📁 mongodb/                    # MongoDB adapter
│   │   │   │   ├── 📄 connection.go           # MongoDB client (Lines 1-69)
│   │   │   │   ├── 📄 article_repository.go   # Article repo (Lines 1-147)
│   │   │   │   └── 📄 item_repository.go      # Item repo
│   │   │   │
│   │   │   ├── 📁 postgres/                   # PostgreSQL adapter
│   │   │   │   ├── 📄 connection.go           # Postgres client (Lines 1-101)
│   │   │   │   ├── 📄 article_repository.go   # Article repo (Lines 1-125)
│   │   │   │   └── 📄 item_repository.go      # Item repo
│   │   │   │
│   │   │   └── 📁 mysql/                      # MySQL adapter
│   │   │       ├── 📄 connection.go           # MySQL client
│   │   │       ├── 📄 article_repository.go   # Article repo
│   │   │       └── 📄 item_repository.go      # Item repo
│   │   │
│   │   └── 📁 config/
│   │       └── 📄 config.go                   # Configuration (Lines 1-179)
│   │
│   └── 📁 pkg/                                # Shared utilities
│       ├── 📁 logger/                         # Logging utility
│       ├── 📁 validator/                      # Validation utility
│       └── 📁 response/                       # HTTP response helpers
│
├── 📁 config/                                 # Configuration files
│   ├── 📄 config.yaml                         # Main config
│   └── 📄 config.example.yaml                 # Example config
│
├── 📁 docs/                                   # Documentation
│   ├── 📄 ARCHITECTURE_GUIDE.md               # Architecture deep dive
│   ├── 📄 DATABASE_GUIDE.md                   # Database guide
│   ├── 📄 WORKFLOW_TUTORIAL.md                # Step-by-step tutorials
│   ├── 📄 WEBSOCKET_GUIDE.md                  # WebSocket guide
│   ├── 📄 QUICK_START.md                      # Quick reference
│   └── 📄 VALIDATION.md                       # Validation docs
│
├── 📄 docker-compose.yml                      # Docker services
├── 📄 Makefile                                # Build commands
├── 📄 go.mod                                  # Go dependencies
└── 📄 README.md                               # This file
```

### Directory Explanations

#### 📁 `cmd/api/`
**Purpose**: Application entry point

**What's here**:
- `main.go` - Wires everything together using dependency injection
- Database initialization based on config
- HTTP server setup
- Graceful shutdown logic

**When to modify**:
- Adding a new database type
- Adding a new entity (need to register service/handler)
- Changing server configuration

#### 📁 `internal/domain/`
**Purpose**: Core business logic (The heart of your application)

**What's here**:
- Entity definitions (Article, Item)
- Repository interfaces (ports)
- Domain-specific errors
- Business rules and methods

**When to modify**:
- Adding new business entities
- Adding new business rules
- Defining new repository operations

**Important**: This layer should NEVER import infrastructure code!

#### 📁 `internal/application/`
**Purpose**: Use case implementations

**What's here**:
- Services that implement business workflows
- DTOs for request/response
- Validation rules
- Use case orchestration

**When to modify**:
- Adding new use cases
- Modifying business workflows
- Adding new API endpoints (create corresponding DTOs)

#### 📁 `internal/infrastructure/http/`
**Purpose**: HTTP adapter (how users interact with your app)

**What's here**:
- HTTP handlers
- Route definitions
- Middleware (logging, CORS, error handling)

**When to modify**:
- Adding new endpoints
- Modifying request/response format
- Adding middleware

#### 📁 `internal/infrastructure/persistence/`
**Purpose**: Database adapters (how your app stores data)

**What's here**:
- Separate folders for each database
- Repository implementations
- Database connections

**When to modify**:
- Adding a new database type
- Optimizing database queries
- Adding database-specific features

#### 📁 `internal/pkg/`
**Purpose**: Shared utilities

**What's here**:
- Logger setup
- Validator setup
- Response helpers

**When to modify**:
- Adding new shared utilities
- Modifying logging format

---

## Getting Started

### Prerequisites

Before you begin, ensure you have the following installed:

- **Go 1.21+** - [Download](https://golang.org/dl/)
  ```bash
  go version  # Should show 1.21 or higher
  ```

- **Docker & Docker Compose** - [Download](https://docs.docker.com/get-docker/)
  ```bash
  docker --version
  docker-compose --version
  ```

- **Make** (optional, but recommended) - Usually pre-installed on Linux/Mac
  ```bash
  make --version
  ```

- **Git** - [Download](https://git-scm.com/)
  ```bash
  git --version
  ```

### Installation

#### Step 1: Clone the Repository

```bash
git clone <your-repository-url>
cd boilersplate-golang
```

#### Step 2: Install Go Dependencies

```bash
# Using Make
make deps

# Or directly with Go
go mod download
```

This downloads all required packages:
- `gorilla/mux` - HTTP router
- `go.mongodb.org/mongo-driver` - MongoDB driver
- `gorm.io/gorm` - ORM for SQL databases
- `go.uber.org/zap` - Structured logging
- `spf13/viper` - Configuration management
- `go-playground/validator` - Request validation

#### Step 3: Start Database Services

Using Docker Compose:

```bash
# Start all databases (MongoDB, PostgreSQL, MySQL)
make docker-up

# Or use docker-compose directly
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all databases
make docker-down
```

This starts:
- **MongoDB** on `localhost:27017`
- **PostgreSQL** on `localhost:5432`
- **MySQL** on `localhost:3306`

To start individual databases:
```bash
make db-mongodb    # MongoDB only
make db-postgres   # PostgreSQL only
make db-mysql      # MySQL only
```

#### Step 4: Configure the Application

Copy the example configuration:

```bash
cp config/config.example.yaml config/config.yaml
```

Edit `config/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

database:
  driver: "mongodb"     # Options: mongodb, postgres, mysql
  host: "localhost"
  port: 27017           # 27017 for MongoDB, 5432 for Postgres, 3306 for MySQL
  database: "boilerplate"
  username: ""          # Leave empty for MongoDB without auth
  password: ""

logger:
  level: "info"         # Options: debug, info, warn, error
  development: false
```

#### Step 5: Run the Application

```bash
# Using Make (recommended)
make run

# Or with specific database
make run-mongodb
make run-postgres
make run-mysql

# Or directly with Go
go run cmd/api/main.go
```

You should see:
```
INFO    Starting application    {"server": "0.0.0.0:8080", "database": "mongodb"}
INFO    Connected to MongoDB successfully       {"database": "boilerplate"}
INFO    Server listening        {"address": "0.0.0.0:8080"}
```

#### Step 6: Test the API

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Expected response:
# {"success":true,"data":{"status":"ok","message":"System is healthy"}}
```

Congratulations! Your application is running!

---

## Configuration

### Configuration File (`config/config.yaml`)

The application uses Viper for configuration, which supports multiple sources:

**Priority (highest to lowest)**:
1. Environment variables (prefix: `APP_`)
2. Configuration file (`config/config.yaml`)
3. Default values

**Example configuration**:

```yaml
server:
  host: "0.0.0.0"       # Server host
  port: 8080            # Server port

database:
  driver: "mongodb"     # Database type
  host: "localhost"     # Database host
  port: 27017           # Database port
  database: "boilerplate"  # Database name
  username: ""          # Database username
  password: ""          # Database password

  # Connection pool settings (for SQL databases)
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300  # seconds

logger:
  level: "info"         # Log level: debug, info, warn, error
  development: false    # Development mode (pretty logging)
```

### Environment Variables

You can override any configuration using environment variables:

```bash
# Server configuration
export APP_SERVER_HOST=0.0.0.0
export APP_SERVER_PORT=8080

# Database configuration
export APP_DATABASE_DRIVER=postgres
export APP_DATABASE_HOST=localhost
export APP_DATABASE_PORT=5432
export APP_DATABASE_USERNAME=postgres
export APP_DATABASE_PASSWORD=password
export APP_DATABASE_DATABASE=boilerplate

# Logger configuration
export APP_LOGGER_LEVEL=debug
export APP_LOGGER_DEVELOPMENT=true
```

### Configuration Loading

The configuration loading happens in `cmd/api/main.go`:

```go
// Lines 27-32
cfg, err := config.Load("")
if err != nil {
    fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
    os.Exit(1)
}
```

Implementation in `internal/infrastructure/config/config.go`:

```go
// Lines 46-87
func Load(configPath string) (*Config, error) {
    v := viper.New()

    // Set defaults
    setDefaults(v)

    // Configure viper
    v.SetConfigName("config")
    v.SetConfigType("yaml")
    v.AddConfigPath("./config")

    // Environment variables
    v.SetEnvPrefix("APP")
    v.AutomaticEnv()

    // Read config file
    if err := v.ReadInConfig(); err != nil {
        // Config file not found; using defaults and env vars
    }

    // Unmarshal and validate
    var cfg Config
    if err := v.Unmarshal(&cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}
```

---

## Database Support

This boilerplate supports three databases out of the box. The beauty of hexagonal architecture is that you can switch between them without changing any business logic!

### MongoDB Setup

#### Docker Compose (Recommended)

Already configured in `docker-compose.yml`:

```yaml
mongodb:
  image: mongo:latest
  ports:
    - "27017:27017"
  environment:
    MONGO_INITDB_DATABASE: boilerplate
```

Start it:
```bash
docker-compose up -d mongodb
```

#### Configuration

```yaml
database:
  driver: "mongodb"
  host: "localhost"
  port: 27017
  database: "boilerplate"
  username: ""        # Optional
  password: ""        # Optional
```

#### Implementation Details

**Connection** (`internal/infrastructure/persistence/mongodb/connection.go`):

```go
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

    // Ping the database
    if err := client.Ping(ctx, nil); err != nil {
        return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
    }

    return &Client{
        client:   client,
        database: client.Database(database),
        logger:   logger,
    }, nil
}
```

**Repository** (`internal/infrastructure/persistence/mongodb/article_repository.go`):

```go
// Lines 28-38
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
```

### PostgreSQL Setup

#### Docker Compose (Recommended)

Already configured in `docker-compose.yml`:

```yaml
postgres:
  image: postgres:15
  ports:
    - "5432:5432"
  environment:
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: password
    POSTGRES_DB: boilerplate
```

Start it:
```bash
docker-compose up -d postgres
```

#### Configuration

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

#### Implementation Details

**Connection** (`internal/infrastructure/persistence/postgres/connection.go`):

```go
// Lines 29-64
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

    return &Client{db: db, logger: log}, nil
}
```

**Auto Migration** (`internal/infrastructure/persistence/postgres/connection.go`):

```go
// Lines 87-100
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

**Repository** (`internal/infrastructure/persistence/postgres/article_repository.go`):

```go
// Lines 26-35
func (r *ArticleRepository) Create(ctx context.Context, art *article.Article) error {
    if err := r.db.WithContext(ctx).Create(art).Error; err != nil {
        if errors.Is(err, gorm.ErrDuplicatedKey) {
            return article.ErrAlreadyExists
        }
        return err
    }
    return nil
}
```

### MySQL Setup

#### Docker Compose (Recommended)

Already configured in `docker-compose.yml`:

```yaml
mysql:
  image: mysql:8
  ports:
    - "3306:3306"
  environment:
    MYSQL_ROOT_PASSWORD: rootpassword
    MYSQL_DATABASE: boilerplate
    MYSQL_USER: user
    MYSQL_PASSWORD: password
```

Start it:
```bash
docker-compose up -d mysql
```

#### Configuration

```yaml
database:
  driver: "mysql"
  host: "localhost"
  port: 3306
  database: "boilerplate"
  username: "user"
  password: "password"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300
```

#### Implementation

MySQL implementation is similar to PostgreSQL (both use GORM). The main difference is in the connection string:

```go
// internal/infrastructure/config/config.go Lines 161-168
case "mysql":
    return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        c.Database.Username,
        c.Database.Password,
        c.Database.Host,
        c.Database.Port,
        c.Database.Database,
    )
```

### Switching Databases

To switch databases, you only need to change the configuration! No code changes required.

**Method 1: Edit config file**

```yaml
# config/config.yaml
database:
  driver: "postgres"  # Change from "mongodb" to "postgres"
  host: "localhost"
  port: 5432          # Change port
  username: "postgres"  # Add username
  password: "password"  # Add password
```

**Method 2: Use environment variable**

```bash
export APP_DATABASE_DRIVER=mysql
export APP_DATABASE_PORT=3306
export APP_DATABASE_USERNAME=user
export APP_DATABASE_PASSWORD=password
```

**Method 3: Use Makefile**

```bash
make run-mongodb    # Run with MongoDB
make run-postgres   # Run with PostgreSQL
make run-mysql      # Run with MySQL
```

### How Database Switching Works

The magic happens in `cmd/api/main.go`:

```go
// Lines 53-68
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
```

All three implementations satisfy the same interface:

```go
// internal/domain/article/repository.go Lines 15-33
type Repository interface {
    Create(ctx context.Context, article *Article) error
    GetByID(ctx context.Context, id string) (*Article, error)
    GetAll(ctx context.Context, filter Filter) ([]*Article, error)
    Update(ctx context.Context, article *Article) error
    Delete(ctx context.Context, id string) error
    Count(ctx context.Context, filter Filter) (int64, error)
}
```

This is the **Adapter Pattern** in action!

---

## API Documentation

### Base URL

```
http://localhost:8080/api/v1
```

### Health Check

#### GET /health

Check if the API is running.

**Request**:
```bash
curl http://localhost:8080/api/v1/health
```

**Response**:
```json
{
  "success": true,
  "data": {
    "status": "ok",
    "message": "System is healthy"
  }
}
```

---

### Article Endpoints

#### Create Article

**POST /articles**

Creates a new article.

**Request**:
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learning Hexagonal Architecture",
    "content": "Hexagonal architecture is a design pattern that separates business logic from infrastructure concerns...",
    "author": "john.doe@example.com",
    "status": "draft",
    "tags": ["golang", "architecture", "clean-code"]
  }'
```

**Validation Rules** (from `internal/application/dto/article_dto.go`):
- `title`: required, 3-200 characters
- `content`: required, 10-10000 characters
- `author`: required, valid email format
- `status`: required, must be "draft" or "published"
- `tags`: optional, max 10 tags, each 2-30 characters

**Response** (201 Created):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Learning Hexagonal Architecture",
  "content": "Hexagonal architecture is a design pattern...",
  "author": "john.doe@example.com",
  "status": "draft",
  "tags": ["golang", "architecture", "clean-code"],
  "created_at": "2025-11-14T10:30:00Z",
  "updated_at": "2025-11-14T10:30:00Z"
}
```

**Error Response** (400 Bad Request):
```json
{
  "success": false,
  "error": {
    "message": "Validation failed",
    "details": {
      "title": "title is required",
      "author": "author must be a valid email"
    }
  }
}
```

#### Get All Articles

**GET /articles**

Retrieves a list of articles with optional filtering.

**Query Parameters**:
- `status` - Filter by status (draft, published, archived)
- `author` - Filter by author email
- `limit` - Number of results (default: 10)
- `offset` - Pagination offset (default: 0)

**Request**:
```bash
# Get all articles
curl http://localhost:8080/api/v1/articles

# Get published articles only
curl http://localhost:8080/api/v1/articles?status=published

# Get articles by author with pagination
curl "http://localhost:8080/api/v1/articles?author=john.doe@example.com&limit=20&offset=0"
```

**Response** (200 OK):
```json
{
  "articles": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Learning Hexagonal Architecture",
      "content": "Hexagonal architecture...",
      "author": "john.doe@example.com",
      "status": "published",
      "tags": ["golang", "architecture"],
      "created_at": "2025-11-14T10:30:00Z",
      "updated_at": "2025-11-14T10:30:00Z"
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

#### Get Article by ID

**GET /articles/{id}**

Retrieves a single article by its ID.

**Request**:
```bash
curl http://localhost:8080/api/v1/articles/550e8400-e29b-41d4-a716-446655440000
```

**Response** (200 OK):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Learning Hexagonal Architecture",
  "content": "Hexagonal architecture...",
  "author": "john.doe@example.com",
  "status": "published",
  "tags": ["golang", "architecture"],
  "created_at": "2025-11-14T10:30:00Z",
  "updated_at": "2025-11-14T10:30:00Z"
}
```

**Error Response** (404 Not Found):
```json
{
  "success": false,
  "error": {
    "message": "Article not found"
  }
}
```

#### Update Article

**PUT /articles/{id}**

Updates an existing article.

**Request**:
```bash
curl -X PUT http://localhost:8080/api/v1/articles/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Mastering Hexagonal Architecture",
    "status": "published"
  }'
```

**Validation Rules**:
- `title`: optional, 3-200 characters if provided
- `content`: optional, 10-10000 characters if provided
- `status`: optional, must be "draft", "published", or "archived" if provided
- `tags`: optional, max 10 tags

**Response** (200 OK):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Mastering Hexagonal Architecture",
  "content": "Hexagonal architecture...",
  "author": "john.doe@example.com",
  "status": "published",
  "tags": ["golang", "architecture"],
  "created_at": "2025-11-14T10:30:00Z",
  "updated_at": "2025-11-14T11:45:00Z"
}
```

#### Delete Article

**DELETE /articles/{id}**

Deletes an article.

**Request**:
```bash
curl -X DELETE http://localhost:8080/api/v1/articles/550e8400-e29b-41d4-a716-446655440000
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Article deleted successfully"
}
```

**Error Response** (404 Not Found):
```json
{
  "success": false,
  "error": {
    "message": "Article not found"
  }
}
```

---

### Item Endpoints

Similar to Article endpoints, the API provides full CRUD operations for Items:

- **POST /items** - Create item
- **GET /items** - List items (with filtering by category, price range, is_active)
- **GET /items/{id}** - Get item by ID
- **PUT /items/{id}** - Update item
- **DELETE /items/{id}** - Delete item

Refer to the existing README or use the API to explore Item endpoints.

---

## Code Examples

### Adding a New Entity

Let's walk through adding a "User" entity to demonstrate the architecture:

#### Step 1: Create Domain Entity

**File**: `internal/domain/user/entity.go`

```go
package user

import (
    "time"
    "github.com/google/uuid"
)

type User struct {
    ID        string    `json:"id" bson:"_id" gorm:"primaryKey"`
    Name      string    `json:"name" bson:"name" gorm:"type:varchar(100);not null"`
    Email     string    `json:"email" bson:"email" gorm:"type:varchar(100);unique;not null"`
    CreatedAt time.Time `json:"created_at" bson:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" bson:"updated_at" gorm:"autoUpdateTime"`
}

func NewUser(name, email string) *User {
    now := time.Now()
    return &User{
        ID:        uuid.New().String(),
        Name:      name,
        Email:     email,
        CreatedAt: now,
        UpdatedAt: now,
    }
}

func (User) TableName() string {
    return "users"
}
```

#### Step 2: Define Repository Interface (Port)

**File**: `internal/domain/user/repository.go`

```go
package user

import "context"

type Repository interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id string) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id string) error
}
```

#### Step 3: Create DTOs

**File**: `internal/application/dto/user_dto.go`

```go
package dto

type CreateUserRequest struct {
    Name  string `json:"name" validate:"required,min=2,max=100"`
    Email string `json:"email" validate:"required,email"`
}

type UserResponse struct {
    ID        string `json:"id"`
    Name      string `json:"name"`
    Email     string `json:"email"`
    CreatedAt string `json:"created_at"`
    UpdatedAt string `json:"updated_at"`
}
```

#### Step 4: Implement Service

**File**: `internal/application/service/user_service.go`

```go
package service

import (
    "context"
    "github.com/bankzxcv/streamproject/internal/application/dto"
    "github.com/bankzxcv/streamproject/internal/domain/user"
    "go.uber.org/zap"
)

type UserService struct {
    repo   user.Repository
    logger *zap.Logger
}

func NewUserService(repo user.Repository, logger *zap.Logger) *UserService {
    return &UserService{repo: repo, logger: logger}
}

func (s *UserService) Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
    // Create domain entity
    u := user.NewUser(req.Name, req.Email)

    // Persist
    if err := s.repo.Create(ctx, u); err != nil {
        return nil, err
    }

    return &dto.UserResponse{
        ID:        u.ID,
        Name:      u.Name,
        Email:     u.Email,
        CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
        UpdatedAt: u.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
    }, nil
}
```

#### Step 5: Implement Repository Adapter (MongoDB Example)

**File**: `internal/infrastructure/persistence/mongodb/user_repository.go`

```go
package mongodb

import (
    "context"
    "github.com/bankzxcv/streamproject/internal/domain/user"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.uber.org/zap"
)

type UserRepository struct {
    collection *mongo.Collection
    logger     *zap.Logger
}

func NewUserRepository(client *Client, logger *zap.Logger) *UserRepository {
    return &UserRepository{
        collection: client.GetCollection("users"),
        logger:     logger,
    }
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
    _, err := r.collection.InsertOne(ctx, u)
    return err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*user.User, error) {
    var u user.User
    err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&u)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            return nil, user.ErrNotFound
        }
        return nil, err
    }
    return &u, nil
}
```

#### Step 6: Create HTTP Handler

**File**: `internal/infrastructure/http/handler/user_handler.go`

```go
package handler

import (
    "net/http"
    "github.com/bankzxcv/streamproject/internal/application/dto"
    "github.com/bankzxcv/streamproject/internal/application/service"
    "github.com/bankzxcv/streamproject/internal/pkg/response"
    "github.com/bankzxcv/streamproject/internal/pkg/validator"
    "go.uber.org/zap"
)

type UserHandler struct {
    service   *service.UserService
    validator *validator.Validator
    logger    *zap.Logger
}

func NewUserHandler(service *service.UserService, validator *validator.Validator, logger *zap.Logger) *UserHandler {
    return &UserHandler{
        service:   service,
        validator: validator,
        logger:    logger,
    }
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateUserRequest

    // Decode and validate
    if err := h.validator.ValidateRequest(r, &req); err != nil {
        response.Error(w, http.StatusBadRequest, err)
        return
    }

    // Call service
    user, err := h.service.Create(r.Context(), &req)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusCreated, user)
}
```

#### Step 7: Wire Everything Together in main.go

```go
// In cmd/api/main.go

// Initialize repository (MongoDB example)
userRepo := mongodb.NewUserRepository(mongoClient, log)

// Initialize service
userService := service.NewUserService(userRepo, log)

// Initialize handler
userHandler := handler.NewUserHandler(userService, valid, log)

// Add to router (in router.go)
api.HandleFunc("/users", userHandler.Create).Methods("POST")
```

---

## Development Workflow

### Reading the Codebase

**Where to start?** Follow this order:

1. **Start with the Domain** (`internal/domain/article/`)
   - Read `entity.go` to understand the business entity
   - Read `repository.go` to see what operations are needed

2. **Understand Use Cases** (`internal/application/service/article_service.go`)
   - See how business logic is orchestrated

3. **Check the Adapters**
   - HTTP: `internal/infrastructure/http/handler/article_handler.go`
   - Database: `internal/infrastructure/persistence/*/article_repository.go`

4. **See How It's Wired** (`cmd/api/main.go`)
   - See dependency injection in action

### Common Tasks

#### Task 1: Add a New Endpoint

Example: Add a "publish article" endpoint

1. **Add method to entity** (`internal/domain/article/entity.go`):
```go
func (a *Article) Publish() {
    a.Status = "published"
    a.UpdatedAt = time.Now()
}
```

2. **Add method to service** (`internal/application/service/article_service.go`):
```go
func (s *ArticleService) Publish(ctx context.Context, id string) error {
    art, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }

    art.Publish()

    return s.repo.Update(ctx, art)
}
```

3. **Add handler** (`internal/infrastructure/http/handler/article_handler.go`):
```go
func (h *ArticleHandler) Publish(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]

    if err := h.service.Publish(r.Context(), id); err != nil {
        response.Error(w, http.StatusInternalServerError, err)
        return
    }

    response.Success(w, http.StatusOK, map[string]string{
        "message": "Article published successfully",
    })
}
```

4. **Add route** (`internal/infrastructure/http/router.go`):
```go
api.HandleFunc("/articles/{id}/publish", cfg.ArticleHandler.Publish).Methods("POST")
```

#### Task 2: Add Custom Validation

Example: Add a custom validator for article status

1. **Create validator** (`internal/pkg/validator/custom.go`):
```go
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

2. **Register validator** (`internal/pkg/validator/validator.go`):
```go
v.RegisterValidation("article_status", articleStatus)
```

3. **Use in DTO** (`internal/application/dto/article_dto.go`):
```go
type CreateArticleRequest struct {
    Status string `json:"status" validate:"required,article_status"`
}
```

---

## Testing

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test -v ./internal/domain/article/...

# Run tests with race detection
go test -race ./...
```

### Writing Tests

#### Domain Layer Tests

Example: Testing Article entity

**File**: `internal/domain/article/entity_test.go`

```go
package article_test

import (
    "testing"
    "github.com/bankzxcv/streamproject/internal/domain/article"
)

func TestNewArticle(t *testing.T) {
    art := article.NewArticle("Test Title", "Test Content", "author@example.com", "draft")

    if art.ID == "" {
        t.Error("Expected ID to be generated")
    }

    if art.Status != "draft" {
        t.Errorf("Expected status to be 'draft', got '%s'", art.Status)
    }
}

func TestArticle_Publish(t *testing.T) {
    art := article.NewArticle("Test", "Content", "author@example.com", "draft")

    art.Publish()

    if art.Status != "published" {
        t.Errorf("Expected status to be 'published', got '%s'", art.Status)
    }
}
```

#### Service Layer Tests

Use mocks for repository:

```go
type mockArticleRepo struct {
    createFunc func(context.Context, *article.Article) error
}

func (m *mockArticleRepo) Create(ctx context.Context, art *article.Article) error {
    if m.createFunc != nil {
        return m.createFunc(ctx, art)
    }
    return nil
}

func TestArticleService_Create(t *testing.T) {
    // Mock repository
    repo := &mockArticleRepo{
        createFunc: func(ctx context.Context, art *article.Article) error {
            return nil
        },
    }

    // Create service
    logger, _ := zap.NewDevelopment()
    service := service.NewArticleService(repo, logger)

    // Test
    req := &dto.CreateArticleRequest{
        Title:   "Test Article",
        Content: "Test Content",
        Author:  "test@example.com",
        Status:  "draft",
    }

    resp, err := service.Create(context.Background(), req)

    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }

    if resp.Title != "Test Article" {
        t.Errorf("Expected title 'Test Article', got '%s'", resp.Title)
    }
}
```

---

## Production Deployment

### Building for Production

```bash
# Build binary
make build

# Binary location: ./bin/boilerplate-api
```

### Environment Configuration

Create a production config or use environment variables:

```bash
# Production environment variables
export APP_SERVER_HOST=0.0.0.0
export APP_SERVER_PORT=8080
export APP_DATABASE_DRIVER=postgres
export APP_DATABASE_HOST=prod-postgres.example.com
export APP_DATABASE_PORT=5432
export APP_DATABASE_USERNAME=produser
export APP_DATABASE_PASSWORD=securepassword
export APP_DATABASE_DATABASE=production_db
export APP_LOGGER_LEVEL=info
export APP_LOGGER_DEVELOPMENT=false
```

### Systemd Service

**File**: `/etc/systemd/system/boilerplate-api.service`

```ini
[Unit]
Description=Boilerplate API
After=network.target

[Service]
Type=simple
User=api
WorkingDirectory=/opt/boilerplate-api
ExecStart=/opt/boilerplate-api/bin/boilerplate-api
Restart=always
RestartSec=10

# Environment
Environment="APP_LOGGER_LEVEL=info"
Environment="APP_DATABASE_DRIVER=postgres"
EnvironmentFile=/opt/boilerplate-api/.env

[Install]
WantedBy=multi-user.target
```

Start the service:
```bash
sudo systemctl enable boilerplate-api
sudo systemctl start boilerplate-api
sudo systemctl status boilerplate-api
```

### Docker Deployment

**Dockerfile**:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /boilerplate-api ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /boilerplate-api .
COPY config/ ./config/

EXPOSE 8080
CMD ["./boilerplate-api"]
```

Build and run:
```bash
docker build -t boilerplate-api .
docker run -p 8080:8080 --env-file .env boilerplate-api
```

---

## Additional Resources

### Documentation

- [ARCHITECTURE_GUIDE.md](docs/ARCHITECTURE_GUIDE.md) - Deep dive into hexagonal architecture
- [DATABASE_GUIDE.md](docs/DATABASE_GUIDE.md) - Complete database guide
- [WORKFLOW_TUTORIAL.md](docs/WORKFLOW_TUTORIAL.md) - Step-by-step tutorials
- [WEBSOCKET_GUIDE.md](docs/WEBSOCKET_GUIDE.md) - WebSocket implementation
- [QUICK_START.md](docs/QUICK_START.md) - Quick reference
- [VALIDATION.md](docs/VALIDATION.md) - Validation documentation

### External Resources

- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/) - Original article by Alistair Cockburn
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html) - Uncle Bob's Clean Architecture
- [Go Best Practices](https://golang.org/doc/effective_go) - Effective Go
- [GORM Documentation](https://gorm.io/docs/) - GORM ORM
- [MongoDB Go Driver](https://www.mongodb.com/docs/drivers/go/current/) - Official MongoDB driver

### Community

- **Issues**: Report bugs or request features on GitHub
- **Discussions**: Ask questions in GitHub Discussions
- **Contributing**: See CONTRIBUTING.md for guidelines

---

## Makefile Reference

```bash
make help           # Show all commands
make deps           # Download dependencies
make build          # Build the application
make run            # Run the application
make run-mongodb    # Run with MongoDB
make run-postgres   # Run with PostgreSQL
make run-mysql      # Run with MySQL
make test           # Run tests
make test-coverage  # Run tests with coverage
make fmt            # Format code
make vet            # Run go vet
make lint           # Run linter
make clean          # Clean build artifacts
make docker-up      # Start all databases
make docker-down    # Stop all databases
make docker-logs    # View database logs
make db-mongodb     # Start MongoDB only
make db-postgres    # Start PostgreSQL only
make db-mysql       # Start MySQL only
```

---

## License

This project is licensed under the MIT License.

---

## Acknowledgments

- **Hexagonal Architecture** by Alistair Cockburn
- **Clean Architecture** by Robert C. Martin
- **Go Community** for excellent libraries and tools

---

**Made with ❤️ for learning and production use**

For questions or issues, please open a GitHub issue or discussion.
