package websocket

import (
	"context"
	"sync"

	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	"go.uber.org/zap"
)

// Hub manages WebSocket connections and message broadcasting
type Hub struct {
	// Registered clients mapped by client ID
	clients map[string]*Client

	// Broadcast channel for messages to all clients
	broadcast chan *websocket.Message

	// Register channel for new clients
	register chan *Client

	// Unregister channel for disconnecting clients
	unregister chan *Client

	// Mutex for thread-safe client map access
	mu sync.RWMutex

	// Logger
	logger *zap.Logger

	// Context for shutdown
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHub creates a new WebSocket hub
func NewHub(logger *zap.Logger) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan *websocket.Message, 256),
		register:   make(chan *Client, 16),
		unregister: make(chan *Client, 16),
		logger:     logger,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Run starts the hub's main event loop
func (h *Hub) Run(ctx context.Context) {
	h.logger.Info("WebSocket hub started")

	for {
		select {
		case <-ctx.Done():
			h.logger.Info("WebSocket hub shutting down")
			h.shutdown()
			return

		case <-h.ctx.Done():
			h.logger.Info("WebSocket hub context cancelled")
			return

		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.id] = client
			clientCount := len(h.clients)
			h.mu.Unlock()

			h.logger.Info("Client registered",
				zap.String("client_id", client.id),
				zap.Int("total_clients", clientCount),
			)

			// Send connection confirmation
			welcomeMsg := websocket.NewMessage(websocket.MessageTypeConnected, map[string]interface{}{
				"client_id": client.id,
				"message":   "Connected to WebSocket server",
			})
			client.send <- welcomeMsg

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.id]; ok {
				delete(h.clients, client.id)
				close(client.send)
				clientCount := len(h.clients)
				h.mu.Unlock()

				h.logger.Info("Client unregistered",
					zap.String("client_id", client.id),
					zap.Int("remaining_clients", clientCount),
				)
			} else {
				h.mu.Unlock()
			}

		case message := <-h.broadcast:
			h.mu.RLock()
			for _, client := range h.clients {
				select {
				case client.send <- message:
					// Message sent successfully
				default:
					// Client's send buffer is full, skip
					h.logger.Warn("Client send buffer full, message dropped",
						zap.String("client_id", client.id),
						zap.String("message_type", string(message.Type)),
					)
				}
			}
			h.mu.RUnlock()

			h.logger.Debug("Message broadcasted",
				zap.String("type", string(message.Type)),
				zap.Int("clients", len(h.clients)),
			)
		}
	}
}

// Register registers a new client
func (h *Hub) Register(client websocket.Client) {
	if wsClient, ok := client.(*Client); ok {
		h.register <- wsClient
	}
}

// Unregister unregisters a client
func (h *Hub) Unregister(client websocket.Client) {
	if wsClient, ok := client.(*Client); ok {
		h.unregister <- wsClient
	}
}

// Broadcast broadcasts a message to all connected clients
func (h *Hub) Broadcast(message *websocket.Message) {
	select {
	case h.broadcast <- message:
		// Message queued successfully
	default:
		h.logger.Warn("Broadcast channel full, message dropped",
			zap.String("type", string(message.Type)),
		)
	}
}

// BroadcastToClients broadcasts a message to specific clients
func (h *Hub) BroadcastToClients(clientIDs []string, message *websocket.Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, clientID := range clientIDs {
		if client, ok := h.clients[clientID]; ok {
			select {
			case client.send <- message:
				// Message sent successfully
			default:
				h.logger.Warn("Client send buffer full, message dropped",
					zap.String("client_id", clientID),
					zap.String("message_type", string(message.Type)),
				)
			}
		}
	}
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Shutdown gracefully shuts down the hub
func (h *Hub) Shutdown() error {
	h.logger.Info("Shutting down WebSocket hub")
	h.cancel()
	return nil
}

// shutdown closes all client connections
func (h *Hub) shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		close(client.send)
		client.conn.Close()
	}
	h.clients = make(map[string]*Client)

	h.logger.Info("All WebSocket connections closed")
}
