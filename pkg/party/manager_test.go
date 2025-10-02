package party

import (
	"testing"
	"time"
)

func TestNewPartyManager(t *testing.T) {
	pm := NewPartyManager()
	if pm == nil {
		t.Fatal("NewPartyManager returned nil")
	}
	if pm.rooms == nil {
		t.Fatal("PartyManager rooms map is nil")
	}
}

func TestGetOrCreateRoom(t *testing.T) {
	pm := NewPartyManager()
	roomID := "test-room"

	// Test creating a new room
	room1 := pm.GetOrCreateRoom(roomID)
	if room1 == nil {
		t.Fatal("GetOrCreateRoom returned nil")
	}
	if room1.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room1.ID)
	}

	// Test getting existing room
	room2 := pm.GetOrCreateRoom(roomID)
	if room1 != room2 {
		t.Error("GetOrCreateRoom should return the same room instance")
	}
}

func TestGetRoom(t *testing.T) {
	pm := NewPartyManager()
	roomID := "test-room"

	// Test getting non-existent room
	room := pm.GetRoom(roomID)
	if room != nil {
		t.Error("GetRoom should return nil for non-existent room")
	}

	// Create room and test getting it
	pm.GetOrCreateRoom(roomID)
	room = pm.GetRoom(roomID)
	if room == nil {
		t.Error("GetRoom should return existing room")
	}
	if room.ID != roomID {
		t.Errorf("Expected room ID %s, got %s", roomID, room.ID)
	}
}

func TestDeleteRoom(t *testing.T) {
	pm := NewPartyManager()
	roomID := "test-room"

	// Create and delete room
	pm.GetOrCreateRoom(roomID)
	pm.DeleteRoom(roomID)

	// Verify room is deleted
	room := pm.GetRoom(roomID)
	if room != nil {
		t.Error("Room should be deleted")
	}
}

func TestGetActiveRooms(t *testing.T) {
	pm := NewPartyManager()
	
	// Test empty manager
	rooms := pm.GetActiveRooms()
	if len(rooms) != 0 {
		t.Errorf("Expected 0 active rooms, got %d", len(rooms))
	}

	// Create some rooms
	pm.GetOrCreateRoom("room1")
	pm.GetOrCreateRoom("room2")
	pm.GetOrCreateRoom("room3")

	rooms = pm.GetActiveRooms()
	if len(rooms) != 3 {
		t.Errorf("Expected 3 active rooms, got %d", len(rooms))
	}
}

func TestCleanupEmptyRooms(t *testing.T) {
	pm := NewPartyManager()
	roomID := "test-room"

	// Create room and make it old
	room := pm.GetOrCreateRoom(roomID)
	room.lastActivity = time.Now().Add(-10 * time.Minute) // Make it old

	// Cleanup should remove the empty old room
	pm.CleanupEmptyRooms()

	// Verify room is cleaned up
	if pm.GetRoom(roomID) != nil {
		t.Error("Empty old room should be cleaned up")
	}
}