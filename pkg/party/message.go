package party

import (
	"encoding/json"
	"fmt"
	"time"
)

// MessageType defines the type of message being sent
type MessageType string

const (
	TextMessage         MessageType = "text"
	JoinMessage         MessageType = "join"
	LeaveMessage        MessageType = "leave"
	ParticipantList     MessageType = "participant_list"
	ParticipantJoined   MessageType = "participant_joined"
	ParticipantLeft     MessageType = "participant_left"
	TypingStart         MessageType = "typing_start"
	TypingStop          MessageType = "typing_stop"
	WebRTCOffer         MessageType = "webrtc_offer"
	WebRTCAnswer        MessageType = "webrtc_answer"
	WebRTCCandidate     MessageType = "webrtc_candidate"
	ScreenShareStart    MessageType = "screen_share_start"
	ScreenShareStop     MessageType = "screen_share_stop"
)

// WebRTCOfferData represents WebRTC offer signaling data
type WebRTCOfferData struct {
	SDP        string `json:"sdp"`
	Type       string `json:"type"`
	TargetID   string `json:"target_id,omitempty"`   // Optional: specific participant to send to
	MediaType  string `json:"media_type,omitempty"`  // "audio", "video", "screen"
}

// WebRTCAnswerData represents WebRTC answer signaling data
type WebRTCAnswerData struct {
	SDP      string `json:"sdp"`
	Type     string `json:"type"`
	TargetID string `json:"target_id,omitempty"`   // Optional: specific participant to send to
}

// WebRTCCandidateData represents WebRTC ICE candidate data
type WebRTCCandidateData struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
	TargetID      string `json:"target_id,omitempty"`   // Optional: specific participant to send to
}

// Message represents a chat message or system event
type Message struct {
	ID              string      `json:"id"`
	Type            MessageType `json:"type"`
	Content         string      `json:"content"`
	SenderID        string      `json:"sender_id"`
	SenderName      string      `json:"sender_name"`
	RoomID          string      `json:"room_id"`
	Timestamp       time.Time   `json:"timestamp"`
	WebRTCData      interface{} `json:"webrtc_data,omitempty"`
	ParticipantData interface{} `json:"participant_data,omitempty"`
	TargetID        string      `json:"target_id,omitempty"`       // For direct messages or WebRTC signaling
}

// ParticipantInfo represents participant information for list messages
type ParticipantInfo struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	JoinedAt   time.Time `json:"joined_at"`
	Status     string    `json:"status"`      // "online", "offline", "typing"
	LastSeen   time.Time `json:"last_seen"`
	IsTyping   bool      `json:"is_typing"`
}

// ParticipantListData represents the data structure for participant list messages
type ParticipantListData struct {
	Participants []ParticipantInfo `json:"participants"`
	Count        int               `json:"count"`
}

// NewTextMessage creates a new text message
func NewTextMessage(id, content, senderID, senderName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       TextMessage,
		Content:    content,
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewJoinMessage creates a new join notification message
func NewJoinMessage(id, senderID, senderName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       JoinMessage,
		Content:    senderName + " joined the room",
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewLeaveMessage creates a new leave notification message
func NewLeaveMessage(id, senderID, senderName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       LeaveMessage,
		Content:    senderName + " left the room",
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewParticipantJoinedMessage creates a system notification for participant joining
func NewParticipantJoinedMessage(id, participantID, participantName, roomID string, participantCount int) Message {
	content := participantName + " joined the chat"
	if participantCount > 1 {
		content += fmt.Sprintf(" (%d participants)", participantCount)
	}
	
	return Message{
		ID:         id,
		Type:       ParticipantJoined,
		Content:    content,
		SenderID:   participantID,
		SenderName: participantName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewParticipantLeftMessage creates a system notification for participant leaving
func NewParticipantLeftMessage(id, participantID, participantName, roomID string, participantCount int) Message {
	content := participantName + " left the chat"
	if participantCount > 0 {
		content += fmt.Sprintf(" (%d participants remaining)", participantCount)
	}
	
	return Message{
		ID:         id,
		Type:       ParticipantLeft,
		Content:    content,
		SenderID:   participantID,
		SenderName: participantName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewParticipantListMessage creates a participant list update message
func NewParticipantListMessage(id, roomID string, participants []ParticipantInfo) Message {
	listData := ParticipantListData{
		Participants: participants,
		Count:        len(participants),
	}
	
	return Message{
		ID:              id,
		Type:            ParticipantList,
		Content:         "Participant list updated",
		SenderID:        "system",
		SenderName:      "System",
		RoomID:          roomID,
		Timestamp:       time.Now(),
		ParticipantData: listData,
	}
}

// NewTypingStartMessage creates a typing start notification message
func NewTypingStartMessage(id, participantID, participantName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       TypingStart,
		Content:    participantName + " is typing...",
		SenderID:   participantID,
		SenderName: participantName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewTypingStopMessage creates a typing stop notification message
func NewTypingStopMessage(id, participantID, participantName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       TypingStop,
		Content:    participantName + " stopped typing",
		SenderID:   participantID,
		SenderName: participantName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewWebRTCOfferMessage creates a new WebRTC offer message
func NewWebRTCOfferMessage(id, senderID, senderName, roomID string, offerData WebRTCOfferData) Message {
	content := fmt.Sprintf("%s is initiating a %s call", senderName, offerData.MediaType)
	if offerData.MediaType == "" {
		content = fmt.Sprintf("%s is initiating a call", senderName)
	}
	
	return Message{
		ID:         id,
		Type:       WebRTCOffer,
		Content:    content,
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
		WebRTCData: offerData,
		TargetID:   offerData.TargetID,
	}
}

// NewWebRTCAnswerMessage creates a new WebRTC answer message
func NewWebRTCAnswerMessage(id, senderID, senderName, roomID string, answerData WebRTCAnswerData) Message {
	content := fmt.Sprintf("%s is responding to call", senderName)
	
	return Message{
		ID:         id,
		Type:       WebRTCAnswer,
		Content:    content,
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
		WebRTCData: answerData,
		TargetID:   answerData.TargetID,
	}
}

// NewWebRTCCandidateMessage creates a new WebRTC ICE candidate message
func NewWebRTCCandidateMessage(id, senderID, senderName, roomID string, candidateData WebRTCCandidateData) Message {
	return Message{
		ID:         id,
		Type:       WebRTCCandidate,
		Content:    "", // ICE candidates don't need human-readable content
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
		WebRTCData: candidateData,
		TargetID:   candidateData.TargetID,
	}
}

// NewScreenShareStartMessage creates a screen sharing start notification message
func NewScreenShareStartMessage(id, senderID, senderName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       ScreenShareStart,
		Content:    senderName + " started sharing their screen",
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewScreenShareStopMessage creates a screen sharing stop notification message
func NewScreenShareStopMessage(id, senderID, senderName, roomID string) Message {
	return Message{
		ID:         id,
		Type:       ScreenShareStop,
		Content:    senderName + " stopped sharing their screen",
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
	}
}

// NewWebRTCMessage creates a new WebRTC signaling message (legacy function for backward compatibility)
func NewWebRTCMessage(id, msgType, senderID, senderName, roomID string, data interface{}) Message {
	var messageType MessageType
	switch msgType {
	case "offer":
		messageType = WebRTCOffer
	case "answer":
		messageType = WebRTCAnswer
	case "candidate":
		messageType = WebRTCCandidate
	default:
		messageType = TextMessage
	}

	return Message{
		ID:         id,
		Type:       messageType,
		Content:    "",
		SenderID:   senderID,
		SenderName: senderName,
		RoomID:     roomID,
		Timestamp:  time.Now(),
		WebRTCData: data,
	}
}

// ToJSON converts the message to JSON bytes
func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// FromJSON creates a message from JSON bytes
func FromJSON(data []byte) (*Message, error) {
	var msg Message
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// IsValid checks if the message has required fields
func (m *Message) IsValid() bool {
	return m.ID != "" && m.Type != "" && m.SenderID != "" && m.RoomID != ""
}