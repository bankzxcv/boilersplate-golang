# WebSocket Quick Start Guide

Get up and running with WebSocket in 5 minutes!

## Prerequisites

- Go 1.21+
- Node.js (for frontend)
- Running database (MongoDB, PostgreSQL, or MySQL)

## Backend Quick Start

### 1. Build and Run

```bash
cd /home/user/boilersplate-golang

# Update dependencies
go mod tidy

# Build
go build -o bin/api cmd/api/main.go

# Run
./bin/api
```

The WebSocket endpoint will be available at: `ws://localhost:8080/api/v1/ws`

### 2. Test with wscat

```bash
# Install wscat
npm install -g wscat

# Connect
wscat -c ws://localhost:8080/api/v1/ws

# You should receive a connection message:
# < {"type":"system.connected","payload":{"client_id":"...","message":"Connected to WebSocket server"},...}

# Send a ping
> {"type":"system.ping","payload":{"message":"hello"}}

# Receive pong
# < {"type":"system.pong","payload":{"message":"pong"},...}
```

### 3. Create an Article and Watch Event

In another terminal:

```bash
# Create an article
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -d '{
    "title": "WebSocket Test",
    "content": "Testing real-time updates",
    "author": "John Doe",
    "status": "draft"
  }'
```

In your wscat terminal, you'll receive:
```json
{
  "type": "article.created",
  "payload": {
    "id": "...",
    "title": "WebSocket Test",
    "content": "Testing real-time updates",
    "author": "John Doe",
    "status": "draft",
    "created_at": "...",
    "updated_at": "..."
  },
  "timestamp": "..."
}
```

## Frontend Quick Start

### 1. Basic Usage with Hook

```tsx
import { useWebSocket } from '@/lib/hooks/useWebSocket';

function MyComponent() {
  const { isConnected, subscribe } = useWebSocket({
    autoConnect: true,
    debug: true,
  });

  useEffect(() => {
    const unsubscribe = subscribe('article.created', (article) => {
      console.log('New article:', article);
    });
    return unsubscribe;
  }, [subscribe]);

  return <div>Connected: {isConnected ? '✅' : '❌'}</div>;
}
```

### 2. Real-time Article List

```tsx
import { useState, useEffect } from 'react';
import { useWebSocket } from '@/lib/hooks/useWebSocket';

function ArticleList() {
  const [articles, setArticles] = useState([]);
  const { subscribe } = useWebSocket({ autoConnect: true });

  useEffect(() => {
    const unsubscribers = [
      subscribe('article.created', (article) => {
        setArticles(prev => [article, ...prev]);
      }),
      subscribe('article.updated', (article) => {
        setArticles(prev =>
          prev.map(a => a.id === article.id ? article : a)
        );
      }),
      subscribe('article.deleted', ({ id }) => {
        setArticles(prev => prev.filter(a => a.id !== id));
      }),
    ];

    return () => unsubscribers.forEach(unsub => unsub());
  }, [subscribe]);

  return (
    <ul>
      {articles.map(article => (
        <li key={article.id}>{article.title}</li>
      ))}
    </ul>
  );
}
```

### 3. Use the Demo Component

```tsx
import WebSocketDemo from '@/components/WebSocketDemo';

function App() {
  return <WebSocketDemo />;
}
```

## Testing

### Run Tests

```bash
# Backend tests
go test ./internal/infrastructure/websocket/... -v
go test ./internal/domain/websocket/... -v

# All tests
go test ./... -v
```

### Manual Integration Test

1. **Start server:**
   ```bash
   go run cmd/api/main.go
   ```

2. **Open browser console:**
   ```javascript
   const ws = new WebSocket('ws://localhost:8080/api/v1/ws');
   ws.onmessage = (e) => console.log(JSON.parse(e.data));
   ```

3. **Create article via API:**
   ```bash
   curl -X POST http://localhost:8080/api/v1/articles \
     -H "Content-Type: application/json" \
     -d '{"title":"Test","content":"Test","author":"John","status":"draft"}'
   ```

4. **Watch event in console** (should appear instantly!)

## Common Operations

### Broadcasting Custom Events

```go
// In your service
message := websocket.NewMessage(
    websocket.MessageTypeArticleCreated,
    responseData,
)
s.hub.Broadcast(message)
```

### Subscribing to Multiple Events

```tsx
const { subscribe } = useWebSocket();

useEffect(() => {
  const unsubs = [
    subscribe('article.created', handleCreate),
    subscribe('article.updated', handleUpdate),
    subscribe('article.deleted', handleDelete),
  ];
  return () => unsubs.forEach(u => u());
}, [subscribe]);
```

### Sending Messages from Frontend

```tsx
const { send } = useWebSocket();

const sendPing = () => {
  send('system.ping', { message: 'hello' });
};
```

## Event Types Reference

| Event | When | Payload |
|-------|------|---------|
| `article.created` | Article created | Full article object |
| `article.updated` | Article updated | Full article object |
| `article.deleted` | Article deleted | `{ id: string }` |
| `item.created` | Item created | Full item object |
| `item.updated` | Item updated | Full item object |
| `item.deleted` | Item deleted | `{ id: string }` |
| `system.connected` | Client connects | Connection info |
| `system.ping` | Heartbeat | Ping data |
| `system.pong` | Heartbeat response | Pong data |

## Troubleshooting

### Problem: Can't connect

**Check:**
- Is server running? `curl http://localhost:8080/api/v1/health`
- Correct URL? Should be `ws://` not `http://`
- Firewall blocking?

### Problem: Not receiving events

**Check:**
- Connected? Check `isConnected` status
- Event type correct? Check for typos
- Server logs? Look for broadcast confirmation

### Problem: Connection keeps dropping

**Check:**
- Network stable?
- Check server logs for errors
- Increase reconnect attempts:
  ```tsx
  useWebSocket({
    maxReconnectAttempts: 20,
    reconnectInterval: 3000,
  })
  ```

## Next Steps

1. ✅ Complete Quick Start
2. Read full documentation: `/docs/WEBSOCKET_IMPLEMENTATION.md`
3. Check examples in `/docs/WEBSOCKET_GUIDE.md`
4. Review demo component: `/frontend/src/components/WebSocketDemo.tsx`
5. Implement in your application!

## Production Checklist

Before deploying to production:

- [ ] Add authentication to WebSocket endpoint
- [ ] Configure proper CORS origins
- [ ] Use WSS (secure WebSocket) with TLS
- [ ] Set up monitoring and metrics
- [ ] Configure load balancer (sticky sessions)
- [ ] Test under load
- [ ] Set up error alerting
- [ ] Document event contracts

## Need Help?

- **Documentation:** `/docs/WEBSOCKET_IMPLEMENTATION.md`
- **Guide:** `/docs/WEBSOCKET_GUIDE.md`
- **Examples:** Check test files and demo component
- **Architecture:** See hexagonal architecture section

---

**You're all set!** 🚀

Start the server, connect a client, create an article, and watch the magic happen in real-time!
