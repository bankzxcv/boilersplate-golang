package websocket

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ws "github.com/gorilla/websocket"
	"go.uber.org/zap"
)

func TestHandler_NewHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)
	handler := NewHandler(hub, logger)

	if handler == nil {
		t.Fatal("NewHandler() returned nil")
	}

	if handler.hub != hub {
		t.Error("handler.hub is not set correctly")
	}

	if handler.logger != logger {
		t.Error("handler.logger is not set correctly")
	}
}

func TestHandler_GetHub(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)
	handler := NewHandler(hub, logger)

	if got := handler.GetHub(); got != hub {
		t.Error("GetHub() did not return the correct hub")
	}
}

func TestHandler_ServeWS(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)

	// Start hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	handler := NewHandler(hub, logger)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(handler.ServeWS))
	defer server.Close()

	// Convert http:// to ws://
	url := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect to WebSocket
	client, _, err := ws.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	// Give time for connection to be established
	time.Sleep(50 * time.Millisecond)

	// Check that client count increased
	if count := hub.GetClientCount(); count != 1 {
		t.Errorf("Expected 1 client, got %d", count)
	}

	// Try to read welcome message
	client.SetReadDeadline(time.Now().Add(1 * time.Second))
	var msg map[string]interface{}
	if err := client.ReadJSON(&msg); err != nil {
		t.Logf("Note: Could not read welcome message (expected in some cases): %v", err)
	} else {
		t.Logf("Received message: %+v", msg)
	}
}

func TestHandler_ServeWS_InvalidUpgrade(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(logger)
	handler := NewHandler(hub, logger)

	// Create a regular HTTP request (not WebSocket upgrade)
	req := httptest.NewRequest("GET", "/ws", nil)
	w := httptest.NewRecorder()

	// Should fail to upgrade
	handler.ServeWS(w, req)

	// Check that no client was added
	if count := hub.GetClientCount(); count != 0 {
		t.Errorf("Expected 0 clients after failed upgrade, got %d", count)
	}
}
