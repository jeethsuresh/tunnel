package party

import (
	"testing"
	"time"
)

func TestNewParticipant(t *testing.T) {
	id := "user1"
	name := "User One"
	roomID := "test-room"

	participant := NewParticipant(id, name, roomID, nil)

	if participant == nil {
		t.Fatal("NewParticipant returned nil")
	}
	if participant.ID != id {
		t.Errorf("Expected ID %s, got %s", id, participant.ID)
	}
	if participant.Name != name {
		t.Errorf("Expected name %s, got %s", name, participant.Name)
	}
	if participant.RoomID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, participant.RoomID)
	}
	if participant.JoinedAt.IsZero() {
		t.Error("JoinedAt should be set")
	}
}

func TestParticipantSendMessage(t *testing.T) {
	participant := NewParticipant("user1", "User One", "test-room", nil)
	msg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")

	// Test sending message without WebSocket connection (should not error)
	err := participant.SendMessage(msg)
	if err != nil {
		t.Errorf("SendMessage should not error when no connection: %v", err)
	}
}

func TestParticipantClose(t *testing.T) {
	participant := NewParticipant("user1", "User One", "test-room", nil)

	// Test closing without WebSocket connection (should not error)
	err := participant.Close()
	if err != nil {
		t.Errorf("Close should not error when no connection: %v", err)
	}
}

func TestParticipantJoinedAt(t *testing.T) {
	before := time.Now()
	participant := NewParticipant("user1", "User One", "test-room", nil)
	after := time.Now()

	if participant.JoinedAt.Before(before) || participant.JoinedAt.After(after) {
		t.Error("JoinedAt should be set to current time")
	}
}

func TestParticipantStatus(t *testing.T) {
	participant := NewParticipant("user1", "User One", "test-room", nil)

	// Test initial status
	if participant.Status != "online" {
		t.Errorf("Expected initial status 'online', got '%s'", participant.Status)
	}

	// Test typing status
	participant.SetTyping(true)
	if !participant.IsTyping {
		t.Error("Expected IsTyping to be true")
	}
	if participant.GetDisplayStatus() != "typing" {
		t.Errorf("Expected display status 'typing', got '%s'", participant.GetDisplayStatus())
	}

	// Test typing expiration
	participant.TypingTime = time.Now().Add(-5 * time.Second) // 5 seconds ago
	if !participant.IsTypingExpired() {
		t.Error("Expected typing to be expired")
	}

	// Test stop typing
	participant.SetTyping(false)
	if participant.IsTyping {
		t.Error("Expected IsTyping to be false")
	}
	if participant.GetDisplayStatus() != "online" {
		t.Errorf("Expected display status 'online', got '%s'", participant.GetDisplayStatus())
	}
}

func TestParticipantUpdateLastSeen(t *testing.T) {
	participant := NewParticipant("user1", "User One", "test-room", nil)
	
	// Set status to offline
	participant.Status = "offline"
	originalLastSeen := participant.LastSeen
	
	// Wait a bit and update
	time.Sleep(10 * time.Millisecond)
	participant.UpdateLastSeen()
	
	// Should update last seen and status
	if !participant.LastSeen.After(originalLastSeen) {
		t.Error("LastSeen should be updated")
	}
	if participant.Status != "online" {
		t.Errorf("Expected status to be updated to 'online', got '%s'", participant.Status)
	}
}