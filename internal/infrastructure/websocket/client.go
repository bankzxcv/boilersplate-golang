package websocket

import (
	"encoding/json"
	"time"

	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	ws "github.com/gorilla/websocket"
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
	maxMessageSize = 8192 // 8KB

	// Send buffer size
	sendBufferSize = 256
)

// Client represents a WebSocket client connection
type Client struct {
	// Unique client identifier
	id string

	// The WebSocket connection
	conn *ws.Conn

	// Hub instance
	hub *Hub

	// Buffered channel of outbound messages
	send chan *websocket.Message

	// Logger
	logger *zap.Logger
}

// NewClient creates a new WebSocket client
func NewClient(id string, conn *ws.Conn, hub *Hub, logger *zap.Logger) *Client {
	return &Client{
		id:     id,
		conn:   conn,
		hub:    hub,
		send:   make(chan *websocket.Message, sendBufferSize),
		logger: logger,
	}
}

// GetID returns the client ID
func (c *Client) GetID() string {
	return c.id
}

// Send sends a message to the client
func (c *Client) Send(message *websocket.Message) error {
	select {
	case c.send <- message:
		return nil
	default:
		return ws.ErrCloseSent
	}
}

// Close closes the client connection
func (c *Client) Close() error {
	return c.conn.Close()
}

// IsConnected returns whether the client is connected
func (c *Client) IsConnected() bool {
	return c.conn != nil
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if ws.IsUnexpectedCloseError(err, ws.CloseGoingAway, ws.CloseAbnormalClosure) {
				c.logger.Error("WebSocket read error",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
			}
			break
		}

		// Parse message
		var msg websocket.Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			c.logger.Warn("Failed to parse message",
				zap.String("client_id", c.id),
				zap.Error(err),
			)
			continue
		}

		c.logger.Debug("Received message from client",
			zap.String("client_id", c.id),
			zap.String("type", string(msg.Type)),
		)

		// Handle ping messages
		if msg.Type == websocket.MessageTypePing {
			pongMsg := websocket.NewMessage(websocket.MessageTypePong, map[string]string{
				"message": "pong",
			})
			c.send <- pongMsg
			continue
		}

		// Echo back to all clients (can be customized based on message type)
		c.hub.Broadcast(&msg)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				c.conn.WriteMessage(ws.CloseMessage, []byte{})
				return
			}

			// Write message as JSON
			if err := c.conn.WriteJSON(message); err != nil {
				c.logger.Error("Failed to write message",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
				return
			}

			c.logger.Debug("Sent message to client",
				zap.String("client_id", c.id),
				zap.String("type", string(message.Type)),
			)

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(ws.PingMessage, nil); err != nil {
				c.logger.Debug("Failed to send ping",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
				return
			}
		}
	}
}

// Start starts the client's read and write pumps
func (c *Client) Start() {
	go c.writePump()
	go c.readPump()
}
