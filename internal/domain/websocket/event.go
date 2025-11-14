package websocket

import "time"

// Event represents a domain event that can be broadcast via WebSocket
type Event struct {
	ID        string      `json:"id"`
	Type      MessageType `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
	UserID    string      `json:"user_id,omitempty"`
}

// NewEvent creates a new event
func NewEvent(eventType MessageType, data interface{}) *Event {
	return &Event{
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// ToMessage converts an event to a WebSocket message
func (e *Event) ToMessage() *Message {
	return &Message{
		Type:      e.Type,
		Payload:   e.Data,
		Timestamp: e.Timestamp,
	}
}
