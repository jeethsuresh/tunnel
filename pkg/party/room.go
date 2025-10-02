package party

import (
	"sync"
	"time"
)

// Room represents a chat room with participants and message history
type Room struct {
	ID           string
	Participants map[string]*Participant
	Messages     []Message
	CreatedAt    time.Time
	lastActivity time.Time
	mutex        sync.RWMutex
}

// NewRoom creates a new chat room with the given ID
func NewRoom(id string) *Room {
	now := time.Now()
	return &Room{
		ID:           id,
		Participants: make(map[string]*Participant),
		Messages:     make([]Message, 0),
		CreatedAt:    now,
		lastActivity: now,
	}
}

// AddParticipant adds a participant to the room
func (r *Room) AddParticipant(p *Participant) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.Participants[p.ID] = p
	r.lastActivity = time.Now()
}

// RemoveParticipant removes a participant from the room
func (r *Room) RemoveParticipant(participantID string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.Participants, participantID)
	r.lastActivity = time.Now()
}

// GetParticipant retrieves a participant by ID
func (r *Room) GetParticipant(participantID string) *Participant {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.Participants[participantID]
}

// HasParticipant checks if a participant exists in the room
func (r *Room) HasParticipant(participantID string) bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	_, exists := r.Participants[participantID]
	return exists
}

// GetParticipants returns a copy of all participants
func (r *Room) GetParticipants() map[string]*Participant {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	participants := make(map[string]*Participant)
	for id, p := range r.Participants {
		participants[id] = p
	}
	return participants
}

// AddMessage adds a message to the room's history without broadcasting
func (r *Room) AddMessage(msg Message) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.Messages = append(r.Messages, msg)
	
	// Keep only last 100 messages
	if len(r.Messages) > 100 {
		r.Messages = r.Messages[len(r.Messages)-100:]
	}
	
	r.lastActivity = time.Now()
}

// BroadcastMessage sends a message to all participants in the room and adds it to history
func (r *Room) BroadcastMessage(msg Message) {
	r.mutex.Lock()
	
	// Add message to history first
	r.Messages = append(r.Messages, msg)
	
	// Keep only last 100 messages
	if len(r.Messages) > 100 {
		r.Messages = r.Messages[len(r.Messages)-100:]
	}
	
	r.lastActivity = time.Now()
	
	// Get participants for broadcasting (copy to avoid holding lock during network operations)
	participants := make([]*Participant, 0, len(r.Participants))
	for _, p := range r.Participants {
		participants = append(participants, p)
	}
	
	r.mutex.Unlock()

	// Send to all participants (without holding the lock)
	for _, participant := range participants {
		if participant.WSConn != nil {
			participant.SendMessage(msg)
		}
	}
}

// GetRecentMessages returns the most recent messages up to the specified limit
func (r *Room) GetRecentMessages(limit int) []Message {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if limit <= 0 || limit > len(r.Messages) {
		limit = len(r.Messages)
	}

	start := len(r.Messages) - limit
	if start < 0 {
		start = 0
	}

	messages := make([]Message, limit)
	copy(messages, r.Messages[start:])
	return messages
}

// ParticipantCount returns the number of active participants
func (r *Room) ParticipantCount() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return len(r.Participants)
}

// IsEmpty returns true if the room has no participants
func (r *Room) IsEmpty() bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return len(r.Participants) == 0
}

// LastActivity returns the timestamp of the last activity in the room
func (r *Room) LastActivity() time.Time {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.lastActivity
}