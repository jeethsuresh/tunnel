package party

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewTextMessage(t *testing.T) {
	id := "msg1"
	content := "Hello World"
	senderID := "user1"
	senderName := "User One"
	roomID := "test-room"

	msg := NewTextMessage(id, content, senderID, senderName, roomID)

	if msg.ID != id {
		t.Errorf("Expected ID %s, got %s", id, msg.ID)
	}
	if msg.Type != TextMessage {
		t.Errorf("Expected type %s, got %s", TextMessage, msg.Type)
	}
	if msg.Content != content {
		t.Errorf("Expected content %s, got %s", content, msg.Content)
	}
	if msg.SenderID != senderID {
		t.Errorf("Expected sender ID %s, got %s", senderID, msg.SenderID)
	}
	if msg.SenderName != senderName {
		t.Errorf("Expected sender name %s, got %s", senderName, msg.SenderName)
	}
	if msg.RoomID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, msg.RoomID)
	}
	if msg.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
}

func TestNewJoinMessage(t *testing.T) {
	msg := NewJoinMessage("msg1", "user1", "User One", "test-room")

	if msg.Type != JoinMessage {
		t.Errorf("Expected type %s, got %s", JoinMessage, msg.Type)
	}
	if msg.Content != "User One joined the room" {
		t.Errorf("Expected join content, got %s", msg.Content)
	}
}

func TestNewLeaveMessage(t *testing.T) {
	msg := NewLeaveMessage("msg1", "user1", "User One", "test-room")

	if msg.Type != LeaveMessage {
		t.Errorf("Expected type %s, got %s", LeaveMessage, msg.Type)
	}
	if msg.Content != "User One left the room" {
		t.Errorf("Expected leave content, got %s", msg.Content)
	}
}

func TestNewWebRTCMessage(t *testing.T) {
	data := map[string]interface{}{"sdp": "test-sdp"}
	
	// Test offer message
	msg := NewWebRTCMessage("msg1", "offer", "user1", "User One", "test-room", data)
	if msg.Type != WebRTCOffer {
		t.Errorf("Expected type %s, got %s", WebRTCOffer, msg.Type)
	}
	if msg.WebRTCData == nil {
		t.Error("WebRTCData should be set")
	}

	// Test answer message
	msg = NewWebRTCMessage("msg1", "answer", "user1", "User One", "test-room", data)
	if msg.Type != WebRTCAnswer {
		t.Errorf("Expected type %s, got %s", WebRTCAnswer, msg.Type)
	}

	// Test candidate message
	msg = NewWebRTCMessage("msg1", "candidate", "user1", "User One", "test-room", data)
	if msg.Type != WebRTCCandidate {
		t.Errorf("Expected type %s, got %s", WebRTCCandidate, msg.Type)
	}

	// Test unknown type (should default to TextMessage)
	msg = NewWebRTCMessage("msg1", "unknown", "user1", "User One", "test-room", data)
	if msg.Type != TextMessage {
		t.Errorf("Expected type %s for unknown WebRTC type, got %s", TextMessage, msg.Type)
	}
}

func TestMessageToJSON(t *testing.T) {
	msg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")

	data, err := msg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	err = json.Unmarshal(data, &parsed)
	if err != nil {
		t.Fatalf("Generated JSON is invalid: %v", err)
	}

	if parsed["id"] != "msg1" {
		t.Errorf("Expected ID msg1 in JSON, got %v", parsed["id"])
	}
	if parsed["content"] != "Hello" {
		t.Errorf("Expected content Hello in JSON, got %v", parsed["content"])
	}
}

func TestFromJSON(t *testing.T) {
	original := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	
	data, err := original.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	parsed, err := FromJSON(data)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if parsed.ID != original.ID {
		t.Errorf("Expected ID %s, got %s", original.ID, parsed.ID)
	}
	if parsed.Content != original.Content {
		t.Errorf("Expected content %s, got %s", original.Content, parsed.Content)
	}
	if parsed.Type != original.Type {
		t.Errorf("Expected type %s, got %s", original.Type, parsed.Type)
	}
}

func TestFromJSONInvalid(t *testing.T) {
	invalidJSON := []byte(`{"invalid": "json"`)
	
	_, err := FromJSON(invalidJSON)
	if err == nil {
		t.Error("FromJSON should fail with invalid JSON")
	}
}

func TestMessageIsValid(t *testing.T) {
	// Valid message
	msg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	if !msg.IsValid() {
		t.Error("Valid message should return true for IsValid")
	}

	// Invalid message - missing ID
	msg.ID = ""
	if msg.IsValid() {
		t.Error("Message without ID should be invalid")
	}

	// Invalid message - missing Type
	msg = NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	msg.Type = ""
	if msg.IsValid() {
		t.Error("Message without Type should be invalid")
	}

	// Invalid message - missing SenderID
	msg = NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	msg.SenderID = ""
	if msg.IsValid() {
		t.Error("Message without SenderID should be invalid")
	}

	// Invalid message - missing RoomID
	msg = NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	msg.RoomID = ""
	if msg.IsValid() {
		t.Error("Message without RoomID should be invalid")
	}
}

func TestMessageTimestamp(t *testing.T) {
	before := time.Now()
	msg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	after := time.Now()

	if msg.Timestamp.Before(before) || msg.Timestamp.After(after) {
		t.Error("Message timestamp should be set to current time")
	}
}

func TestNewParticipantJoinedMessage(t *testing.T) {
	msg := NewParticipantJoinedMessage("join1", "user1", "User One", "test-room", 2)

	if msg.ID != "join1" {
		t.Errorf("Expected ID 'join1', got '%s'", msg.ID)
	}
	if msg.Type != ParticipantJoined {
		t.Errorf("Expected type ParticipantJoined, got %s", msg.Type)
	}
	if msg.SenderID != "user1" {
		t.Errorf("Expected sender ID 'user1', got '%s'", msg.SenderID)
	}
	if msg.SenderName != "User One" {
		t.Errorf("Expected sender name 'User One', got '%s'", msg.SenderName)
	}
	if msg.RoomID != "test-room" {
		t.Errorf("Expected room ID 'test-room', got '%s'", msg.RoomID)
	}
	expectedContent := "User One joined the chat (2 participants)"
	if msg.Content != expectedContent {
		t.Errorf("Expected content '%s', got '%s'", expectedContent, msg.Content)
	}
}

func TestNewParticipantLeftMessage(t *testing.T) {
	msg := NewParticipantLeftMessage("leave1", "user1", "User One", "test-room", 1)

	if msg.ID != "leave1" {
		t.Errorf("Expected ID 'leave1', got '%s'", msg.ID)
	}
	if msg.Type != ParticipantLeft {
		t.Errorf("Expected type ParticipantLeft, got %s", msg.Type)
	}
	if msg.SenderID != "user1" {
		t.Errorf("Expected sender ID 'user1', got '%s'", msg.SenderID)
	}
	if msg.SenderName != "User One" {
		t.Errorf("Expected sender name 'User One', got '%s'", msg.SenderName)
	}
	if msg.RoomID != "test-room" {
		t.Errorf("Expected room ID 'test-room', got '%s'", msg.RoomID)
	}
	expectedContent := "User One left the chat (1 participants remaining)"
	if msg.Content != expectedContent {
		t.Errorf("Expected content '%s', got '%s'", expectedContent, msg.Content)
	}
}

func TestNewParticipantListMessage(t *testing.T) {
	participants := []ParticipantInfo{
		{ID: "user1", Name: "User One", JoinedAt: time.Now(), Status: "online"},
		{ID: "user2", Name: "User Two", JoinedAt: time.Now(), Status: "online"},
	}
	
	msg := NewParticipantListMessage("list1", "test-room", participants)

	if msg.ID != "list1" {
		t.Errorf("Expected ID 'list1', got '%s'", msg.ID)
	}
	if msg.Type != ParticipantList {
		t.Errorf("Expected type ParticipantList, got %s", msg.Type)
	}
	if msg.RoomID != "test-room" {
		t.Errorf("Expected room ID 'test-room', got '%s'", msg.RoomID)
	}
	if msg.ParticipantData == nil {
		t.Error("Expected participant data to be set")
	}
	
	// Check participant data structure
	listData, ok := msg.ParticipantData.(ParticipantListData)
	if !ok {
		t.Error("Expected participant data to be ParticipantListData type")
	}
	if listData.Count != 2 {
		t.Errorf("Expected count 2, got %d", listData.Count)
	}
	if len(listData.Participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(listData.Participants))
	}
}

func TestNewTypingStartMessage(t *testing.T) {
	msg := NewTypingStartMessage("typing1", "user1", "User One", "test-room")

	if msg.ID != "typing1" {
		t.Errorf("Expected ID 'typing1', got '%s'", msg.ID)
	}
	if msg.Type != TypingStart {
		t.Errorf("Expected type TypingStart, got %s", msg.Type)
	}
	if msg.SenderID != "user1" {
		t.Errorf("Expected sender ID 'user1', got '%s'", msg.SenderID)
	}
	if msg.SenderName != "User One" {
		t.Errorf("Expected sender name 'User One', got '%s'", msg.SenderName)
	}
	if msg.RoomID != "test-room" {
		t.Errorf("Expected room ID 'test-room', got '%s'", msg.RoomID)
	}
	expectedContent := "User One is typing..."
	if msg.Content != expectedContent {
		t.Errorf("Expected content '%s', got '%s'", expectedContent, msg.Content)
	}
}

func TestNewTypingStopMessage(t *testing.T) {
	msg := NewTypingStopMessage("typing2", "user1", "User One", "test-room")

	if msg.ID != "typing2" {
		t.Errorf("Expected ID 'typing2', got '%s'", msg.ID)
	}
	if msg.Type != TypingStop {
		t.Errorf("Expected type TypingStop, got %s", msg.Type)
	}
	if msg.SenderID != "user1" {
		t.Errorf("Expected sender ID 'user1', got '%s'", msg.SenderID)
	}
	if msg.SenderName != "User One" {
		t.Errorf("Expected sender name 'User One', got '%s'", msg.SenderName)
	}
	if msg.RoomID != "test-room" {
		t.Errorf("Expected room ID 'test-room', got '%s'", msg.RoomID)
	}
	expectedContent := "User One stopped typing"
	if msg.Content != expectedContent {
		t.Errorf("Expected content '%s', got '%s'", expectedContent, msg.Content)
	}
}