package server

import (
	"strings"
	"testing"
	"time"

	"github.com/jeethsuresh/tunnel/pkg/party"
)

// TestFullIntegration tests the complete integration of all components
func TestFullIntegration(t *testing.T) {
	// Create server
	server := createTestServer()
	
	// Test 1: Server initialization
	if server.partyManager == nil {
		t.Fatal("Party manager should be initialized")
	}
	
	// Test 2: Room creation and management
	roomID := "integration-test-room"
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Should be able to create room")
	}
	
	if room.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room.ID)
	}
	
	// Test 3: Participant management
	participant1 := &party.Participant{
		ID:       "user_1",
		Name:     "User One",
		RoomID:   roomID,
		JoinedAt: time.Now(),
	}
	
	participant2 := &party.Participant{
		ID:       "user_2", 
		Name:     "User Two",
		RoomID:   roomID,
		JoinedAt: time.Now(),
	}
	
	room.AddParticipant(participant1)
	room.AddParticipant(participant2)
	
	participants := room.GetParticipants()
	if len(participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(participants))
	}
	
	// Test 4: Message flow
	textMsg := party.NewTextMessage("msg_1", "Hello World", "user_1", "User One", roomID)
	room.AddMessage(textMsg)
	
	joinMsg := party.NewParticipantJoinedMessage("join_1", "user_2", "User Two", roomID, 2)
	room.AddMessage(joinMsg)
	
	messages := room.GetRecentMessages(10)
	if len(messages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(messages))
	}
	
	// Verify message order (chronological)
	if messages[0].Content != "Hello World" {
		t.Errorf("Expected first message 'Hello World', got '%s'", messages[0].Content)
	}
	
	// Test 5: WebRTC message creation and validation
	offerData := party.WebRTCOfferData{
		SDP:       "v=0\r\no=- 123456789 2 IN IP4 127.0.0.1\r\n...",
		Type:      "offer",
		MediaType: "video",
		TargetID:  "user_2",
	}
	
	webrtcMsg := party.NewWebRTCOfferMessage("offer_1", "user_1", "User One", roomID, offerData)
	
	validator := party.NewMessageValidator()
	if err := validator.ValidateMessage(&webrtcMsg); err != nil {
		t.Errorf("WebRTC message should be valid: %v", err)
	}
	
	// Test 6: Message validation and sanitization
	unsafeMsg := party.NewTextMessage("unsafe_1", "<script>alert('xss')</script>", "user_1", "User One", roomID)
	
	err := server.validateAndSanitizeMessage(&unsafeMsg)
	if err != nil {
		t.Errorf("Message sanitization should not fail: %v", err)
	}
	
	if strings.Contains(unsafeMsg.Content, "<script>") {
		t.Error("Message content should be sanitized")
	}
	
	// Test 7: Rate limiting
	rateLimiter := NewRateLimiter(3, time.Minute)
	
	// Should allow first 3 messages
	for i := 0; i < 3; i++ {
		if !rateLimiter.Allow("test_user") {
			t.Errorf("Message %d should be allowed", i)
		}
	}
	
	// Should block 4th message
	if rateLimiter.Allow("test_user") {
		t.Error("4th message should be blocked by rate limiter")
	}
	
	// Test 8: Concurrent room access
	numGoroutines := 5
	results := make(chan *party.Room, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			results <- server.partyManager.GetOrCreateRoom(roomID)
		}()
	}
	
	// All should return the same room instance
	firstRoom := <-results
	for i := 1; i < numGoroutines; i++ {
		nextRoom := <-results
		if nextRoom != firstRoom {
			t.Errorf("Concurrent access should return same room instance")
		}
	}
	
	// Test 9: Room cleanup (test the cleanup logic without time manipulation)
	emptyRoomID := "empty-room"
	emptyRoom := server.partyManager.GetOrCreateRoom(emptyRoomID)
	
	// Verify room exists and is empty
	if emptyRoom == nil {
		t.Error("Empty room should be created")
	}
	
	if !emptyRoom.IsEmpty() {
		t.Error("New room should be empty")
	}
	
	// Cleanup should not remove new empty room (not old enough)
	server.partyManager.CleanupEmptyRooms()
	
	if server.partyManager.GetRoom(emptyRoomID) == nil {
		t.Error("New empty room should not be cleaned up immediately")
	}
	
	// Test that cleanup method exists and runs without error
	server.partyManager.CleanupEmptyRooms()
	
	// Test 10: Typing indicators
	typingStartMsg := party.NewTypingStartMessage("typing_1", "user_1", "User One", roomID)
	typingStopMsg := party.NewTypingStopMessage("typing_2", "user_1", "User One", roomID)
	
	if err := validator.ValidateMessage(&typingStartMsg); err != nil {
		t.Errorf("Typing start message should be valid: %v", err)
	}
	
	if err := validator.ValidateMessage(&typingStopMsg); err != nil {
		t.Errorf("Typing stop message should be valid: %v", err)
	}
	
	// Test 11: Screen sharing messages
	screenStartMsg := party.Message{
		ID:         "screen_1",
		Type:       party.ScreenShareStart,
		Content:    "User One started screen sharing",
		SenderID:   "user_1",
		SenderName: "User One",
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
	
	if err := validator.ValidateMessage(&screenStartMsg); err != nil {
		t.Errorf("Screen share message should be valid: %v", err)
	}
	
	// Test 12: Participant list functionality
	participantInfos := []party.ParticipantInfo{
		{ID: "user_1", Name: "User One", JoinedAt: time.Now(), Status: "online"},
		{ID: "user_2", Name: "User Two", JoinedAt: time.Now(), Status: "online"},
	}
	
	listMsg := party.NewParticipantListMessage("list_1", roomID, participantInfos)
	
	if listMsg.Type != party.ParticipantList {
		t.Errorf("Expected participant list type, got %s", listMsg.Type)
	}
	
	// Test 13: Message serialization
	serializer := party.NewMessageSerializer()
	
	data, err := serializer.SerializeMessage(&textMsg)
	if err != nil {
		t.Errorf("Message serialization should not fail: %v", err)
	}
	
	deserializedMsg, err := serializer.DeserializeMessage(data)
	if err != nil {
		t.Errorf("Message deserialization should not fail: %v", err)
	}
	
	if deserializedMsg.Content != textMsg.Content {
		t.Errorf("Deserialized message content should match original")
	}
	
	t.Logf("Full integration test completed successfully")
	t.Logf("- Rooms created: %d", len(server.partyManager.GetActiveRooms()))
	t.Logf("- Participants in test room: %d", room.ParticipantCount())
	t.Logf("- Messages in test room: %d", len(room.GetRecentMessages(100)))
}

// TestHTTPHandlerIntegration tests HTTP handler integration
func TestHTTPHandlerIntegration(t *testing.T) {
	server := createTestServer()
	
	// Test room creation through party manager (simulating what the handler does)
	roomID := "test-handler-room"
	room := server.partyManager.GetOrCreateRoom(roomID)
	
	if room == nil {
		t.Error("Handler should be able to create room")
	}
	
	if room.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room.ID)
	}
	
	// Test that room is accessible
	retrievedRoom := server.partyManager.GetRoom(roomID)
	if retrievedRoom != room {
		t.Error("Should be able to retrieve the same room")
	}
	
	// Test room ID validation
	testCases := []struct {
		roomID      string
		shouldPass  bool
		description string
	}{
		{"valid-room-123", true, "valid room ID with alphanumeric and hyphens"},
		{"valid_room_456", true, "valid room ID with underscores"},
		{"ValidRoom789", true, "valid room ID with mixed case"},
		{"", false, "empty room ID"},
		{"room with spaces", false, "room ID with spaces"},
		{"room@invalid", false, "room ID with special characters"},
		{strings.Repeat("a", 51), false, "room ID too long"},
	}
	
	for _, tc := range testCases {
		result := isValidRoomID(tc.roomID)
		if result != tc.shouldPass {
			t.Errorf("Room ID validation failed for %s: expected %v, got %v", 
				tc.description, tc.shouldPass, result)
		}
	}
	
	t.Logf("HTTP handler integration test completed successfully")
}

// TestErrorHandlingIntegration tests comprehensive error handling
func TestErrorHandlingIntegration(t *testing.T) {
	server := createTestServer()
	
	// Test message validation errors
	testMessages := []struct {
		msg         party.Message
		shouldFail  bool
		description string
	}{
		{
			msg: party.Message{
				ID:         "valid_1",
				Type:       party.TextMessage,
				Content:    "Hello World",
				SenderID:   "user_1",
				SenderName: "User One",
				RoomID:     "test_room",
				Timestamp:  time.Now(),
			},
			shouldFail:  false,
			description: "valid text message",
		},
		{
			msg: party.Message{
				ID:         "invalid_1",
				Type:       party.TextMessage,
				Content:    strings.Repeat("a", 1001), // Too long
				SenderID:   "user_1",
				SenderName: "User One",
				RoomID:     "test_room",
				Timestamp:  time.Now(),
			},
			shouldFail:  true,
			description: "message content too long",
		},
		{
			msg: party.Message{
				ID:         "invalid_2",
				Type:       party.TextMessage,
				Content:    "", // Empty
				SenderID:   "user_1",
				SenderName: "User One",
				RoomID:     "test_room",
				Timestamp:  time.Now(),
			},
			shouldFail:  true,
			description: "empty message content",
		},
		{
			msg: party.Message{
				ID:         "invalid_3",
				Type:       "invalid_type",
				Content:    "Hello",
				SenderID:   "user_1",
				SenderName: "User One",
				RoomID:     "test_room",
				Timestamp:  time.Now(),
			},
			shouldFail:  true,
			description: "invalid message type",
		},
	}
	
	for _, tc := range testMessages {
		err := server.validateAndSanitizeMessage(&tc.msg)
		
		if tc.shouldFail && err == nil {
			t.Errorf("Expected validation to fail for %s", tc.description)
		}
		
		if !tc.shouldFail && err != nil {
			t.Errorf("Expected validation to pass for %s, got error: %v", tc.description, err)
		}
	}
	
	// Test rate limiter edge cases
	rateLimiter := NewRateLimiter(2, 100*time.Millisecond)
	
	// Test rapid requests
	if !rateLimiter.Allow("test") {
		t.Error("First request should be allowed")
	}
	if !rateLimiter.Allow("test") {
		t.Error("Second request should be allowed")
	}
	if rateLimiter.Allow("test") {
		t.Error("Third request should be blocked")
	}
	
	// Wait for window to expire
	time.Sleep(150 * time.Millisecond)
	
	if !rateLimiter.Allow("test") {
		t.Error("Request after window expiry should be allowed")
	}
	
	// Test cleanup
	rateLimiter.Cleanup()
	
	t.Logf("Error handling integration test completed successfully")
}