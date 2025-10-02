package party

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// WebSocketMessage represents the structure of messages sent over WebSocket
type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// MessageValidator provides validation for different message types
type MessageValidator struct{}

// NewMessageValidator creates a new message validator
func NewMessageValidator() *MessageValidator {
	return &MessageValidator{}
}

// ValidateMessage validates a message based on its type and content
func (mv *MessageValidator) ValidateMessage(msg *Message) error {
	if msg == nil {
		return fmt.Errorf("message cannot be nil")
	}

	// Validate required fields
	if msg.ID == "" {
		return fmt.Errorf("message ID is required")
	}
	if msg.SenderID == "" {
		return fmt.Errorf("sender ID is required")
	}
	if msg.RoomID == "" {
		return fmt.Errorf("room ID is required")
	}

	// Validate message type
	switch msg.Type {
	case TextMessage:
		return mv.validateTextMessage(msg)
	case JoinMessage, LeaveMessage, ParticipantJoined, ParticipantLeft, TypingStart, TypingStop, ScreenShareStart, ScreenShareStop:
		return mv.validateSystemMessage(msg)
	case ParticipantList:
		return mv.validateParticipantListMessage(msg)
	case WebRTCOffer, WebRTCAnswer, WebRTCCandidate:
		return mv.validateWebRTCMessage(msg)
	default:
		return fmt.Errorf("invalid message type: %s", msg.Type)
	}
}

// validateTextMessage validates text message content
func (mv *MessageValidator) validateTextMessage(msg *Message) error {
	if strings.TrimSpace(msg.Content) == "" {
		return fmt.Errorf("text message content cannot be empty")
	}
	if len(msg.Content) > 1000 {
		return fmt.Errorf("text message content too long (max 1000 characters)")
	}
	if msg.SenderName == "" {
		return fmt.Errorf("sender name is required for text messages")
	}
	return nil
}

// validateSystemMessage validates system messages (join/leave)
func (mv *MessageValidator) validateSystemMessage(msg *Message) error {
	if msg.SenderName == "" {
		return fmt.Errorf("sender name is required for system messages")
	}
	return nil
}

// validateWebRTCMessage validates WebRTC signaling messages
func (mv *MessageValidator) validateWebRTCMessage(msg *Message) error {
	if msg.WebRTCData == nil {
		return fmt.Errorf("WebRTC data is required for WebRTC messages")
	}
	if msg.SenderName == "" {
		return fmt.Errorf("sender name is required for WebRTC messages")
	}
	
	// Validate specific WebRTC data based on message type
	switch msg.Type {
	case WebRTCOffer:
		return mv.validateWebRTCOffer(msg)
	case WebRTCAnswer:
		return mv.validateWebRTCAnswer(msg)
	case WebRTCCandidate:
		return mv.validateWebRTCCandidate(msg)
	}
	
	return nil
}

// validateWebRTCOffer validates WebRTC offer data
func (mv *MessageValidator) validateWebRTCOffer(msg *Message) error {
	var offerData map[string]interface{}
	
	// Handle both direct struct and map formats
	switch v := msg.WebRTCData.(type) {
	case map[string]interface{}:
		offerData = v
	case WebRTCOfferData:
		// Convert struct to map for validation
		offerData = map[string]interface{}{
			"sdp":        v.SDP,
			"type":       v.Type,
			"target_id":  v.TargetID,
			"media_type": v.MediaType,
		}
	default:
		return fmt.Errorf("invalid WebRTC offer data format")
	}
	
	// Check required fields
	sdp, hasSDP := offerData["sdp"].(string)
	if !hasSDP || sdp == "" {
		return fmt.Errorf("WebRTC offer must have valid SDP")
	}
	
	// Type field is optional for backward compatibility, but if present must be "offer"
	if offerType, hasType := offerData["type"].(string); hasType {
		if offerType != "offer" {
			return fmt.Errorf("WebRTC offer must have type 'offer'")
		}
	}
	
	// Validate media type if present
	if mediaType, hasMediaType := offerData["media_type"].(string); hasMediaType {
		validMediaTypes := map[string]bool{
			"audio":  true,
			"video":  true,
			"screen": true,
		}
		if !validMediaTypes[mediaType] {
			return fmt.Errorf("invalid media type: %s", mediaType)
		}
	}
	
	return nil
}

// validateWebRTCAnswer validates WebRTC answer data
func (mv *MessageValidator) validateWebRTCAnswer(msg *Message) error {
	var answerData map[string]interface{}
	
	// Handle both direct struct and map formats
	switch v := msg.WebRTCData.(type) {
	case map[string]interface{}:
		answerData = v
	case WebRTCAnswerData:
		// Convert struct to map for validation
		answerData = map[string]interface{}{
			"sdp":       v.SDP,
			"type":      v.Type,
			"target_id": v.TargetID,
		}
	default:
		return fmt.Errorf("invalid WebRTC answer data format")
	}
	
	// Check required fields
	sdp, hasSDP := answerData["sdp"].(string)
	if !hasSDP || sdp == "" {
		return fmt.Errorf("WebRTC answer must have valid SDP")
	}
	
	// Type field is optional for backward compatibility, but if present must be "answer"
	if answerType, hasType := answerData["type"].(string); hasType {
		if answerType != "answer" {
			return fmt.Errorf("WebRTC answer must have type 'answer'")
		}
	}
	
	return nil
}

// validateWebRTCCandidate validates WebRTC ICE candidate data
func (mv *MessageValidator) validateWebRTCCandidate(msg *Message) error {
	var candidateData map[string]interface{}
	
	// Handle both direct struct and map formats
	switch v := msg.WebRTCData.(type) {
	case map[string]interface{}:
		candidateData = v
	case WebRTCCandidateData:
		// Convert struct to map for validation
		candidateData = map[string]interface{}{
			"candidate":       v.Candidate,
			"sdpMid":         v.SDPMid,
			"sdpMLineIndex":  v.SDPMLineIndex,
			"target_id":      v.TargetID,
		}
	default:
		return fmt.Errorf("invalid WebRTC candidate data format")
	}
	
	// Check required fields
	candidate, hasCandidate := candidateData["candidate"].(string)
	if !hasCandidate || candidate == "" {
		return fmt.Errorf("WebRTC candidate must have valid candidate string")
	}
	
	// SDPMid is optional but should be string if present
	if sdpMid, hasSdpMid := candidateData["sdpMid"]; hasSdpMid {
		if _, ok := sdpMid.(string); !ok {
			return fmt.Errorf("WebRTC candidate sdpMid must be a string")
		}
	}
	
	// SDPMLineIndex should be a number if present
	if sdpMLineIndex, hasSdpMLineIndex := candidateData["sdpMLineIndex"]; hasSdpMLineIndex {
		switch v := sdpMLineIndex.(type) {
		case float64, int, int32, int64:
			// Valid number types
		default:
			return fmt.Errorf("WebRTC candidate sdpMLineIndex must be a number, got %T", v)
		}
	}
	
	return nil
}

// validateParticipantListMessage validates participant list messages
func (mv *MessageValidator) validateParticipantListMessage(msg *Message) error {
	if msg.ParticipantData == nil {
		return fmt.Errorf("participant data is required for participant list messages")
	}
	return nil
}

// MessageSerializer handles serialization and deserialization of messages
type MessageSerializer struct{}

// NewMessageSerializer creates a new message serializer
func NewMessageSerializer() *MessageSerializer {
	return &MessageSerializer{}
}

// SerializeMessage converts a message to JSON bytes for WebSocket transmission
func (ms *MessageSerializer) SerializeMessage(msg *Message) ([]byte, error) {
	if msg == nil {
		return nil, fmt.Errorf("message cannot be nil")
	}

	wsMsg := WebSocketMessage{
		Type:    string(msg.Type),
		Payload: msg,
	}

	return json.Marshal(wsMsg)
}

// DeserializeMessage converts JSON bytes to a Message struct
func (ms *MessageSerializer) DeserializeMessage(data []byte) (*Message, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("message data cannot be empty")
	}

	var wsMsg WebSocketMessage
	if err := json.Unmarshal(data, &wsMsg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal WebSocket message: %w", err)
	}

	// Convert payload back to Message
	payloadBytes, err := json.Marshal(wsMsg.Payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	var msg Message
	if err := json.Unmarshal(payloadBytes, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message payload: %w", err)
	}

	return &msg, nil
}

// MessageBroadcaster handles broadcasting messages to room participants
type MessageBroadcaster struct {
	validator  *MessageValidator
	serializer *MessageSerializer
}

// NewMessageBroadcaster creates a new message broadcaster
func NewMessageBroadcaster() *MessageBroadcaster {
	return &MessageBroadcaster{
		validator:  NewMessageValidator(),
		serializer: NewMessageSerializer(),
	}
}

// BroadcastToRoom broadcasts a message to all participants in a room
func (mb *MessageBroadcaster) BroadcastToRoom(room *Room, msg *Message) error {
	if room == nil {
		return fmt.Errorf("room cannot be nil")
	}

	// Validate message before broadcasting
	if err := mb.validator.ValidateMessage(msg); err != nil {
		return fmt.Errorf("message validation failed: %w", err)
	}

	// Serialize message (for potential future use in logging/debugging)
	_, err := mb.serializer.SerializeMessage(msg)
	if err != nil {
		return fmt.Errorf("message serialization failed: %w", err)
	}

	// Add message to room history
	room.mutex.Lock()
	room.Messages = append(room.Messages, *msg)
	
	// Keep only last 100 messages
	if len(room.Messages) > 100 {
		room.Messages = room.Messages[len(room.Messages)-100:]
	}
	
	room.lastActivity = time.Now()
	
	// Get participants for broadcasting
	participants := make([]*Participant, 0, len(room.Participants))
	for _, p := range room.Participants {
		participants = append(participants, p)
	}
	room.mutex.Unlock()

	// Broadcast to all participants
	var broadcastErrors []error
	for _, participant := range participants {
		if participant.WSConn != nil {
			if err := participant.SendMessage(*msg); err != nil {
				broadcastErrors = append(broadcastErrors, fmt.Errorf("failed to send to participant %s: %w", participant.ID, err))
			}
		}
	}

	// Return combined errors if any occurred
	if len(broadcastErrors) > 0 {
		var errorMessages []string
		for _, err := range broadcastErrors {
			errorMessages = append(errorMessages, err.Error())
		}
		return fmt.Errorf("broadcast errors: %s", strings.Join(errorMessages, "; "))
	}

	return nil
}

// BroadcastToParticipant sends a message to a specific participant
func (mb *MessageBroadcaster) BroadcastToParticipant(participant *Participant, msg *Message) error {
	if participant == nil {
		return fmt.Errorf("participant cannot be nil")
	}

	// Validate message
	if err := mb.validator.ValidateMessage(msg); err != nil {
		return fmt.Errorf("message validation failed: %w", err)
	}

	// Send message
	return participant.SendMessage(*msg)
}

// CreateSystemMessage creates a system message for room events
func CreateSystemMessage(msgType MessageType, participantID, participantName, roomID string) *Message {
	var content string
	switch msgType {
	case JoinMessage:
		content = fmt.Sprintf("%s joined the room", participantName)
	case LeaveMessage:
		content = fmt.Sprintf("%s left the room", participantName)
	case ParticipantJoined:
		content = fmt.Sprintf("%s joined the chat", participantName)
	case ParticipantLeft:
		content = fmt.Sprintf("%s left the chat", participantName)
	default:
		content = "System message"
	}

	return &Message{
		ID:         fmt.Sprintf("sys_%d", time.Now().UnixNano()),
		Type:       msgType,
		Content:    content,
		SenderID:   participantID,
		SenderName: participantName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// CreateParticipantListMessage creates a participant list update message
func CreateParticipantListMessage(roomID string, participants []*Participant) *Message {
	participantInfos := make([]ParticipantInfo, len(participants))
	for i, p := range participants {
		// Clear expired typing indicators
		if p.IsTypingExpired() {
			p.SetTyping(false)
		}
		
		participantInfos[i] = ParticipantInfo{
			ID:       p.ID,
			Name:     p.Name,
			JoinedAt: p.JoinedAt,
			Status:   p.GetDisplayStatus(),
			LastSeen: p.LastSeen,
			IsTyping: p.IsTyping && !p.IsTypingExpired(),
		}
	}

	listData := ParticipantListData{
		Participants: participantInfos,
		Count:        len(participantInfos),
	}

	return &Message{
		ID:              fmt.Sprintf("plist_%d", time.Now().UnixNano()),
		Type:            ParticipantList,
		Content:         fmt.Sprintf("Participant list updated (%d participants)", len(participantInfos)),
		SenderID:        "system",
		SenderName:      "System",
		RoomID:          roomID,
		Timestamp:       time.Now(),
		ParticipantData: listData,
	}
}

// SanitizeMessageContent sanitizes message content to prevent XSS and other issues
func SanitizeMessageContent(content string) string {
	// Basic sanitization - remove/escape potentially dangerous characters
	content = strings.TrimSpace(content)
	
	// Replace HTML-like characters (order matters - & must be first to avoid double-escaping)
	content = strings.ReplaceAll(content, "&", "&amp;")
	content = strings.ReplaceAll(content, "<", "&lt;")
	content = strings.ReplaceAll(content, ">", "&gt;")
	content = strings.ReplaceAll(content, "\"", "&quot;")
	content = strings.ReplaceAll(content, "'", "&#x27;")
	
	return content
}