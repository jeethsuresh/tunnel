package server

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// PartyTabData represents data for the party tab template
type PartyTabData struct {
	RoomID   string
	RoomURL  string
	Domain   string
}

// PartyHandler serves the party deep link page
func (s *Server) PartyHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["roomID"]
	
	log.Printf("Party handler accessed for room: %s from IP: %s", roomID, r.RemoteAddr)
	
	if roomID == "" {
		log.Printf("Party handler error: Room ID is required")
		http.Error(w, "Room ID is required", http.StatusBadRequest)
		return
	}
	
	// Validate room ID format (alphanumeric and hyphens only)
	if !isValidRoomID(roomID) {
		log.Printf("Party handler error: Invalid room ID format: %s", roomID)
		http.Error(w, "Invalid room ID format", http.StatusBadRequest)
		return
	}
	
	// Create or get the room (this ensures the room exists)
	room := s.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		log.Printf("Party handler error: Failed to create or access room: %s", roomID)
		http.Error(w, "Failed to create or access room", http.StatusInternalServerError)
		return
	}
	
	log.Printf("Party room accessed successfully: %s (participants: %d)", roomID, room.ParticipantCount())
	
	// Prepare template data
	protocol := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		protocol = "https"
	}
	
	data := PartyTabData{
		RoomID:  roomID,
		RoomURL: protocol + "://" + r.Host + "/party/" + roomID,
		Domain:  s.domain,
	}
	
	// Render the party template
	w.Header().Set("Content-Type", "text/html")
	if err := s.partyTemplate.Execute(w, data); err != nil {
		log.Printf("Error rendering party template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// PartyTabHandler serves just the party tab content for HTMX requests
func (s *Server) PartyTabHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Party tab handler accessed from IP: %s", r.RemoteAddr)
	
	// Use a default shared room ID so everyone joins the same room
	roomID := "general-chat"
	
	// Create the room
	room := s.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		log.Printf("Party tab handler error: Failed to create room: %s", roomID)
		http.Error(w, "Failed to create room", http.StatusInternalServerError)
		return
	}
	
	log.Printf("New party tab created successfully with room: %s", roomID)
	
	// Prepare template data
	protocol := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		protocol = "https"
	}
	
	data := PartyTabData{
		RoomID:  roomID,
		RoomURL: protocol + "://" + r.Host + "/party/" + roomID,
		Domain:  s.domain,
	}
	
	// Render just the party tab content
	w.Header().Set("Content-Type", "text/html")
	if err := s.partyTabTemplate.Execute(w, data); err != nil {
		log.Printf("Error rendering party tab template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// isValidRoomID validates that a room ID contains only safe characters
func isValidRoomID(roomID string) bool {
	if len(roomID) == 0 || len(roomID) > 50 {
		return false
	}
	
	for _, char := range roomID {
		if !((char >= 'a' && char <= 'z') || 
			 (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || 
			 char == '-' || char == '_') {
			return false
		}
	}
	return true
}

// generateRoomID creates a random room ID
func generateRoomID() string {
	// Simple room ID generation using timestamp and random component
	// In production, use crypto/rand for better randomness
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	
	// Use current time nanoseconds for uniqueness
	nano := time.Now().UnixNano()
	
	// Create a simple hash-like ID
	result := make([]byte, 8)
	for i := range result {
		result[i] = charset[(nano>>uint(i*4))%int64(len(charset))]
	}
	
	return string(result)
}