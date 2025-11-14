# WebSocket Implementation

Complete WebSocket implementation for real-time bidirectional communication following hexagonal architecture principles.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Components](#components)
- [Usage](#usage)
- [Testing](#testing)
- [API Reference](#api-reference)
- [Examples](#examples)
- [Production Considerations](#production-considerations)

---

## Overview

This implementation provides a production-ready WebSocket system that:

- Follows hexagonal architecture (ports and adapters pattern)
- Supports real-time bidirectional communication
- Includes automatic reconnection and heartbeat
- Broadcasts events for articles and items (create, update, delete)
- Provides type-safe TypeScript client
- Includes comprehensive testing

### Features

- **Hub Pattern**: Centralized management of WebSocket connections
- **Auto-reconnect**: Client automatically reconnects on connection loss
- **Heartbeat**: Ping/pong mechanism to detect dead connections
- **Broadcasting**: Send messages to all clients or specific clients
- **Event System**: Type-safe event handling for different message types
- **Graceful Shutdown**: Clean disconnection of all clients on server shutdown
- **React Integration**: Custom hooks for easy WebSocket usage in React

---

## Architecture

### Hexagonal Architecture Layers

```
┌─────────────────────────────────────────────────────────────┐
│                  INFRASTRUCTURE LAYER                        │
│                                                              │
│  ┌──────────────┐      ┌──────────────┐                     │
│  │  HTTP        │      │  WebSocket   │                     │
│  │  Handler     │      │  Hub/Client  │                     │
│  └──────┬───────┘      └──────┬───────┘                     │
└─────────┼──────────────────────┼───────────────────────────┘
          │                      │
          │                      │
┌─────────▼──────────────────────▼───────────────────────────┐
│                  APPLICATION LAYER                           │
│  ┌──────────────────────────────────────────────┐           │
│  │  Article/Item Services                       │           │
│  │  - Business Logic                            │           │
│  │  - Broadcast Events via Hub                  │           │
│  └──────────────────────────────────────────────┘           │
└───────────┬──────────────────────────────────────────────────┘
            │
┌───────────▼──────────────────────────────────────────────────┐
│                  DOMAIN LAYER                                 │
│  ┌──────────────────────────────────────────────┐            │
│  │  WebSocket Entities                          │            │
│  │  - Message, Event, Client Interface, Hub Interface        │
│  └──────────────────────────────────────────────┘            │
└─────────────────────────────────────────────────────────────┘
```

### Data Flow

```
1. Client connects to /api/v1/ws
   ↓
2. Handler upgrades HTTP → WebSocket
   ↓
3. Client registered with Hub
   ↓
4. Article/Item service performs action (create/update/delete)
   ↓
5. Service broadcasts event via Hub
   ↓
6. Hub sends message to all connected clients
   ↓
7. Frontend receives and processes message
```

---

## Components

### Backend Components

#### Domain Layer

**`/internal/domain/websocket/message.go`**
- Defines message types and structure
- Message entity with type, payload, timestamp
- Message type constants (article.*, item.*, system.*)

**`/internal/domain/websocket/client.go`**
- Client and Hub interfaces
- Defines contract for WebSocket operations

**`/internal/domain/websocket/event.go`**
- Event entity for domain events
- Conversion between events and messages

#### Application Layer

**`/internal/application/service/websocket_service.go`**
- WebSocket business logic
- Broadcasting methods
- Client count tracking

#### Infrastructure Layer

**`/internal/infrastructure/websocket/hub.go`**
- Hub implementation (manages all clients)
- Registration/unregistration of clients
- Message broadcasting
- Graceful shutdown

**`/internal/infrastructure/websocket/client.go`**
- Client implementation
- Read/write pumps (goroutines)
- Ping/pong heartbeat
- Message handling

**`/internal/infrastructure/websocket/handler.go`**
- HTTP to WebSocket upgrade
- Client creation and registration
- Connection logging

### Frontend Components

**`/frontend/src/lib/websocket/client.ts`**
- WebSocket client class
- Auto-reconnect logic
- Event subscription system
- Type-safe message handling

**`/frontend/src/lib/hooks/useWebSocket.ts`**
- React hook for WebSocket
- Connection status management
- Event subscription
- Message sending

**`/frontend/src/components/WebSocketDemo.tsx`**
- Demo component
- Real-time article/item updates
- Event log
- Connection status indicator

---

## Usage

### Backend Usage

#### Initialize WebSocket Hub

In `cmd/api/main.go`:

```go
// Initialize WebSocket hub
wsHub := websocket.NewHub(log)

// Start hub in goroutine
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
go wsHub.Run(ctx)

// Initialize services with hub
articleService := service.NewArticleService(articleRepo, log, wsHub)
itemService := service.NewItemService(itemRepo, log, wsHub)

// Initialize WebSocket handler
wsHandler := websocket.NewHandler(wsHub, log)
```

#### Broadcast Events from Service

```go
// In ArticleService.Create()
if s.hub != nil {
    response := s.toResponse(art)
    message := websocket.NewMessage(websocket.MessageTypeArticleCreated, response)
    s.hub.Broadcast(message)
    s.logger.Info("Broadcasted article.created event", zap.String("id", art.ID))
}
```

### Frontend Usage

#### Basic WebSocket Connection

```typescript
import { useWebSocket } from '@/lib/hooks/useWebSocket';

function MyComponent() {
  const { isConnected, subscribe, send } = useWebSocket({
    autoConnect: true,
    debug: true,
  });

  useEffect(() => {
    const unsubscribe = subscribe('article.created', (article) => {
      console.log('New article:', article);
    });
    return unsubscribe;
  }, [subscribe]);

  return <div>Connected: {isConnected ? 'Yes' : 'No'}</div>;
}
```

#### Using the WebSocket Client Directly

```typescript
import { createWebSocketClient, getWebSocketUrl } from '@/lib/websocket';

const client = createWebSocketClient({
  url: getWebSocketUrl(),
  reconnectInterval: 5000,
  maxReconnectAttempts: 10,
  debug: true,
});

client.on('article.created', (article) => {
  console.log('Article created:', article);
});

client.connect();
```

---

## Testing

### Backend Tests

Run tests:

```bash
cd /home/user/boilersplate-golang
go test ./internal/infrastructure/websocket/... -v
go test ./internal/domain/websocket/... -v
```

Test coverage:

```bash
go test ./internal/infrastructure/websocket/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Manual Testing with wscat

Install wscat:

```bash
npm install -g wscat
```

Connect and test:

```bash
# Connect to WebSocket
wscat -c ws://localhost:8080/api/v1/ws

# Send a ping
> {"type":"system.ping","payload":{"message":"hello"}}

# You should receive a pong response and any broadcast messages
```

### Testing with Browser Console

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws');

ws.onopen = () => {
  console.log('Connected');
  ws.send(JSON.stringify({
    type: 'system.ping',
    payload: { message: 'hello' }
  }));
};

ws.onmessage = (event) => {
  console.log('Received:', JSON.parse(event.data));
};

ws.onerror = (error) => {
  console.error('Error:', error);
};

ws.onclose = () => {
  console.log('Disconnected');
};
```

### Integration Testing

1. Start the backend server
2. Open the WebSocket Demo page in browser
3. In another terminal, create an article:

```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Article",
    "content": "This is a test",
    "author": "John Doe",
    "status": "draft",
    "tags": ["test"]
  }'
```

4. Watch the article appear in real-time on the WebSocket Demo page

---

## API Reference

### Message Types

#### Article Events
- `article.created` - New article created
- `article.updated` - Article updated
- `article.deleted` - Article deleted
- `article.published` - Article published

#### Item Events
- `item.created` - New item created
- `item.updated` - Item updated
- `item.deleted` - Item deleted

#### System Events
- `system.connected` - Client connected
- `system.disconnected` - Client disconnected
- `system.ping` - Ping from client
- `system.pong` - Pong response
- `system.error` - Error message

### Message Format

```json
{
  "type": "article.created",
  "payload": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "New Article",
    "content": "Article content",
    "author": "John Doe",
    "status": "draft",
    "tags": ["technology"],
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### WebSocket Endpoint

```
ws://localhost:8080/api/v1/ws
```

### Backend API

#### Hub Interface

```go
type Hub interface {
    Register(client Client)
    Unregister(client Client)
    Broadcast(message *Message)
    BroadcastToClients(clientIDs []string, message *Message)
    GetClientCount() int
    Run(ctx context.Context)
    Shutdown() error
}
```

#### Client Interface

```go
type Client interface {
    GetID() string
    Send(message *Message) error
    Close() error
    IsConnected() bool
}
```

### Frontend API

#### WebSocketClient Class

```typescript
class WebSocketClient {
  connect(): void
  disconnect(): void
  send<T>(type: MessageType, payload: T): void
  on<T>(eventType: MessageType, callback: EventCallback<T>): () => void
  off<T>(eventType: string, callback: EventCallback<T>): void
  isConnected(): boolean
  getReadyState(): number | undefined
}
```

#### useWebSocket Hook

```typescript
interface UseWebSocketReturn {
  isConnected: boolean
  connectionStatus: ConnectionStatus
  lastMessage: WebSocketMessage | null
  send: <T>(type: MessageType, payload: T) => void
  connect: () => void
  disconnect: () => void
  subscribe: <T>(eventType: MessageType, callback: EventCallback<T>) => () => void
}
```

---

## Examples

### Example 1: Real-time Article List

```tsx
import { useState, useEffect } from 'react';
import { useWebSocket } from '@/lib/hooks/useWebSocket';
import { Article } from '@/lib/websocket/types';

export function ArticleList() {
  const [articles, setArticles] = useState<Article[]>([]);
  const { subscribe } = useWebSocket({ autoConnect: true });

  useEffect(() => {
    const unsubscribers = [
      subscribe('article.created', (article: Article) => {
        setArticles(prev => [article, ...prev]);
      }),
      subscribe('article.updated', (article: Article) => {
        setArticles(prev =>
          prev.map(a => a.id === article.id ? article : a)
        );
      }),
      subscribe('article.deleted', (data: { id: string }) => {
        setArticles(prev => prev.filter(a => a.id !== data.id));
      }),
    ];

    return () => {
      unsubscribers.forEach(unsub => unsub());
    };
  }, [subscribe]);

  return (
    <div>
      <h2>Articles</h2>
      <ul>
        {articles.map(article => (
          <li key={article.id}>{article.title}</li>
        ))}
      </ul>
    </div>
  );
}
```

### Example 2: Connection Status Indicator

```tsx
import { useWebSocket } from '@/lib/hooks/useWebSocket';

export function ConnectionIndicator() {
  const { isConnected, connectionStatus } = useWebSocket();

  return (
    <div className="flex items-center gap-2">
      <div className={`w-3 h-3 rounded-full ${
        isConnected ? 'bg-green-500' : 'bg-red-500'
      }`} />
      <span>
        {isConnected ? 'Connected' : 'Disconnected'}
      </span>
      {connectionStatus.reconnecting && (
        <span className="text-yellow-600">
          Reconnecting... ({connectionStatus.reconnectAttempts})
        </span>
      )}
    </div>
  );
}
```

### Example 3: Sending Custom Messages

```tsx
import { useWebSocket } from '@/lib/hooks/useWebSocket';

export function PingButton() {
  const { send, isConnected } = useWebSocket();

  const handlePing = () => {
    send('system.ping', { message: 'Hello, server!' });
  };

  return (
    <button
      onClick={handlePing}
      disabled={!isConnected}
      className="px-4 py-2 bg-blue-500 text-white rounded"
    >
      Send Ping
    </button>
  );
}
```

---

## Production Considerations

### Security

1. **Authentication**: Add token-based authentication to WebSocket connections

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

    // Continue with connection...
}
```

2. **Origin Validation**: Update CORS settings in production

```go
var upgrader = ws.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        origin := r.Header.Get("Origin")
        return origin == "https://yourdomain.com"
    },
}
```

### Scalability

1. **Redis Pub/Sub**: For horizontal scaling across multiple servers

```go
// Publish to Redis for other servers
func (h *Hub) Broadcast(message *Message) {
    // Broadcast to local clients
    h.broadcast <- message

    // Publish to Redis for other servers
    data, _ := json.Marshal(message)
    h.redis.Publish(ctx, "websocket:events", data)
}
```

2. **Load Balancing**: Use sticky sessions or Redis for state sharing

### Monitoring

1. **Metrics**: Add Prometheus metrics

```go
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
```

2. **Logging**: Ensure proper logging for debugging

### Performance

1. **Message Buffer Size**: Tune buffer sizes based on load

```go
const (
    sendBufferSize = 256  // Adjust based on message frequency
    maxMessageSize = 8192 // Adjust based on message size
)
```

2. **Client Limits**: Set maximum client connections

```go
if hub.GetClientCount() >= maxClients {
    http.Error(w, "Too many connections", http.StatusServiceUnavailable)
    return
}
```

### Reliability

1. **Heartbeat**: Already implemented with ping/pong
2. **Graceful Shutdown**: Already implemented
3. **Error Recovery**: Already implemented with auto-reconnect

---

## Troubleshooting

### Connection Issues

**Problem**: WebSocket connection fails

**Solutions**:
- Check that server is running
- Verify WebSocket URL is correct
- Check browser console for errors
- Ensure firewall allows WebSocket connections

### Messages Not Received

**Problem**: Client doesn't receive broadcast messages

**Solutions**:
- Check that client is connected (`isConnected` is true)
- Verify event type matches exactly
- Check server logs for broadcast confirmation
- Ensure message is being sent from service

### High Memory Usage

**Problem**: Server memory keeps growing

**Solutions**:
- Check for client leaks (clients not being unregistered)
- Tune buffer sizes
- Implement client limits
- Monitor with profiling tools

---

## Related Documentation

- [WEBSOCKET_GUIDE.md](WEBSOCKET_GUIDE.md) - Comprehensive guide and tutorial
- [ARCHITECTURE_GUIDE.md](ARCHITECTURE_GUIDE.md) - Architecture details
- [README.md](../README.md) - Main project documentation

---

## Changelog

### Version 1.0.0 (2024-11-14)

- Initial WebSocket implementation
- Hub pattern for connection management
- Auto-reconnect and heartbeat
- Article and item event broadcasting
- TypeScript client with React hooks
- Comprehensive testing
- Production-ready features

---

## License

This implementation follows the same license as the main project.
