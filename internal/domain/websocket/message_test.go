package websocket

import (
	"testing"
	"time"
)

func TestNewMessage(t *testing.T) {
	payload := map[string]string{"test": "data"}
	msg := NewMessage(MessageTypeArticleCreated, payload)

	if msg == nil {
		t.Fatal("NewMessage() returned nil")
	}

	if msg.Type != MessageTypeArticleCreated {
		t.Errorf("Type = %v, want %v", msg.Type, MessageTypeArticleCreated)
	}

	if msg.Payload == nil {
		t.Error("Payload is nil")
	}

	if msg.Timestamp.IsZero() {
		t.Error("Timestamp is zero")
	}

	// Check timestamp is recent
	if time.Since(msg.Timestamp) > time.Second {
		t.Error("Timestamp is not recent")
	}
}

func TestMessage_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		message *Message
		want    bool
	}{
		{
			name: "valid message",
			message: &Message{
				Type:      MessageTypeArticleCreated,
				Payload:   map[string]string{"id": "123"},
				Timestamp: time.Now(),
			},
			want: true,
		},
		{
			name: "empty type",
			message: &Message{
				Type:      "",
				Payload:   map[string]string{"id": "123"},
				Timestamp: time.Now(),
			},
			want: false,
		},
		{
			name: "nil payload",
			message: &Message{
				Type:      MessageTypeArticleCreated,
				Payload:   nil,
				Timestamp: time.Now(),
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.message.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMessageType_Constants(t *testing.T) {
	tests := []struct {
		name string
		mt   MessageType
		want string
	}{
		{"article.created", MessageTypeArticleCreated, "article.created"},
		{"article.updated", MessageTypeArticleUpdated, "article.updated"},
		{"article.deleted", MessageTypeArticleDeleted, "article.deleted"},
		{"item.created", MessageTypeItemCreated, "item.created"},
		{"item.updated", MessageTypeItemUpdated, "item.updated"},
		{"item.deleted", MessageTypeItemDeleted, "item.deleted"},
		{"system.connected", MessageTypeConnected, "system.connected"},
		{"system.ping", MessageTypePing, "system.ping"},
		{"system.pong", MessageTypePong, "system.pong"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.mt) != tt.want {
				t.Errorf("MessageType = %v, want %v", tt.mt, tt.want)
			}
		})
	}
}
