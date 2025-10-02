package party

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMessageValidator_ValidateMessage(t *testing.T) {
	validator := NewMessageValidator()

	// Test nil message
	err := validator.ValidateMessage(nil)
	if err == nil {
		t.Error("Should return error for nil message")
	}

	// Test message with missing required fields
	msg := &Message{}
	err = validator.ValidateMessage(msg)
	if err == nil {
		t.Error("Should return error for message with missing ID")
	}

	// Test valid text message
	validMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "room1")
	err = validator.ValidateMessage(&validMsg)
	if err != nil {
		t.Errorf("Valid text message should not return error: %v", err)
	}

	// Test text message with empty content
	emptyMsg := NewTextMessage("msg1", "", "user1", "User One", "room1")
	err = validator.ValidateMessage(&emptyMsg)
	if err == nil {
		t.Error("Should return error for text message with empty content")
	}

	// Test text message with content too long
	longMsg := NewTextMessage("msg1", strings.Repeat("a", 1001), "user1", "User One", "room1")
	err = validator.ValidateMessage(&longMsg)
	if err == nil {
		t.Error("Should return error for text message with content too long")
	}
}

func TestMessageValidator_ValidateTextMessage(t *testing.T) {
	validator := NewMessageValidator()

	// Valid text message
	validMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "room1")
	err := validator.validateTextMessage(&validMsg)
	if err != nil {
		t.Errorf("Valid text message should not return error: %v", err)
	}

	// Text message without sender name
	noNameMsg := NewTextMessage("msg1", "Hello", "user1", "", "room1")
	err = validator.validateTextMessage(&noNameMsg)
	if err == nil {
		t.Error("Should return error for text message without sender name")
	}

	// Text message with only whitespace content
	whitespaceMsg := NewTextMessage("msg1", "   ", "user1", "User One", "room1")
	err = validator.validateTextMessage(&whitespaceMsg)
	if err == nil {
		t.Error("Should return error for text message with only whitespace content")
	}
}

func TestMessageValidator_ValidateSystemMessage(t *testing.T) {
	validator := NewMessageValidator()

	// Valid join message
	validMsg := NewJoinMessage("msg1", "user1", "User One", "room1")
	err := validator.validateSystemMessage(&validMsg)
	if err != nil {
		t.Errorf("Valid join message should not return error: %v", err)
	}

	// System message without sender name
	noNameMsg := NewJoinMessage("msg1", "user1", "", "room1")
	err = validator.validateSystemMessage(&noNameMsg)
	if err == nil {
		t.Error("Should return error for system message without sender name")
	}
}

func TestMessageValidator_ValidateWebRTCMessage(t *testing.T) {
	validator := NewMessageValidator()

	// Valid WebRTC message
	data := map[string]interface{}{"sdp": "test-sdp"}
	validMsg := NewWebRTCMessage("msg1", "offer", "user1", "User One", "room1", data)
	err := validator.validateWebRTCMessage(&validMsg)
	if err != nil {
		t.Errorf("Valid WebRTC message should not return error: %v", err)
	}

	// WebRTC message without data
	noDataMsg := NewWebRTCMessage("msg1", "offer", "user1", "User One", "room1", nil)
	err = validator.validateWebRTCMessage(&noDataMsg)
	if err == nil {
		t.Error("Should return error for WebRTC message without data")
	}

	// WebRTC message without sender name
	noNameMsg := NewWebRTCMessage("msg1", "offer", "user1", "", "room1", data)
	err = validator.validateWebRTCMessage(&noNameMsg)
	if err == nil {
		t.Error("Should return error for WebRTC message without sender name")
	}
}

func TestMessageSerializer_SerializeMessage(t *testing.T) {
	serializer := NewMessageSerializer()

	// Test nil message
	_, err := serializer.SerializeMessage(nil)
	if err == nil {
		t.Error("Should return error for nil message")
	}

	// Test valid message
	validMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "room1")
	data, err := serializer.SerializeMessage(&validMsg)
	if err != nil {
		t.Errorf("SerializeMessage failed: %v", err)
	}

	// Verify it's valid JSON
	var wsMsg WebSocketMessage
	err = json.Unmarshal(data, &wsMsg)
	if err != nil {
		t.Errorf("Serialized message is not valid JSON: %v", err)
	}

	if wsMsg.Type != string(TextMessage) {
		t.Errorf("Expected type %s, got %s", TextMessage, wsMsg.Type)
	}
}

func TestMessageSerializer_DeserializeMessage(t *testing.T) {
	serializer := NewMessageSerializer()

	// Test empty data
	_, err := serializer.DeserializeMessage([]byte{})
	if err == nil {
		t.Error("Should return error for empty data")
	}

	// Test invalid JSON
	_, err = serializer.DeserializeMessage([]byte("invalid json"))
	if err == nil {
		t.Error("Should return error for invalid JSON")
	}

	// Test valid message serialization/deserialization
	originalMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "room1")
	data, err := serializer.SerializeMessage(&originalMsg)
	if err != nil {
		t.Fatalf("SerializeMessage failed: %v", err)
	}

	deserialized, err := serializer.DeserializeMessage(data)
	if err != nil {
		t.Fatalf("DeserializeMessage failed: %v", err)
	}

	if deserialized.ID != originalMsg.ID {
		t.Errorf("Expected ID %s, got %s", originalMsg.ID, deserialized.ID)
	}
	if deserialized.Content != originalMsg.Content {
		t.Errorf("Expected content %s, got %s", originalMsg.Content, deserialized.Content)
	}
	if deserialized.Type != originalMsg.Type {
		t.Errorf("Expected type %s, got %s", originalMsg.Type, deserialized.Type)
	}
}

func TestMessageBroadcaster_BroadcastToRoom(t *testing.T) {
	broadcaster := NewMessageBroadcaster()
	room := NewRoom("test-room")

	// Test nil room
	validMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	err := broadcaster.BroadcastToRoom(nil, &validMsg)
	if err == nil {
		t.Error("Should return error for nil room")
	}

	// Test invalid message
	invalidMsg := &Message{}
	err = broadcaster.BroadcastToRoom(room, invalidMsg)
	if err == nil {
		t.Error("Should return error for invalid message")
	}

	// Test valid broadcast to empty room
	err = broadcaster.BroadcastToRoom(room, &validMsg)
	if err != nil {
		t.Errorf("BroadcastToRoom should not error for empty room: %v", err)
	}

	// Verify message was added to room history
	messages := room.GetRecentMessages(10)
	if len(messages) != 1 {
		t.Errorf("Expected 1 message in room history, got %d", len(messages))
	}
	if messages[0].Content != "Hello" {
		t.Errorf("Expected message content 'Hello', got '%s'", messages[0].Content)
	}
}

func TestMessageBroadcaster_BroadcastToParticipant(t *testing.T) {
	broadcaster := NewMessageBroadcaster()
	participant := NewParticipant("user1", "User One", "test-room", nil)

	// Test nil participant
	validMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "test-room")
	err := broadcaster.BroadcastToParticipant(nil, &validMsg)
	if err == nil {
		t.Error("Should return error for nil participant")
	}

	// Test invalid message
	invalidMsg := &Message{}
	err = broadcaster.BroadcastToParticipant(participant, invalidMsg)
	if err == nil {
		t.Error("Should return error for invalid message")
	}

	// Test valid broadcast (should not error even without WebSocket connection)
	err = broadcaster.BroadcastToParticipant(participant, &validMsg)
	if err != nil {
		t.Errorf("BroadcastToParticipant should not error: %v", err)
	}
}

func TestCreateSystemMessage(t *testing.T) {
	// Test join message
	msg := CreateSystemMessage(JoinMessage, "user1", "User One", "room1")
	if msg.Type != JoinMessage {
		t.Errorf("Expected type %s, got %s", JoinMessage, msg.Type)
	}
	if msg.Content != "User One joined the room" {
		t.Errorf("Expected join content, got %s", msg.Content)
	}
	if msg.SenderID != "user1" {
		t.Errorf("Expected sender ID user1, got %s", msg.SenderID)
	}

	// Test leave message
	msg = CreateSystemMessage(LeaveMessage, "user1", "User One", "room1")
	if msg.Type != LeaveMessage {
		t.Errorf("Expected type %s, got %s", LeaveMessage, msg.Type)
	}
	if msg.Content != "User One left the room" {
		t.Errorf("Expected leave content, got %s", msg.Content)
	}

	// Test unknown message type
	msg = CreateSystemMessage(TextMessage, "user1", "User One", "room1")
	if msg.Content != "System message" {
		t.Errorf("Expected default content, got %s", msg.Content)
	}
}

func TestSanitizeMessageContent(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "Hello World"},
		{"  Hello World  ", "Hello World"},
		{"<script>alert('xss')</script>", "&lt;script&gt;alert(&#x27;xss&#x27;)&lt;/script&gt;"},
		{"Hello & Goodbye", "Hello &amp; Goodbye"},
		{"\"quoted text\"", "&quot;quoted text&quot;"},
		{"'single quotes'", "&#x27;single quotes&#x27;"},
		{"<div>content</div>", "&lt;div&gt;content&lt;/div&gt;"},
	}

	for _, test := range tests {
		result := SanitizeMessageContent(test.input)
		if result != test.expected {
			t.Errorf("SanitizeMessageContent(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestWebSocketMessage(t *testing.T) {
	testMsg := NewTextMessage("msg1", "Hello", "user1", "User One", "room1")
	
	wsMsg := WebSocketMessage{
		Type:    string(testMsg.Type),
		Payload: testMsg,
	}

	// Test JSON marshaling
	data, err := json.Marshal(wsMsg)
	if err != nil {
		t.Errorf("Failed to marshal WebSocketMessage: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled WebSocketMessage
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal WebSocketMessage: %v", err)
	}

	if unmarshaled.Type != string(testMsg.Type) {
		t.Errorf("Expected type %s, got %s", testMsg.Type, unmarshaled.Type)
	}
}

func TestNewWebRTCOfferMessage(t *testing.T) {
	offerData := WebRTCOfferData{
		SDP:       "test-sdp-offer",
		Type:      "offer",
		TargetID:  "user2",
		MediaType: "video",
	}
	
	msg := NewWebRTCOfferMessage("offer1", "user1", "User One", "room1", offerData)
	
	if msg.Type != WebRTCOffer {
		t.Errorf("Expected type %s, got %s", WebRTCOffer, msg.Type)
	}
	if msg.TargetID != "user2" {
		t.Errorf("Expected target ID user2, got %s", msg.TargetID)
	}
	if msg.WebRTCData == nil {
		t.Error("WebRTC data should not be nil")
	}
}

func TestNewWebRTCAnswerMessage(t *testing.T) {
	answerData := WebRTCAnswerData{
		SDP:      "test-sdp-answer",
		Type:     "answer",
		TargetID: "user1",
	}
	
	msg := NewWebRTCAnswerMessage("answer1", "user2", "User Two", "room1", answerData)
	
	if msg.Type != WebRTCAnswer {
		t.Errorf("Expected type %s, got %s", WebRTCAnswer, msg.Type)
	}
	if msg.TargetID != "user1" {
		t.Errorf("Expected target ID user1, got %s", msg.TargetID)
	}
}

func TestNewWebRTCCandidateMessage(t *testing.T) {
	candidateData := WebRTCCandidateData{
		Candidate:     "candidate:1 1 UDP 2130706431 192.168.1.100 54400 typ host",
		SDPMid:        "0",
		SDPMLineIndex: 0,
		TargetID:      "user1",
	}
	
	msg := NewWebRTCCandidateMessage("candidate1", "user2", "User Two", "room1", candidateData)
	
	if msg.Type != WebRTCCandidate {
		t.Errorf("Expected type %s, got %s", WebRTCCandidate, msg.Type)
	}
	if msg.TargetID != "user1" {
		t.Errorf("Expected target ID user1, got %s", msg.TargetID)
	}
}

func TestValidateWebRTCOfferData(t *testing.T) {
	validator := NewMessageValidator()
	
	// Valid offer with all fields
	offerData := WebRTCOfferData{
		SDP:       "test-sdp",
		Type:      "offer",
		MediaType: "video",
	}
	msg := NewWebRTCOfferMessage("offer1", "user1", "User One", "room1", offerData)
	
	err := validator.ValidateMessage(&msg)
	if err != nil {
		t.Errorf("Valid WebRTC offer should not return error: %v", err)
	}
	
	// Invalid media type
	invalidOfferData := WebRTCOfferData{
		SDP:       "test-sdp",
		Type:      "offer",
		MediaType: "invalid",
	}
	invalidMsg := NewWebRTCOfferMessage("offer2", "user1", "User One", "room1", invalidOfferData)
	
	err = validator.ValidateMessage(&invalidMsg)
	if err == nil {
		t.Error("Should return error for invalid media type")
	}
}

func TestValidateWebRTCCandidateData(t *testing.T) {
	validator := NewMessageValidator()
	
	// Valid candidate
	candidateData := WebRTCCandidateData{
		Candidate:     "candidate:1 1 UDP 2130706431 192.168.1.100 54400 typ host",
		SDPMid:        "0",
		SDPMLineIndex: 0,
	}
	msg := NewWebRTCCandidateMessage("candidate1", "user1", "User One", "room1", candidateData)
	
	err := validator.ValidateMessage(&msg)
	if err != nil {
		t.Errorf("Valid WebRTC candidate should not return error: %v", err)
	}
	
	// Empty candidate
	emptyCandidateData := WebRTCCandidateData{
		Candidate: "",
	}
	emptyMsg := NewWebRTCCandidateMessage("candidate2", "user1", "User One", "room1", emptyCandidateData)
	
	err = validator.ValidateMessage(&emptyMsg)
	if err == nil {
		t.Error("Should return error for empty candidate")
	}
}