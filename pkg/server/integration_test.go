package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jeethsuresh/tunnel/pkg/party"
)

// TestChatRoomLifecycle tests the complete chat room lifecycle
func TestChatRoomLifecycle(t *testing.T) {
	// Create server components without templates
	partyManager := party.NewPartyManager()
	
	// Test room creation directly via manager
	roomID := "test-room-lifecycle"
	room := partyManager.GetOrCreateRoom(roomID)
	
	if room == nil {
		t.Fatal("Room should have been created")
	}
	
	if room.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room.ID)
	}
	
	// Test getting existing room
	existingRoom := partyManager.GetRoom(roomID)
	if existingRoom == nil {
		t.Fatal("Should be able to get existing room")
	}
	
	if existingRoom != room {
		t.Error("Should return the same room instance")
	}
	
	// Test room cleanup
	partyManager.DeleteRoom(roomID)
	deletedRoom := partyManager.GetRoom(roomID)
	if deletedRoom != nil {
		t.Error("Room should have been deleted")
	}
}

// TestMultipleParticipantChat tests message exchange between multiple participants
func TestMultipleParticipantChat(t *testing.T) {
	server := createTestServer()
	roomID := "test-multi-chat"
	
	// Create room
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Failed to create room")
	}
	
	// Create multiple participants
	numParticipants := 3
	participants := make([]*party.Participant, numParticipants)
	
	for i := 0; i < numParticipants; i++ {
		participant := &party.Participant{
			ID:       fmt.Sprintf("user_%d", i),
			Name:     fmt.Sprintf("User %d", i),
			RoomID:   roomID,
			JoinedAt: time.Now(),
		}
		room.AddParticipant(participant)
		participants[i] = participant
	}
	
	// Verify all participants were added
	roomParticipants := room.GetParticipants()
	if len(roomParticipants) != numParticipants {
		t.Errorf("Expected %d participants, got %d", numParticipants, len(roomParticipants))
	}
	
	// Test message broadcasting
	testMessage := party.NewTextMessage(
		"test_msg_1",
		"Hello from participant 0",
		"user_0",
		"User 0",
		roomID,
	)
	
	// Add message to room and verify it's stored
	room.AddMessage(testMessage)
	messages := room.GetRecentMessages(10)
	
	if len(messages) != 1 {
		t.Errorf("Expected 1 message in room, got %d", len(messages))
	}
	
	if messages[0].Content != "Hello from participant 0" {
		t.Errorf("Expected message content 'Hello from participant 0', got '%s'", messages[0].Content)
	}
	
	// Test participant removal
	room.RemoveParticipant("user_1")
	remainingParticipants := room.GetParticipants()
	
	if len(remainingParticipants) != numParticipants-1 {
		t.Errorf("Expected %d participants after removal, got %d", numParticipants-1, len(remainingParticipants))
	}
	
	// Verify the correct participant was removed
	if _, exists := remainingParticipants["user_1"]; exists {
		t.Error("Participant user_1 should have been removed")
	}
}

// TestWebRTCSignaling tests WebRTC message creation and validation
func TestWebRTCSignaling(t *testing.T) {
	server := createTestServer()
	roomID := "test-webrtc"
	
	// Create room
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Failed to create room")
	}
	
	// Test WebRTC Offer message creation
	offerData := party.WebRTCOfferData{
		SDP:       "v=0\r\no=- 123456789 2 IN IP4 127.0.0.1\r\n...",
		Type:      "offer",
		MediaType: "video",
		TargetID:  "user_2",
	}
	
	offerMsg := party.NewWebRTCOfferMessage("offer_1", "user_1", "User 1", roomID, offerData)
	
	if offerMsg.Type != party.WebRTCOffer {
		t.Errorf("Expected WebRTC offer type, got %s", offerMsg.Type)
	}
	
	if offerMsg.SenderName != "User 1" {
		t.Errorf("Expected sender 'User 1', got '%s'", offerMsg.SenderName)
	}
	
	if offerMsg.TargetID != "user_2" {
		t.Errorf("Expected target 'user_2', got '%s'", offerMsg.TargetID)
	}
	
	// Test WebRTC Answer message creation
	answerData := party.WebRTCAnswerData{
		SDP:      "v=0\r\no=- 987654321 2 IN IP4 127.0.0.1\r\n...",
		Type:     "answer",
		TargetID: "user_1",
	}
	
	answerMsg := party.NewWebRTCAnswerMessage("answer_1", "user_2", "User 2", roomID, answerData)
	
	if answerMsg.Type != party.WebRTCAnswer {
		t.Errorf("Expected WebRTC answer type, got %s", answerMsg.Type)
	}
	
	if answerMsg.SenderName != "User 2" {
		t.Errorf("Expected sender 'User 2', got '%s'", answerMsg.SenderName)
	}
	
	if answerMsg.TargetID != "user_1" {
		t.Errorf("Expected target 'user_1', got '%s'", answerMsg.TargetID)
	}
	
	// Test ICE Candidate message creation
	candidateData := party.WebRTCCandidateData{
		Candidate:     "candidate:1 1 UDP 2130706431 192.168.1.100 54400 typ host",
		SDPMid:        "0",
		SDPMLineIndex: 0,
		TargetID:      "user_2",
	}
	
	candidateMsg := party.NewWebRTCCandidateMessage("candidate_1", "user_1", "User 1", roomID, candidateData)
	
	if candidateMsg.Type != party.WebRTCCandidate {
		t.Errorf("Expected WebRTC candidate type, got %s", candidateMsg.Type)
	}
	
	if candidateMsg.SenderName != "User 1" {
		t.Errorf("Expected sender 'User 1', got '%s'", candidateMsg.SenderName)
	}
	
	if candidateMsg.TargetID != "user_2" {
		t.Errorf("Expected target 'user_2', got '%s'", candidateMsg.TargetID)
	}
	
	// Test message validation
	validator := party.NewMessageValidator()
	
	if err := validator.ValidateMessage(&offerMsg); err != nil {
		t.Errorf("Valid WebRTC offer should not return error: %v", err)
	}
	
	if err := validator.ValidateMessage(&answerMsg); err != nil {
		t.Errorf("Valid WebRTC answer should not return error: %v", err)
	}
	
	if err := validator.ValidateMessage(&candidateMsg); err != nil {
		t.Errorf("Valid WebRTC candidate should not return error: %v", err)
	}
}

// TestParticipantManagement tests participant join/leave message creation
func TestParticipantManagement(t *testing.T) {
	server := createTestServer()
	roomID := "test-participants"
	
	// Create room
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Failed to create room")
	}
	
	// Test participant join message creation
	joinMsg := party.NewParticipantJoinedMessage("join_1", "user_1", "User 1", roomID, 2)
	
	if joinMsg.Type != party.ParticipantJoined {
		t.Errorf("Expected participant joined type, got %s", joinMsg.Type)
	}
	
	if !strings.Contains(joinMsg.Content, "User 1 joined") {
		t.Errorf("Expected join message for User 1, got: %s", joinMsg.Content)
	}
	
	if !strings.Contains(joinMsg.Content, "2 participants") {
		t.Errorf("Expected participant count in join message, got: %s", joinMsg.Content)
	}
	
	// Test participant leave message creation
	leaveMsg := party.NewParticipantLeftMessage("leave_1", "user_1", "User 1", roomID, 1)
	
	if leaveMsg.Type != party.ParticipantLeft {
		t.Errorf("Expected participant left type, got %s", leaveMsg.Type)
	}
	
	if !strings.Contains(leaveMsg.Content, "User 1 left") {
		t.Errorf("Expected leave message for User 1, got: %s", leaveMsg.Content)
	}
	
	if !strings.Contains(leaveMsg.Content, "1 participants remaining") {
		t.Errorf("Expected remaining participant count in leave message, got: %s", leaveMsg.Content)
	}
	
	// Test participant list message creation
	participants := []party.ParticipantInfo{
		{ID: "user_1", Name: "User 1", JoinedAt: time.Now(), Status: "online"},
		{ID: "user_2", Name: "User 2", JoinedAt: time.Now(), Status: "online"},
	}
	
	listMsg := party.NewParticipantListMessage("list_1", roomID, participants)
	
	if listMsg.Type != party.ParticipantList {
		t.Errorf("Expected participant list type, got %s", listMsg.Type)
	}
	
	if listMsg.ParticipantData == nil {
		t.Error("Expected participant data to be set")
	}
	
	// Verify participant data structure
	listData, ok := listMsg.ParticipantData.(party.ParticipantListData)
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

// TestTypingIndicators tests typing message creation and validation
func TestTypingIndicators(t *testing.T) {
	server := createTestServer()
	roomID := "test-typing"
	
	// Create room
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Failed to create room")
	}
	
	// Test typing start message creation
	typingStartMsg := party.NewTypingStartMessage("typing_start_1", "user_1", "User 1", roomID)
	
	if typingStartMsg.Type != party.TypingStart {
		t.Errorf("Expected typing start type, got %s", typingStartMsg.Type)
	}
	
	if !strings.Contains(typingStartMsg.Content, "User 1 is typing") {
		t.Errorf("Expected typing start message for User 1, got: %s", typingStartMsg.Content)
	}
	
	if typingStartMsg.SenderID != "user_1" {
		t.Errorf("Expected sender ID 'user_1', got '%s'", typingStartMsg.SenderID)
	}
	
	if typingStartMsg.SenderName != "User 1" {
		t.Errorf("Expected sender name 'User 1', got '%s'", typingStartMsg.SenderName)
	}
	
	// Test typing stop message creation
	typingStopMsg := party.NewTypingStopMessage("typing_stop_1", "user_1", "User 1", roomID)
	
	if typingStopMsg.Type != party.TypingStop {
		t.Errorf("Expected typing stop type, got %s", typingStopMsg.Type)
	}
	
	if !strings.Contains(typingStopMsg.Content, "User 1 stopped typing") {
		t.Errorf("Expected typing stop message for User 1, got: %s", typingStopMsg.Content)
	}
	
	if typingStopMsg.SenderID != "user_1" {
		t.Errorf("Expected sender ID 'user_1', got '%s'", typingStopMsg.SenderID)
	}
	
	if typingStopMsg.SenderName != "User 1" {
		t.Errorf("Expected sender name 'User 1', got '%s'", typingStopMsg.SenderName)
	}
	
	// Test message validation
	validator := party.NewMessageValidator()
	
	if err := validator.ValidateMessage(&typingStartMsg); err != nil {
		t.Errorf("Valid typing start message should not return error: %v", err)
	}
	
	if err := validator.ValidateMessage(&typingStopMsg); err != nil {
		t.Errorf("Valid typing stop message should not return error: %v", err)
	}
	
	// Test participant typing state management
	participant := &party.Participant{
		ID:       "user_1",
		Name:     "User 1",
		RoomID:   roomID,
		JoinedAt: time.Now(),
	}
	
	// Test setting typing state
	participant.SetTyping(true)
	if !participant.IsTyping {
		t.Error("Participant should be marked as typing")
	}
	
	participant.SetTyping(false)
	if participant.IsTyping {
		t.Error("Participant should not be marked as typing")
	}
}

// TestScreenSharingSignaling tests screen sharing message creation and validation
func TestScreenSharingSignaling(t *testing.T) {
	server := createTestServer()
	roomID := "test-screen-share"
	
	// Create room
	room := server.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		t.Fatal("Failed to create room")
	}
	
	// Test screen share start message creation
	screenShareStartMsg := party.Message{
		ID:         "screen_start_1",
		Type:       party.ScreenShareStart,
		Content:    "User 1 started screen sharing",
		SenderID:   "user_1",
		SenderName: "User 1",
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
	
	if screenShareStartMsg.Type != party.ScreenShareStart {
		t.Errorf("Expected screen share start type, got %s", screenShareStartMsg.Type)
	}
	
	if !strings.Contains(screenShareStartMsg.Content, "User 1 started screen sharing") {
		t.Errorf("Expected screen share start message for User 1, got: %s", screenShareStartMsg.Content)
	}
	
	if screenShareStartMsg.SenderID != "user_1" {
		t.Errorf("Expected sender ID 'user_1', got '%s'", screenShareStartMsg.SenderID)
	}
	
	if screenShareStartMsg.SenderName != "User 1" {
		t.Errorf("Expected sender name 'User 1', got '%s'", screenShareStartMsg.SenderName)
	}
	
	// Test screen share stop message creation
	screenShareStopMsg := party.Message{
		ID:         "screen_stop_1",
		Type:       party.ScreenShareStop,
		Content:    "User 1 stopped screen sharing",
		SenderID:   "user_1",
		SenderName: "User 1",
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
	
	if screenShareStopMsg.Type != party.ScreenShareStop {
		t.Errorf("Expected screen share stop type, got %s", screenShareStopMsg.Type)
	}
	
	if !strings.Contains(screenShareStopMsg.Content, "User 1 stopped screen sharing") {
		t.Errorf("Expected screen share stop message for User 1, got: %s", screenShareStopMsg.Content)
	}
	
	if screenShareStopMsg.SenderID != "user_1" {
		t.Errorf("Expected sender ID 'user_1', got '%s'", screenShareStopMsg.SenderID)
	}
	
	if screenShareStopMsg.SenderName != "User 1" {
		t.Errorf("Expected sender name 'User 1', got '%s'", screenShareStopMsg.SenderName)
	}
	
	// Test message validation
	validator := party.NewMessageValidator()
	
	if err := validator.ValidateMessage(&screenShareStartMsg); err != nil {
		t.Errorf("Valid screen share start message should not return error: %v", err)
	}
	
	if err := validator.ValidateMessage(&screenShareStopMsg); err != nil {
		t.Errorf("Valid screen share stop message should not return error: %v", err)
	}
	
	// Test adding messages to room
	room.AddMessage(screenShareStartMsg)
	room.AddMessage(screenShareStopMsg)
	
	messages := room.GetRecentMessages(10)
	if len(messages) != 2 {
		t.Errorf("Expected 2 messages in room, got %d", len(messages))
	}
	
	// Verify messages are in correct order (chronological order - oldest first)
	if messages[0].Type != party.ScreenShareStart {
		t.Errorf("Expected first message to be screen share start, got %s", messages[0].Type)
	}
	
	if messages[1].Type != party.ScreenShareStop {
		t.Errorf("Expected second message to be screen share stop, got %s", messages[1].Type)
	}
}

// TestRateLimiting tests rate limiting functionality
func TestRateLimiting(t *testing.T) {
	// Test rate limiter creation and basic functionality
	rateLimiter := NewRateLimiter(5, time.Minute) // 5 messages per minute
	
	if rateLimiter == nil {
		t.Fatal("Rate limiter should not be nil")
	}
	
	// Test allowing messages within limit
	key := "test_user"
	for i := 0; i < 5; i++ {
		if !rateLimiter.Allow(key) {
			t.Errorf("Message %d should be allowed", i)
		}
	}
	
	// Test blocking messages over limit
	if rateLimiter.Allow(key) {
		t.Error("Message over limit should be blocked")
	}
	
	// Test cleanup functionality
	rateLimiter.Cleanup()
	
	// Test different keys are tracked separately
	key2 := "test_user_2"
	if !rateLimiter.Allow(key2) {
		t.Error("Different key should be allowed")
	}
	
	// Test rate limiter with shorter window
	shortLimiter := NewRateLimiter(2, 100*time.Millisecond)
	
	// Allow first two messages
	if !shortLimiter.Allow("short_test") {
		t.Error("First message should be allowed")
	}
	if !shortLimiter.Allow("short_test") {
		t.Error("Second message should be allowed")
	}
	
	// Block third message
	if shortLimiter.Allow("short_test") {
		t.Error("Third message should be blocked")
	}
	
	// Wait for window to expire and test again
	time.Sleep(150 * time.Millisecond)
	if !shortLimiter.Allow("short_test") {
		t.Error("Message after window expiry should be allowed")
	}
}

// TestMessageValidation tests message validation and sanitization
func TestMessageValidation(t *testing.T) {
	server := createTestServer()
	
	// Test message with content too long
	longContent := strings.Repeat("a", 1001) // Exceed 1000 character limit
	longMsg := party.NewTextMessage("long_msg", longContent, "user_1", "User 1", "test_room")
	
	err := server.validateAndSanitizeMessage(&longMsg)
	if err == nil {
		t.Error("Expected validation error for message too long")
	}
	if !strings.Contains(err.Error(), "too long") {
		t.Errorf("Expected 'too long' error, got: %s", err.Error())
	}
	
	// Test empty message content
	emptyMsg := party.NewTextMessage("empty_msg", "", "user_1", "User 1", "test_room")
	
	err = server.validateAndSanitizeMessage(&emptyMsg)
	if err == nil {
		t.Error("Expected validation error for empty message")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("Expected 'cannot be empty' error, got: %s", err.Error())
	}
	
	// Test sender name too long
	longNameMsg := party.NewTextMessage("name_msg", "Hello", "user_1", strings.Repeat("a", 51), "test_room")
	
	err = server.validateAndSanitizeMessage(&longNameMsg)
	if err == nil {
		t.Error("Expected validation error for sender name too long")
	}
	if !strings.Contains(err.Error(), "sender name too long") {
		t.Errorf("Expected 'sender name too long' error, got: %s", err.Error())
	}
	
	// Test valid message
	validMsg := party.NewTextMessage("valid_msg", "Hello World", "user_1", "User 1", "test_room")
	
	err = server.validateAndSanitizeMessage(&validMsg)
	if err != nil {
		t.Errorf("Valid message should not return error: %v", err)
	}
	
	// Test message sanitization
	unsafeMsg := party.NewTextMessage("unsafe_msg", "<script>alert('xss')</script>", "user_1", "User 1", "test_room")
	
	err = server.validateAndSanitizeMessage(&unsafeMsg)
	if err != nil {
		t.Errorf("Message sanitization should not return error: %v", err)
	}
	
	// Content should be sanitized (HTML escaped)
	if strings.Contains(unsafeMsg.Content, "<script>") {
		t.Error("Message content should be sanitized")
	}
	
	// Test invalid message type
	invalidTypeMsg := party.Message{
		ID:         "invalid_type",
		Type:       "invalid_type",
		Content:    "Hello",
		SenderID:   "user_1",
		SenderName: "User 1",
		RoomID:     "test_room",
		Timestamp:  time.Now(),
	}
	
	err = server.validateAndSanitizeMessage(&invalidTypeMsg)
	if err == nil {
		t.Error("Expected validation error for invalid message type")
	}
	if !strings.Contains(err.Error(), "invalid message type") {
		t.Errorf("Expected 'invalid message type' error, got: %s", err.Error())
	}
}

// TestConcurrentRoomAccess tests concurrent access to rooms
func TestConcurrentRoomAccess(t *testing.T) {
	server := createTestServer()
	roomID := "test-concurrent"
	
	// Test concurrent room creation
	numGoroutines := 10
	var wg sync.WaitGroup
	rooms := make([]*party.Room, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			rooms[index] = server.partyManager.GetOrCreateRoom(roomID)
		}(i)
	}
	
	wg.Wait()
	
	// All should return the same room instance
	firstRoom := rooms[0]
	if firstRoom == nil {
		t.Fatal("First room is nil")
	}
	
	for i := 1; i < numGoroutines; i++ {
		if rooms[i] != firstRoom {
			t.Errorf("Room %d is not the same instance as first room", i)
		}
	}
	
	// Test concurrent participant addition
	participants := make([]*party.Participant, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			participant := &party.Participant{
				ID:       fmt.Sprintf("user_%d", index),
				Name:     fmt.Sprintf("User %d", index),
				RoomID:   roomID,
				JoinedAt: time.Now(),
			}
			firstRoom.AddParticipant(participant)
			participants[index] = participant
		}(i)
	}
	
	wg.Wait()
	
	// Verify all participants were added
	roomParticipants := firstRoom.GetParticipants()
	if len(roomParticipants) != numGoroutines {
		t.Errorf("Expected %d participants, got %d", numGoroutines, len(roomParticipants))
	}
	
	// Test concurrent message broadcasting
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			msg := party.NewTextMessage(
				fmt.Sprintf("msg_%d", index),
				fmt.Sprintf("Message from user %d", index),
				fmt.Sprintf("user_%d", index),
				fmt.Sprintf("User %d", index),
				roomID,
			)
			firstRoom.BroadcastMessage(msg)
		}(i)
	}
	
	wg.Wait()
	
	// Verify messages were added to room history
	messages := firstRoom.GetRecentMessages(numGoroutines)
	if len(messages) < numGoroutines {
		t.Errorf("Expected at least %d messages, got %d", numGoroutines, len(messages))
	}
}

// createTestServer creates a test server without template dependencies
func createTestServer() *Server {
	return &Server{
		partyManager: party.NewPartyManager(),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		domain: "localhost",
		port:   "8080",
	}
}

// Helper function to create a test WebSocket message
func createTestWebSocketMessage(msgType string, content string) []byte {
	msg := map[string]interface{}{
		"type":        msgType,
		"content":     content,
		"sender_id":   "test_user",
		"sender_name": "Test User",
		"room_id":     "test_room",
		"timestamp":   time.Now().Format(time.RFC3339),
	}
	
	data, _ := json.Marshal(msg)
	return data
}