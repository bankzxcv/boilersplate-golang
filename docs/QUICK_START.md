# Quick Start Guide

Ultra-concise guide to get you up and running in 5 minutes.

---

## 5-Minute Setup

### 1. Prerequisites

```bash
# Verify installations
go version      # Should be 1.21+
docker --version
docker-compose --version
```

### 2. Install Dependencies

```bash
cd boilersplate-golang
go mod download
```

### 3. Start Database

```bash
# Start all databases
docker-compose up -d

# Or start specific database
docker-compose up -d mongodb    # MongoDB only
docker-compose up -d postgres   # PostgreSQL only
docker-compose up -d mysql      # MySQL only
```

### 4. Configure

```bash
# Copy example config
cp config/config.example.yaml config/config.yaml

# Edit if needed (defaults work with docker-compose)
```

### 5. Run

```bash
# Using Make
make run

# Or specific database
make run-mongodb
make run-postgres
make run-mysql

# Or with Go
go run cmd/api/main.go
```

### 6. Test

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Create article
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{"title":"Test","content":"Hello World!","author":"test@example.com","status":"draft"}'
```

✅ Done! Server running on `http://localhost:8080`

---

## Quick Commands

### Make Commands

```bash
make help           # Show all commands
make deps           # Download dependencies
make build          # Build binary
make run            # Run application
make test           # Run tests
make fmt            # Format code
make docker-up      # Start all databases
make docker-down    # Stop all databases
```

### Database Selection

```bash
make run-mongodb    # Run with MongoDB (port 27017)
make run-postgres   # Run with PostgreSQL (port 5432)
make run-mysql      # Run with MySQL (port 3306)
```

---

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Health
```bash
GET /health
```

### Articles

```bash
# Create
POST /articles
{
  "title": "My Article",
  "content": "Content here...",
  "author": "john@example.com",
  "status": "draft",
  "tags": ["golang"]
}

# List
GET /articles?status=published&limit=10&offset=0

# Get by ID
GET /articles/{id}

# Update
PUT /articles/{id}
{
  "title": "Updated Title",
  "status": "published"
}

# Delete
DELETE /articles/{id}
```

### Items

```bash
# Create
POST /items
{
  "name": "Product",
  "description": "Description",
  "price": 99.99,
  "quantity": 100,
  "sku": "PROD-001",
  "category": "electronics"
}

# List
GET /items?category=electronics&min_price=10&max_price=100

# Get by ID
GET /items/{id}

# Update
PUT /items/{id}
{
  "price": 89.99,
  "quantity": 150
}

# Delete
DELETE /items/{id}
```

---

## Configuration

### Environment Variables

```bash
# Server
export APP_SERVER_HOST=0.0.0.0
export APP_SERVER_PORT=8080

# Database
export APP_DATABASE_DRIVER=mongodb     # mongodb, postgres, mysql
export APP_DATABASE_HOST=localhost
export APP_DATABASE_PORT=27017
export APP_DATABASE_DATABASE=boilerplate
export APP_DATABASE_USERNAME=          # For SQL databases
export APP_DATABASE_PASSWORD=          # For SQL databases

# Logger
export APP_LOGGER_LEVEL=info          # debug, info, warn, error
export APP_LOGGER_DEVELOPMENT=false
```

### Config File (`config/config.yaml`)

```yaml
server:
  host: "0.0.0.0"
  port: 8080

database:
  driver: "mongodb"      # mongodb, postgres, mysql
  host: "localhost"
  port: 27017           # 27017, 5432, 3306
  database: "boilerplate"
  username: ""          # For SQL
  password: ""          # For SQL

logger:
  level: "info"
  development: false
```

---

## Project Structure

```
├── cmd/api/main.go                   # Entry point
├── internal/
│   ├── domain/                       # Business logic (core)
│   │   ├── article/
│   │   │   ├── entity.go            # Article entity
│   │   │   ├── repository.go        # Repository interface (port)
│   │   │   └── errors.go
│   │   └── item/
│   ├── application/                  # Use cases
│   │   ├── service/
│   │   │   ├── article_service.go   # Business workflows
│   │   │   └── item_service.go
│   │   └── dto/                      # Request/Response objects
│   └── infrastructure/               # External systems
│       ├── http/                     # HTTP adapter
│       │   ├── handler/
│       │   ├── middleware/
│       │   └── router.go
│       └── persistence/              # Database adapters
│           ├── mongodb/
│           ├── postgres/
│           └── mysql/
├── config/
│   └── config.yaml
└── docker-compose.yml
```

---

## Common Tasks

### Switch Database

**Edit config**:
```yaml
database:
  driver: "postgres"  # Change from mongodb
  port: 5432
  username: "postgres"
  password: "password"
```

**Restart**:
```bash
make run
```

### Add New Endpoint

1. **Domain**: Add method to entity
2. **Application**: Add method to service
3. **Infrastructure**: Add handler method
4. **Router**: Add route

### View Logs

```bash
# Application logs
go run cmd/api/main.go

# Docker logs
docker logs boilerplate-mongodb
docker logs boilerplate-postgres
docker logs boilerplate-mysql
```

### Database Access

```bash
# MongoDB
docker exec -it boilerplate-mongodb mongosh boilerplate

# PostgreSQL
docker exec -it boilerplate-postgres psql -U postgres -d boilerplate

# MySQL
docker exec -it boilerplate-mysql mysql -u user -ppassword boilerplate
```

---

## Troubleshooting

### Port Already in Use

```bash
# Find process
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Database Connection Failed

```bash
# Check if database is running
docker ps

# Check logs
docker logs boilerplate-mongodb

# Restart database
docker-compose restart mongodb
```

### Cannot Connect to Database

```yaml
# Try 127.0.0.1 instead of localhost
database:
  host: "127.0.0.1"
```

---

## Testing

### Run Tests

```bash
make test
make test-coverage
```

### Test Endpoints

```bash
# Using curl
curl http://localhost:8080/api/v1/health

# Using httpie (install: brew install httpie)
http GET http://localhost:8080/api/v1/articles

# Using Postman
# Import API collection from docs/
```

---

## Architecture Quick Reference

### Layers

1. **Domain** (`internal/domain/`)
   - Business entities
   - Repository interfaces (ports)
   - Business rules

2. **Application** (`internal/application/`)
   - Services (use cases)
   - DTOs
   - Workflows

3. **Infrastructure** (`internal/infrastructure/`)
   - HTTP handlers
   - Database implementations (adapters)
   - External systems

### Dependency Rule

```
Infrastructure → Application → Domain
```

Domain has NO dependencies on other layers.

### Request Flow

```
HTTP Request
    ↓
Router → Middleware → Handler
    ↓
Service
    ↓
Repository (Interface)
    ↓
Database Adapter (MongoDB/PostgreSQL/MySQL)
    ↓
Database
```

---

## Key Files

| File | Purpose |
|------|---------|
| `cmd/api/main.go` | Entry point, DI |
| `internal/domain/article/entity.go` | Business entity |
| `internal/domain/article/repository.go` | Port (interface) |
| `internal/application/service/article_service.go` | Use cases |
| `internal/infrastructure/http/handler/article_handler.go` | HTTP adapter |
| `internal/infrastructure/persistence/mongodb/article_repository.go` | MongoDB adapter |
| `internal/infrastructure/http/router.go` | Routes |
| `config/config.yaml` | Configuration |

---

## Validation Rules

### Article

```go
Title:   required, 3-200 chars
Content: required, 10-10000 chars
Author:  required, valid email
Status:  required, one of: draft, published, archived
Tags:    optional, max 10 tags, each 2-30 chars
```

### Item

```go
Name:        required, 3-200 chars
Description: required, 10-1000 chars
Price:       required, > 0
Quantity:    required, >= 0
SKU:         required, 3-50 chars
Category:    required, 2-50 chars
```

---

## Database Credentials (Docker)

### MongoDB
```
Host: localhost
Port: 27017
Database: boilerplate
Username: (none)
Password: (none)
```

### PostgreSQL
```
Host: localhost
Port: 5432
Database: boilerplate
Username: postgres
Password: password
```

### MySQL
```
Host: localhost
Port: 3306
Database: boilerplate
Username: user
Password: password
Root Password: rootpassword
```

---

## Essential Go Packages

```go
github.com/gorilla/mux                  // HTTP router
go.mongodb.org/mongo-driver             // MongoDB driver
gorm.io/gorm                            // ORM for SQL
go.uber.org/zap                         // Logging
github.com/spf13/viper                  // Configuration
github.com/go-playground/validator/v10  // Validation
github.com/google/uuid                  // UUID generation
```

---

## Next Steps

1. **Explore**: Try all API endpoints with curl
2. **Modify**: Change an article's title and see it update
3. **Switch**: Try switching from MongoDB to PostgreSQL
4. **Add**: Create a new entity following the tutorial
5. **Learn**: Read the full guides:
   - [README.md](/home/user/boilersplate-golang/README.md) - Complete guide
   - [ARCHITECTURE_GUIDE.md](ARCHITECTURE_GUIDE.md) - Architecture deep dive
   - [DATABASE_GUIDE.md](DATABASE_GUIDE.md) - Database details
   - [WORKFLOW_TUTORIAL.md](WORKFLOW_TUTORIAL.md) - Step-by-step tutorials
   - [WEBSOCKET_GUIDE.md](WEBSOCKET_GUIDE.md) - Real-time features

---

## Tips

💡 **Use Make**: `make run` instead of `go run cmd/api/main.go`

💡 **Check Logs**: Always check logs when something fails

💡 **Use Docker**: Databases in Docker are easier than local install

💡 **Environment Variables**: Override config with `APP_*` variables

💡 **Auto Migration**: PostgreSQL/MySQL auto-create tables

💡 **No Migration**: MongoDB doesn't need schema

💡 **Hot Reload**: Use `air` for auto-reload during development:
```bash
go install github.com/cosmtrek/air@latest
air
```

---

## Help & Resources

- **Issues**: Create GitHub issue
- **Docs**: See `/docs` folder
- **Examples**: Check test files (*_test.go)
- **Community**: Join discussions

---

**Happy Coding! 🚀**
