package party

import (
	"sync"
	"time"
)

// PartyManager manages all chat rooms and their lifecycle
type PartyManager struct {
	rooms map[string]*Room
	mutex sync.RWMutex
}

// NewPartyManager creates a new party manager instance
func NewPartyManager() *PartyManager {
	return &PartyManager{
		rooms: make(map[string]*Room),
	}
}

// GetOrCreateRoom retrieves an existing room or creates a new one
func (pm *PartyManager) GetOrCreateRoom(roomID string) *Room {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	if room, exists := pm.rooms[roomID]; exists {
		return room
	}

	room := NewRoom(roomID)
	pm.rooms[roomID] = room
	return room
}

// GetRoom retrieves an existing room, returns nil if not found
func (pm *PartyManager) GetRoom(roomID string) *Room {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	return pm.rooms[roomID]
}

// DeleteRoom removes a room from the manager
func (pm *PartyManager) DeleteRoom(roomID string) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	delete(pm.rooms, roomID)
}

// GetActiveRooms returns a list of all active room IDs
func (pm *PartyManager) GetActiveRooms() []string {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	rooms := make([]string, 0, len(pm.rooms))
	for roomID := range pm.rooms {
		rooms = append(rooms, roomID)
	}
	return rooms
}

// CleanupEmptyRooms removes rooms with no participants
func (pm *PartyManager) CleanupEmptyRooms() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	for roomID, room := range pm.rooms {
		if room.IsEmpty() && time.Since(room.LastActivity()) > 5*time.Minute {
			delete(pm.rooms, roomID)
		}
	}
}