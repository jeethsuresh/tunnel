package party

import (
	"testing"
	"time"
)

func TestNewRoom(t *testing.T) {
	roomID := "test-room"
	room := NewRoom(roomID)

	if room == nil {
		t.Fatal("NewRoom returned nil")
	}
	if room.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room.ID)
	}
	if room.Participants == nil {
		t.Fatal("Room participants map is nil")
	}
	if room.Messages == nil {
		t.Fatal("Room messages slice is nil")
	}
	if room.CreatedAt.IsZero() {
		t.Error("Room CreatedAt should be set")
	}
}

func TestAddParticipant(t *testing.T) {
	room := NewRoom("test-room")
	participant := NewParticipant("user1", "User One", "test-room", nil)

	room.AddParticipant(participant)

	if room.ParticipantCount() != 1 {
		t.Errorf("Expected 1 participant, got %d", room.ParticipantCount())
	}

	retrieved := room.GetParticipant("user1")
	if retrieved == nil {
		t.Error("Participant should be retrievable after adding")
	}
	if retrieved.ID != "user1" {
		t.Errorf("Expected participant ID user1, got %s", retrieved.ID)
	}
}

func TestRemoveParticipant(t *testing.T) {
	room := NewRoom("test-room")
	participant := NewParticipant("user1", "User One", "test-room", nil)

	room.AddParticipant(participant)
	room.RemoveParticipant("user1")

	if room.ParticipantCount() != 0 {
		t.Errorf("Expected 0 participants, got %d", room.ParticipantCount())
	}

	retrieved := room.GetParticipant("user1")
	if retrieved != nil {
		t.Error("Participant should be nil after removal")
	}
}

func TestGetParticipants(t *testing.T) {
	room := NewRoom("test-room")
	participant1 := NewParticipant("user1", "User One", "test-room", nil)
	participant2 := NewParticipant("user2", "User Two", "test-room", nil)

	room.AddParticipant(participant1)
	room.AddParticipant(participant2)

	participants := room.GetParticipants()
	if len(participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(participants))
	}

	if participants["user1"] == nil || participants["user2"] == nil {
		t.Error("All participants should be present in the map")
	}
}

func TestBroadcastMessage(t *testing.T) {
	room := NewRoom("test-room")
	msg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")

	room.BroadcastMessage(msg)

	messages := room.GetRecentMessages(10)
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	if messages[0].Content != "Hello" {
		t.Errorf("Expected message content 'Hello', got '%s'", messages[0].Content)
	}
}

func TestGetRecentMessages(t *testing.T) {
	room := NewRoom("test-room")

	// Add multiple messages
	for i := 0; i < 5; i++ {
		msg := NewTextMessage("msg", "Message", "user1", "User One", "test-room")
		room.BroadcastMessage(msg)
	}

	// Test getting all messages
	messages := room.GetRecentMessages(10)
	if len(messages) != 5 {
		t.Errorf("Expected 5 messages, got %d", len(messages))
	}

	// Test getting limited messages
	messages = room.GetRecentMessages(3)
	if len(messages) != 3 {
		t.Errorf("Expected 3 messages, got %d", len(messages))
	}
}

func TestMessageHistoryLimit(t *testing.T) {
	room := NewRoom("test-room")

	// Add more than 100 messages
	for i := 0; i < 150; i++ {
		msg := NewTextMessage("msg", "Message", "user1", "User One", "test-room")
		room.BroadcastMessage(msg)
	}

	// Should only keep last 100 messages
	if len(room.Messages) != 100 {
		t.Errorf("Expected 100 messages in history, got %d", len(room.Messages))
	}
}

func TestIsEmpty(t *testing.T) {
	room := NewRoom("test-room")

	if !room.IsEmpty() {
		t.Error("New room should be empty")
	}

	participant := NewParticipant("user1", "User One", "test-room", nil)
	room.AddParticipant(participant)

	if room.IsEmpty() {
		t.Error("Room with participant should not be empty")
	}

	room.RemoveParticipant("user1")

	if !room.IsEmpty() {
		t.Error("Room should be empty after removing all participants")
	}
}

func TestLastActivity(t *testing.T) {
	room := NewRoom("test-room")
	initialActivity := room.LastActivity()

	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	participant := NewParticipant("user1", "User One", "test-room", nil)
	room.AddParticipant(participant)

	if !room.LastActivity().After(initialActivity) {
		t.Error("LastActivity should be updated when participant is added")
	}
}