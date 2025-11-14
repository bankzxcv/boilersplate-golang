# WebSocket Guide

## Table of Contents

- [Introduction](#introduction)
- [WebSocket in Hexagonal Architecture](#websocket-in-hexagonal-architecture)
- [Use Cases](#use-cases)
- [Implementation Example](#implementation-example)
- [Hub Pattern](#hub-pattern)
- [Complete Implementation](#complete-implementation)
- [Client Integration](#client-integration)
- [Testing WebSockets](#testing-websockets)
- [Production Considerations](#production-considerations)

---

## Introduction

WebSockets provide **real-time, bidirectional communication** between client and server. Unlike HTTP (request-response), WebSocket maintains a persistent connection that allows both client and server to send messages at any time.

### Why WebSockets?

**Use Cases**:
- Real-time notifications
- Live chat applications
- Collaborative editing
- Live dashboards
- Real-time updates for articles/comments
- Stock price updates
- Game servers

**Benefits**:
- ✅ Low latency (no HTTP overhead)
- ✅ Bidirectional communication
- ✅ Efficient (one connection, many messages)
- ✅ Server can push to client

---

## WebSocket in Hexagonal Architecture

WebSocket is another **adapter** (infrastructure layer) that talks to your application core.

```
┌─────────────────────────────────────────────────────────────┐
│                INFRASTRUCTURE LAYER                          │
│                                                              │
│  ┌──────────────┐      ┌──────────────┐                     │
│  │  HTTP        │      │  WebSocket   │                     │
│  │  Adapter     │      │  Adapter     │                     │
│  └──────┬───────┘      └──────┬───────┘                     │
└─────────┼──────────────────────┼───────────────────────────┘
          │                      │
          │                      │
┌─────────▼──────────────────────▼───────────────────────────┐
│                APPLICATION LAYER                             │
│  ┌──────────────────────────────────────────────┐           │
│  │  Services (Article, Comment, Notification)   │           │
│  └──────────────────────────────────────────────┘           │
└───────────┬──────────────────────────────────────────────────┘
            │
┌───────────▼──────────────────────────────────────────────────┐
│                DOMAIN LAYER                                   │
│  ┌──────────────────────────────────────────────┐            │
│  │  Entities, Business Logic, Repository Ports   │            │
│  └──────────────────────────────────────────────┘            │
└─────────────────────────────────────────────────────────────┘
```

**Key Points**:
- WebSocket is in **infrastructure layer** (like HTTP)
- Business logic remains in **domain/application layers**
- Services can trigger WebSocket broadcasts
- WebSocket handler can call services

---

## Use Cases

Let's implement a real-world use case: **Real-time Article Updates**

### Scenario
When an article is created, updated, or published, notify all connected clients in real-time.

### Flow

```
1. User A creates article via HTTP POST
   ↓
2. ArticleService.Create() is called
   ↓
3. Article is saved to database
   ↓
4. Service broadcasts "article created" event
   ↓
5. WebSocket Hub receives event
   ↓
6. Hub sends message to all connected clients
   ↓
7. User B's browser receives update in real-time
```

---

## Implementation Example

### Architecture Overview

```
┌──────────────────────────────────────────────────────────────┐
│  WebSocket Architecture                                       │
└──────────────────────────────────────────────────────────────┘

Client 1 ──┐
           │
Client 2 ──┼──▶ WebSocket Handler ──▶ Hub ──▶ Event Broadcaster
           │                           │
Client 3 ──┘                           │
                                       ▼
                            ┌──────────────────────┐
                            │  Application Service │
                            │  - onCreate()        │
                            │  - onUpdate()        │
                            │  - hub.Broadcast()   │
                            └──────────────────────┘
```

---

## Hub Pattern

The **Hub** manages all WebSocket connections and broadcasts messages.

### Hub Implementation

**File**: `internal/infrastructure/websocket/hub.go`

```go
package websocket

import (
    "sync"
)

// Message represents a WebSocket message
type Message struct {
    Type    string      `json:"type"`    // "article.created", "article.updated", etc.
    Payload interface{} `json:"payload"` // The actual data
}

// Client represents a WebSocket client
type Client struct {
    ID   string
    Hub  *Hub
    Conn *websocket.Conn
    Send chan Message
}

// Hub maintains active clients and broadcasts messages
type Hub struct {
    // Registered clients
    clients map[*Client]bool

    // Inbound messages from clients
    broadcast chan Message

    // Register requests from clients
    register chan *Client

    // Unregister requests from clients
    unregister chan *Client

    // Mutex for thread-safety
    mu sync.RWMutex
}

// NewHub creates a new Hub
func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan Message),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

// Run starts the hub
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.Send)
            }
            h.mu.Unlock()

        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.Send <- message:
                default:
                    // Client's send buffer is full, close it
                    close(client.Send)
                    delete(h.clients, client)
                }
            }
            h.mu.RUnlock()
        }
    }
}

// Broadcast sends a message to all connected clients
func (h *Hub) Broadcast(messageType string, payload interface{}) {
    message := Message{
        Type:    messageType,
        Payload: payload,
    }
    h.broadcast <- message
}

// ClientCount returns the number of connected clients
func (h *Hub) ClientCount() int {
    h.mu.RLock()
    defer h.mu.RUnlock()
    return len(h.clients)
}
```

### Client Implementation

**File**: `internal/infrastructure/websocket/client.go`

```go
package websocket

import (
    "time"

    "github.com/gorilla/websocket"
    "go.uber.org/zap"
)

const (
    // Time allowed to write a message to the peer
    writeWait = 10 * time.Second

    // Time allowed to read the next pong message from the peer
    pongWait = 60 * time.Second

    // Send pings to peer with this period (must be less than pongWait)
    pingPeriod = (pongWait * 9) / 10

    // Maximum message size allowed from peer
    maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        // In production, validate the origin!
        return true
    },
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump(logger *zap.Logger) {
    defer func() {
        c.Hub.unregister <- c
        c.Conn.Close()
    }()

    c.Conn.SetReadLimit(maxMessageSize)
    c.Conn.SetReadDeadline(time.Now().Add(pongWait))
    c.Conn.SetPongHandler(func(string) error {
        c.Conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })

    for {
        var msg Message
        err := c.Conn.ReadJSON(&msg)
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                logger.Error("WebSocket error", zap.Error(err))
            }
            break
        }

        // Handle incoming message from client
        logger.Info("Received message from client",
            zap.String("client_id", c.ID),
            zap.String("type", msg.Type),
        )

        // You can process client messages here
        // For now, just echo back
        c.Hub.Broadcast(msg.Type, msg.Payload)
    }
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump(logger *zap.Logger) {
    ticker := time.NewTicker(pingPeriod)
    defer func() {
        ticker.Stop()
        c.Conn.Close()
    }()

    for {
        select {
        case message, ok := <-c.Send:
            c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
            if !ok {
                // Hub closed the channel
                c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }

            err := c.Conn.WriteJSON(message)
            if err != nil {
                logger.Error("Failed to write message", zap.Error(err))
                return
            }

        case <-ticker.C:
            c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
            if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}
```

### WebSocket Handler

**File**: `internal/infrastructure/websocket/handler.go`

```go
package websocket

import (
    "net/http"

    "github.com/google/uuid"
    "go.uber.org/zap"
)

type Handler struct {
    hub    *Hub
    logger *zap.Logger
}

func NewHandler(hub *Hub, logger *zap.Logger) *Handler {
    return &Handler{
        hub:    hub,
        logger: logger,
    }
}

// ServeWS handles websocket requests from the peer
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
    // Upgrade HTTP connection to WebSocket
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        h.logger.Error("Failed to upgrade connection", zap.Error(err))
        return
    }

    // Create new client
    client := &Client{
        ID:   uuid.New().String(),
        Hub:  h.hub,
        Conn: conn,
        Send: make(chan Message, 256),
    }

    // Register client
    client.Hub.register <- client

    h.logger.Info("New WebSocket client connected",
        zap.String("client_id", client.ID),
        zap.Int("total_clients", h.hub.ClientCount()),
    )

    // Start client goroutines
    go client.writePump(h.logger)
    go client.readPump(h.logger)
}
```

---

## Complete Implementation

### Step 1: Create WebSocket Package

Create directory:
```bash
mkdir -p internal/infrastructure/websocket
```

Create the files mentioned above:
- `hub.go`
- `client.go`
- `handler.go`

### Step 2: Update Service to Broadcast Events

**File**: `internal/application/service/article_service.go`

Add hub to service:
```go
import (
    "github.com/bankzxcv/streamproject/internal/infrastructure/websocket"
)

type ArticleService struct {
    repo   article.Repository
    logger *zap.Logger
    hub    *websocket.Hub  // Add this
}

func NewArticleService(repo article.Repository, logger *zap.Logger, hub *websocket.Hub) *ArticleService {
    return &ArticleService{
        repo:   repo,
        logger: logger,
        hub:    hub,
    }
}
```

Update `Create` method to broadcast:
```go
func (s *ArticleService) Create(ctx context.Context, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
    s.logger.Info("Creating article", zap.String("title", req.Title))

    // Create domain entity
    art := article.NewArticle(req.Title, req.Content, req.Author, req.Status)
    if req.Tags != nil {
        art.Tags = req.Tags
    }

    // Persist
    if err := s.repo.Create(ctx, art); err != nil {
        s.logger.Error("Failed to create article", zap.Error(err))
        return nil, fmt.Errorf("failed to create article: %w", err)
    }

    s.logger.Info("Article created successfully", zap.String("id", art.ID))

    // Broadcast to WebSocket clients
    if s.hub != nil {
        response := s.toResponse(art)
        s.hub.Broadcast("article.created", response)
        s.logger.Info("Broadcasted article.created event", zap.String("id", art.ID))
    }

    return s.toResponse(art), nil
}
```

Update `Update` method:
```go
func (s *ArticleService) Update(ctx context.Context, id string, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
    // ... existing update logic ...

    // Broadcast update
    if s.hub != nil {
        response := s.toResponse(art)
        s.hub.Broadcast("article.updated", response)
    }

    return s.toResponse(art), nil
}
```

Update `Publish` method:
```go
func (s *ArticleService) Publish(ctx context.Context, id string) (*dto.ArticleResponse, error) {
    // ... existing publish logic ...

    // Broadcast publish
    if s.hub != nil {
        response := s.toResponse(art)
        s.hub.Broadcast("article.published", response)
    }

    return s.toResponse(art), nil
}
```

### Step 3: Wire Everything in main.go

**File**: `cmd/api/main.go`

```go
import (
    // ... existing imports ...
    "github.com/bankzxcv/streamproject/internal/infrastructure/websocket"
)

func main() {
    // ... existing setup ...

    // Initialize WebSocket hub
    hub := websocket.NewHub()
    go hub.Run()  // Start hub in goroutine

    log.Info("WebSocket hub started")

    // Initialize services WITH hub
    articleService := service.NewArticleService(articleRepo, log, hub)
    itemService := service.NewItemService(itemRepo, log)

    // Initialize WebSocket handler
    wsHandler := websocket.NewHandler(hub, log)

    // Initialize HTTP handlers
    healthHandler := handler.NewHealthHandler()
    articleHandler := handler.NewArticleHandler(articleService, valid, log)
    itemHandler := handler.NewItemHandler(itemService, valid, log)

    // Create router
    router := httpServer.NewRouter(httpServer.RouterConfig{
        HealthHandler:  healthHandler,
        ArticleHandler: articleHandler,
        ItemHandler:    itemHandler,
        WSHandler:      wsHandler,  // Add WebSocket handler
        Logger:         log,
    })

    // ... rest of main ...
}
```

### Step 4: Add WebSocket Route

**File**: `internal/infrastructure/http/router.go`

Update `RouterConfig`:
```go
type RouterConfig struct {
    HealthHandler  *handler.HealthHandler
    ArticleHandler *handler.ArticleHandler
    ItemHandler    *handler.ItemHandler
    WSHandler      *websocket.Handler  // Add this
    Logger         *zap.Logger
}
```

Add route:
```go
// WebSocket endpoint
api.HandleFunc("/ws", cfg.WSHandler.ServeWS)
```

### Step 5: Install WebSocket Package

```bash
go get github.com/gorilla/websocket
```

---

## Client Integration

### JavaScript Client Example

**File**: `frontend/lib/websocket.js`

```javascript
class WebSocketClient {
  constructor(url) {
    this.url = url;
    this.ws = null;
    this.reconnectInterval = 5000;
    this.listeners = {};
  }

  connect() {
    console.log(`Connecting to ${this.url}...`);

    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log('WebSocket connected');
      this.emit('connected');
    };

    this.ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data);
        console.log('Received message:', message);

        // Emit event to listeners
        if (this.listeners[message.type]) {
          this.listeners[message.type].forEach(callback => {
            callback(message.payload);
          });
        }

        // Also emit to 'message' listeners
        this.emit('message', message);
      } catch (error) {
        console.error('Failed to parse message:', error);
      }
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      this.emit('error', error);
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      this.emit('disconnected');

      // Reconnect after interval
      setTimeout(() => {
        console.log('Reconnecting...');
        this.connect();
      }, this.reconnectInterval);
    };
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  send(type, payload) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const message = { type, payload };
      this.ws.send(JSON.stringify(message));
    } else {
      console.error('WebSocket is not connected');
    }
  }

  on(eventType, callback) {
    if (!this.listeners[eventType]) {
      this.listeners[eventType] = [];
    }
    this.listeners[eventType].push(callback);
  }

  off(eventType, callback) {
    if (this.listeners[eventType]) {
      this.listeners[eventType] = this.listeners[eventType].filter(
        cb => cb !== callback
      );
    }
  }

  emit(eventType, data) {
    if (this.listeners[eventType]) {
      this.listeners[eventType].forEach(callback => callback(data));
    }
  }
}

// Usage
const ws = new WebSocketClient('ws://localhost:8080/api/v1/ws');
ws.connect();

// Listen for article created events
ws.on('article.created', (article) => {
  console.log('New article created:', article);
  // Update UI
  updateArticleList(article);
});

// Listen for article updated events
ws.on('article.updated', (article) => {
  console.log('Article updated:', article);
  // Update UI
  refreshArticle(article);
});

// Listen for connection status
ws.on('connected', () => {
  console.log('Connected to server!');
  showConnectedIndicator();
});

ws.on('disconnected', () => {
  console.log('Disconnected from server');
  showDisconnectedIndicator();
});
```

### React Hook Example

**File**: `frontend/lib/hooks/useWebSocket.ts`

```typescript
import { useEffect, useRef, useState } from 'react';

interface Message {
  type: string;
  payload: any;
}

export function useWebSocket(url: string) {
  const [isConnected, setIsConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState<Message | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const listenersRef = useRef<Map<string, Set<Function>>>(new Map());

  useEffect(() => {
    const ws = new WebSocket(url);

    ws.onopen = () => {
      console.log('WebSocket connected');
      setIsConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const message: Message = JSON.parse(event.data);
        console.log('Received:', message);
        setLastMessage(message);

        // Call registered listeners
        const listeners = listenersRef.current.get(message.type);
        if (listeners) {
          listeners.forEach(callback => callback(message.payload));
        }
      } catch (error) {
        console.error('Failed to parse message:', error);
      }
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      setIsConnected(false);

      // Reconnect after 5 seconds
      setTimeout(() => {
        console.log('Reconnecting...');
        // Trigger reconnection by updating state
      }, 5000);
    };

    wsRef.current = ws;

    return () => {
      ws.close();
    };
  }, [url]);

  const send = (type: string, payload: any) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type, payload }));
    }
  };

  const on = (eventType: string, callback: Function) => {
    if (!listenersRef.current.has(eventType)) {
      listenersRef.current.set(eventType, new Set());
    }
    listenersRef.current.get(eventType)!.add(callback);

    // Return cleanup function
    return () => {
      listenersRef.current.get(eventType)?.delete(callback);
    };
  };

  return { isConnected, lastMessage, send, on };
}

// Usage in component
function ArticleList() {
  const [articles, setArticles] = useState([]);
  const { isConnected, on } = useWebSocket('ws://localhost:8080/api/v1/ws');

  useEffect(() => {
    // Listen for new articles
    const cleanup = on('article.created', (article) => {
      setArticles(prev => [article, ...prev]);
    });

    return cleanup;
  }, [on]);

  return (
    <div>
      <div>Status: {isConnected ? 'Connected' : 'Disconnected'}</div>
      <ul>
        {articles.map(article => (
          <li key={article.id}>{article.title}</li>
        ))}
      </ul>
    </div>
  );
}
```

---

## Testing WebSockets

### Manual Testing with wscat

Install wscat:
```bash
npm install -g wscat
```

Connect to WebSocket:
```bash
wscat -c ws://localhost:8080/api/v1/ws
```

Send message:
```
> {"type":"ping","payload":"hello"}
```

### Testing with cURL (HTTP upgrade)

```bash
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: test" http://localhost:8080/api/v1/ws
```

### Automated Testing

**File**: `internal/infrastructure/websocket/handler_test.go`

```go
package websocket_test

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"

    "github.com/bankzxcv/streamproject/internal/infrastructure/websocket"
    "github.com/gorilla/websocket"
    "go.uber.org/zap"
)

func TestWebSocketConnection(t *testing.T) {
    // Create hub and handler
    hub := websocket.NewHub()
    go hub.Run()

    logger, _ := zap.NewDevelopment()
    handler := websocket.NewHandler(hub, logger)

    // Create test server
    server := httptest.NewServer(http.HandlerFunc(handler.ServeWS))
    defer server.Close()

    // Convert http:// to ws://
    url := "ws" + strings.TrimPrefix(server.URL, "http")

    // Connect to WebSocket
    ws, _, err := websocket.DefaultDialer.Dial(url, nil)
    if err != nil {
        t.Fatalf("Failed to connect: %v", err)
    }
    defer ws.Close()

    // Send message
    msg := websocket.Message{
        Type:    "test",
        Payload: "Hello, WebSocket!",
    }
    if err := ws.WriteJSON(msg); err != nil {
        t.Fatalf("Failed to send message: %v", err)
    }

    // Read message
    var received websocket.Message
    if err := ws.ReadJSON(&received); err != nil {
        t.Fatalf("Failed to read message: %v", err)
    }

    if received.Type != "test" {
        t.Errorf("Expected type 'test', got '%s'", received.Type)
    }
}
```

---

## Production Considerations

### 1. Authentication

Add authentication to WebSocket connections:

```go
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
    // Validate token from query parameter or header
    token := r.URL.Query().Get("token")
    if token == "" {
        http.Error(w, "Missing token", http.StatusUnauthorized)
        return
    }

    // Validate token
    userID, err := h.auth.ValidateToken(token)
    if err != nil {
        http.Error(w, "Invalid token", http.StatusUnauthorized)
        return
    }

    // Upgrade connection
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }

    // Create client with user ID
    client := &Client{
        ID:     uuid.New().String(),
        UserID: userID,  // Add UserID field
        Hub:    h.hub,
        Conn:   conn,
        Send:   make(chan Message, 256),
    }

    // Rest of handler...
}
```

### 2. Rate Limiting

Prevent message spam:

```go
type Client struct {
    // ... existing fields ...
    lastMessageTime time.Time
    messageCount    int
}

func (c *Client) readPump(logger *zap.Logger) {
    // ... existing setup ...

    for {
        // Rate limiting: max 10 messages per second
        now := time.Now()
        if now.Sub(c.lastMessageTime) > time.Second {
            c.messageCount = 0
            c.lastMessageTime = now
        }

        if c.messageCount >= 10 {
            logger.Warn("Rate limit exceeded", zap.String("client_id", c.ID))
            time.Sleep(time.Second)
            continue
        }

        var msg Message
        err := c.Conn.ReadJSON(&msg)
        if err != nil {
            break
        }

        c.messageCount++

        // Process message...
    }
}
```

### 3. Broadcast to Specific Clients

Broadcast only to specific users:

```go
// Broadcast to specific user
func (h *Hub) BroadcastToUser(userID string, messageType string, payload interface{}) {
    message := Message{
        Type:    messageType,
        Payload: payload,
    }

    h.mu.RLock()
    defer h.mu.RUnlock()

    for client := range h.clients {
        if client.UserID == userID {
            select {
            case client.Send <- message:
            default:
                close(client.Send)
                delete(h.clients, client)
            }
        }
    }
}
```

### 4. Message Persistence

Store messages for offline users:

```go
func (s *ArticleService) Create(ctx context.Context, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
    // ... create article ...

    // Broadcast to online users
    if s.hub != nil {
        response := s.toResponse(art)
        s.hub.Broadcast("article.created", response)
    }

    // Store notification for offline users
    notification := &Notification{
        Type:      "article.created",
        Payload:   s.toResponse(art),
        CreatedAt: time.Now(),
    }
    s.notificationRepo.Create(ctx, notification)

    return s.toResponse(art), nil
}
```

### 5. Horizontal Scaling

For multiple servers, use Redis Pub/Sub:

```go
// Use Redis to broadcast across servers
func (h *Hub) Broadcast(messageType string, payload interface{}) {
    message := Message{
        Type:    messageType,
        Payload: payload,
    }

    // Publish to local clients
    h.broadcast <- message

    // Publish to Redis for other servers
    h.redis.Publish("websocket:broadcast", message)
}

// Subscribe to Redis
func (h *Hub) subscribeRedis() {
    pubsub := h.redis.Subscribe("websocket:broadcast")
    defer pubsub.Close()

    for msg := range pubsub.Channel() {
        var message Message
        json.Unmarshal([]byte(msg.Payload), &message)

        // Broadcast to local clients
        h.broadcast <- message
    }
}
```

### 6. Monitoring

Add metrics:

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    wsConnections = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "websocket_connections_total",
        Help: "Total number of WebSocket connections",
    })

    wsMessagesSent = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "websocket_messages_sent_total",
        Help: "Total number of messages sent",
    })
)

func init() {
    prometheus.MustRegister(wsConnections, wsMessagesSent)
}

func (h *Hub) register(client *Client) {
    h.mu.Lock()
    h.clients[client] = true
    wsConnections.Set(float64(len(h.clients)))
    h.mu.Unlock()
}
```

---

## Summary

You've learned how to:

✅ Implement WebSocket in hexagonal architecture
✅ Create Hub pattern for managing connections
✅ Broadcast real-time events from services
✅ Integrate WebSocket with JavaScript/React
✅ Handle authentication and rate limiting
✅ Scale WebSocket across multiple servers

### Event Types

Common event types to implement:

- `article.created` - New article created
- `article.updated` - Article updated
- `article.published` - Article published
- `article.deleted` - Article deleted
- `comment.created` - New comment on article
- `user.online` - User came online
- `user.offline` - User went offline

### Best Practices

1. ✅ Use Hub pattern to manage connections
2. ✅ Implement graceful shutdown
3. ✅ Add authentication
4. ✅ Rate limit messages
5. ✅ Handle reconnection on client side
6. ✅ Use heartbeat (ping/pong) to detect dead connections
7. ✅ Add monitoring and metrics
8. ✅ Validate messages from clients
9. ✅ Use Redis for horizontal scaling
10. ✅ Store messages for offline users

---

For more information:
- [README.md](/home/user/boilersplate-golang/README.md) - Main documentation
- [ARCHITECTURE_GUIDE.md](ARCHITECTURE_GUIDE.md) - Architecture details
- [WORKFLOW_TUTORIAL.md](WORKFLOW_TUTORIAL.md) - Step-by-step tutorials
- [Gorilla WebSocket Documentation](https://github.com/gorilla/websocket)
