package party

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

// Participant represents a user in a chat room
type Participant struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	WSConn     *websocket.Conn `json:"-"`
	RoomID     string          `json:"room_id"`
	JoinedAt   time.Time       `json:"joined_at"`
	Status     string          `json:"status"`     // "online", "offline", "typing"
	LastSeen   time.Time       `json:"last_seen"`
	IsTyping   bool            `json:"is_typing"`
	TypingTime time.Time       `json:"typing_time"`
}

// NewParticipant creates a new participant
func NewParticipant(id, name, roomID string, conn *websocket.Conn) *Participant {
	now := time.Now()
	return &Participant{
		ID:         id,
		Name:       name,
		WSConn:     conn,
		RoomID:     roomID,
		JoinedAt:   now,
		Status:     "online",
		LastSeen:   now,
		IsTyping:   false,
		TypingTime: time.Time{},
	}
}

// SendMessage sends a message to this participant via WebSocket
func (p *Participant) SendMessage(msg Message) error {
	if p.WSConn == nil {
		return nil // No connection, skip silently
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return err
	}

	err = p.WSConn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		log.Printf("Error sending message to participant %s: %v", p.ID, err)
		return err
	}

	return nil
}

// Close closes the WebSocket connection for this participant
func (p *Participant) Close() error {
	p.Status = "offline"
	p.LastSeen = time.Now()
	if p.WSConn != nil {
		return p.WSConn.Close()
	}
	return nil
}

// UpdateLastSeen updates the participant's last seen timestamp and status
func (p *Participant) UpdateLastSeen() {
	p.LastSeen = time.Now()
	if p.Status == "offline" {
		p.Status = "online"
	}
}

// SetTyping sets the participant's typing status
func (p *Participant) SetTyping(isTyping bool) {
	p.IsTyping = isTyping
	if isTyping {
		p.TypingTime = time.Now()
	} else {
		p.TypingTime = time.Time{}
	}
	p.UpdateLastSeen()
}

// IsTypingExpired checks if the typing indicator should be cleared (after 3 seconds)
func (p *Participant) IsTypingExpired() bool {
	if !p.IsTyping {
		return false
	}
	return time.Since(p.TypingTime) > 3*time.Second
}

// GetDisplayStatus returns the current display status for the participant
func (p *Participant) GetDisplayStatus() string {
	if p.IsTyping && !p.IsTypingExpired() {
		return "typing"
	}
	return p.Status
}