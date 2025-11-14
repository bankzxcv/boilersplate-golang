package websocket

import "context"

// Client represents a WebSocket client interface
type Client interface {
	// GetID returns the client ID
	GetID() string

	// Send sends a message to the client
	Send(message *Message) error

	// Close closes the client connection
	Close() error

	// IsConnected returns whether the client is connected
	IsConnected() bool
}

// Hub represents a WebSocket hub interface
type Hub interface {
	// Register registers a new client
	Register(client Client)

	// Unregister unregisters a client
	Unregister(client Client)

	// Broadcast broadcasts a message to all clients
	Broadcast(message *Message)

	// BroadcastToClients broadcasts a message to specific clients
	BroadcastToClients(clientIDs []string, message *Message)

	// GetClientCount returns the number of connected clients
	GetClientCount() int

	// Run starts the hub
	Run(ctx context.Context)

	// Shutdown gracefully shuts down the hub
	Shutdown() error
}
