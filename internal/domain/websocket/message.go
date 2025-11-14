package websocket

import "time"

// MessageType represents the type of WebSocket message
type MessageType string

const (
	// Article events
	MessageTypeArticleCreated   MessageType = "article.created"
	MessageTypeArticleUpdated   MessageType = "article.updated"
	MessageTypeArticleDeleted   MessageType = "article.deleted"
	MessageTypeArticlePublished MessageType = "article.published"

	// Item events
	MessageTypeItemCreated MessageType = "item.created"
	MessageTypeItemUpdated MessageType = "item.updated"
	MessageTypeItemDeleted MessageType = "item.deleted"

	// System events
	MessageTypeConnected    MessageType = "system.connected"
	MessageTypeDisconnected MessageType = "system.disconnected"
	MessageTypePing         MessageType = "system.ping"
	MessageTypePong         MessageType = "system.pong"
	MessageTypeError        MessageType = "system.error"
)

// Message represents a WebSocket message
type Message struct {
	Type      MessageType `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewMessage creates a new WebSocket message
func NewMessage(messageType MessageType, payload interface{}) *Message {
	return &Message{
		Type:      messageType,
		Payload:   payload,
		Timestamp: time.Now(),
	}
}

// IsValid checks if the message is valid
func (m *Message) IsValid() bool {
	return m.Type != "" && m.Payload != nil
}
