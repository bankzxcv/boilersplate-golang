package websocket

import (
	"context"
	"testing"
	"time"

	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	ws "github.com/gorilla/websocket"
	"go.uber.org/zap"
)

func TestHub_NewHub(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	if hub == nil {
		t.Fatal("NewHub() returned nil")
	}

	if hub.clients == nil {
		t.Error("clients map is nil")
	}

	if hub.broadcast == nil {
		t.Error("broadcast channel is nil")
	}

	if hub.register == nil {
		t.Error("register channel is nil")
	}

	if hub.unregister == nil {
		t.Error("unregister channel is nil")
	}
}

func TestHub_GetClientCount(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	if count := hub.GetClientCount(); count != 0 {
		t.Errorf("GetClientCount() = %d, want 0", count)
	}

	// Create a mock client
	mockConn := &ws.Conn{}
	client := NewClient("test-1", mockConn, hub, logger)
	hub.clients["test-1"] = client

	if count := hub.GetClientCount(); count != 1 {
		t.Errorf("GetClientCount() = %d, want 1", count)
	}
}

func TestHub_Broadcast(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	// Start hub in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	// Give hub time to start
	time.Sleep(10 * time.Millisecond)

	// Test broadcast
	message := websocket.NewMessage(websocket.MessageTypeArticleCreated, map[string]string{
		"id":    "123",
		"title": "Test Article",
	})

	hub.Broadcast(message)

	// Give time for broadcast to be processed
	time.Sleep(10 * time.Millisecond)

	// If we get here without panic, test passes
}

func TestHub_Shutdown(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	// Start hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	// Give hub time to start
	time.Sleep(10 * time.Millisecond)

	// Shutdown
	if err := hub.Shutdown(); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}

	// Give time for shutdown to complete
	time.Sleep(10 * time.Millisecond)
}

func TestHub_RegisterUnregister(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	// Start hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	// Give hub time to start
	time.Sleep(10 * time.Millisecond)

	// Create a mock client
	mockConn := &ws.Conn{}
	client := NewClient("test-1", mockConn, hub, logger)

	// Register
	hub.register <- client
	time.Sleep(10 * time.Millisecond)

	if count := hub.GetClientCount(); count != 1 {
		t.Errorf("After register, GetClientCount() = %d, want 1", count)
	}

	// Unregister
	hub.unregister <- client
	time.Sleep(10 * time.Millisecond)

	if count := hub.GetClientCount(); count != 0 {
		t.Errorf("After unregister, GetClientCount() = %d, want 0", count)
	}
}

func TestHub_BroadcastToClients(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	// Start hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	// Give hub time to start
	time.Sleep(10 * time.Millisecond)

	// Create mock clients
	mockConn1 := &ws.Conn{}
	client1 := NewClient("test-1", mockConn1, hub, logger)
	hub.clients["test-1"] = client1

	mockConn2 := &ws.Conn{}
	client2 := NewClient("test-2", mockConn2, hub, logger)
	hub.clients["test-2"] = client2

	// Broadcast to specific client
	message := websocket.NewMessage(websocket.MessageTypeArticleCreated, map[string]string{
		"id": "123",
	})

	hub.BroadcastToClients([]string{"test-1"}, message)

	// Give time for broadcast to be processed
	time.Sleep(10 * time.Millisecond)

	// If we get here without panic, test passes
}
