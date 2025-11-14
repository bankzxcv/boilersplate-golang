package service

import (
	"context"

	"github.com/bankzxcv/streamproject/internal/domain/websocket"
	"go.uber.org/zap"
)

// WebSocketService handles WebSocket business logic
type WebSocketService struct {
	hub    websocket.Hub
	logger *zap.Logger
}

// NewWebSocketService creates a new WebSocket service
func NewWebSocketService(hub websocket.Hub, logger *zap.Logger) *WebSocketService {
	return &WebSocketService{
		hub:    hub,
		logger: logger,
	}
}

// BroadcastEvent broadcasts an event to all connected clients
func (s *WebSocketService) BroadcastEvent(ctx context.Context, event *websocket.Event) error {
	s.logger.Info("Broadcasting event",
		zap.String("type", string(event.Type)),
		zap.Int("clients", s.hub.GetClientCount()),
	)

	message := event.ToMessage()
	s.hub.Broadcast(message)

	return nil
}

// BroadcastMessage broadcasts a message to all connected clients
func (s *WebSocketService) BroadcastMessage(ctx context.Context, messageType websocket.MessageType, payload interface{}) error {
	s.logger.Info("Broadcasting message",
		zap.String("type", string(messageType)),
		zap.Int("clients", s.hub.GetClientCount()),
	)

	message := websocket.NewMessage(messageType, payload)
	s.hub.Broadcast(message)

	return nil
}

// BroadcastToClients broadcasts a message to specific clients
func (s *WebSocketService) BroadcastToClients(ctx context.Context, clientIDs []string, messageType websocket.MessageType, payload interface{}) error {
	s.logger.Info("Broadcasting to specific clients",
		zap.String("type", string(messageType)),
		zap.Int("target_clients", len(clientIDs)),
	)

	message := websocket.NewMessage(messageType, payload)
	s.hub.BroadcastToClients(clientIDs, message)

	return nil
}

// GetClientCount returns the number of connected clients
func (s *WebSocketService) GetClientCount() int {
	return s.hub.GetClientCount()
}

// GetHub returns the hub instance
func (s *WebSocketService) GetHub() websocket.Hub {
	return s.hub
}
