package server

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/jeethsuresh/tunnel/pkg/party"
)

// RateLimiter tracks message rates per connection
type RateLimiter struct {
	mu       sync.Mutex
	messages map[string][]time.Time
	maxRate  int           // messages per minute
	window   time.Duration // time window
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxRate int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		messages: make(map[string][]time.Time),
		maxRate:  maxRate,
		window:   window,
	}
}

// Allow checks if a message is allowed for the given key
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	cutoff := now.Add(-rl.window)
	
	// Get existing timestamps for this key
	timestamps := rl.messages[key]
	
	// Remove old timestamps
	var validTimestamps []time.Time
	for _, ts := range timestamps {
		if ts.After(cutoff) {
			validTimestamps = append(validTimestamps, ts)
		}
	}
	
	// Check if we're under the limit
	if len(validTimestamps) >= rl.maxRate {
		rl.messages[key] = validTimestamps
		return false
	}
	
	// Add current timestamp
	validTimestamps = append(validTimestamps, now)
	rl.messages[key] = validTimestamps
	
	return true
}

// Cleanup removes old entries
func (rl *RateLimiter) Cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	cutoff := now.Add(-rl.window)
	
	for key, timestamps := range rl.messages {
		var validTimestamps []time.Time
		for _, ts := range timestamps {
			if ts.After(cutoff) {
				validTimestamps = append(validTimestamps, ts)
			}
		}
		
		if len(validTimestamps) == 0 {
			delete(rl.messages, key)
		} else {
			rl.messages[key] = validTimestamps
		}
	}
}

// Global rate limiter instance
var globalRateLimiter = NewRateLimiter(30, time.Minute) // 30 messages per minute

// Start rate limiter cleanup routine
func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		
		for range ticker.C {
			globalRateLimiter.Cleanup()
		}
	}()
}

// PartyWebSocketHandler handles WebSocket connections for party rooms
func (s *Server) PartyWebSocketHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["roomID"]
	
	if roomID == "" {
		http.Error(w, "Room ID is required", http.StatusBadRequest)
		return
	}
	
	// Validate room ID format
	if !isValidRoomID(roomID) {
		http.Error(w, "Invalid room ID format", http.StatusBadRequest)
		return
	}
	
	// Check connection rate limiting by IP
	clientIP := getClientIP(r)
	if !globalRateLimiter.Allow("conn_" + clientIP) {
		http.Error(w, "Too many connection attempts", http.StatusTooManyRequests)
		return
	}
	
	// Upgrade to WebSocket
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error for party room %s: %v", roomID, err)
		return
	}
	defer ws.Close()
	
	log.Printf("New WebSocket connection for party room: %s from IP: %s", roomID, clientIP)
	
	// Get or create the room
	room := s.partyManager.GetOrCreateRoom(roomID)
	if room == nil {
		log.Printf("Failed to get or create room: %s", roomID)
		return
	}
	
	// Handle the WebSocket connection
	s.handlePartyWebSocket(ws, room, clientIP)
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP in the list
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}
	
	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}
	
	// Fall back to RemoteAddr
	return r.RemoteAddr
}

// handlePartyWebSocket manages the WebSocket connection for a party participant
func (s *Server) handlePartyWebSocket(ws *websocket.Conn, room *party.Room, clientIP string) {
	var participant *party.Participant
	var cleanupDone bool
	
	// Create rate limiter key for this connection
	rateLimitKey := "msg_" + clientIP
	
	// Set up ping/pong for connection health
	ws.SetReadDeadline(time.Now().Add(60 * time.Second))
	ws.SetPongHandler(func(string) error {
		ws.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	// Start ping ticker
	ticker := time.NewTicker(54 * time.Second)
	defer ticker.Stop()
	
	// Start typing cleanup ticker (every 5 seconds)
	typingTicker := time.NewTicker(5 * time.Second)
	defer typingTicker.Stop()
	
	// Channel for cleanup
	done := make(chan struct{})
	
	// Handle incoming messages
	go func() {
		defer close(done)
		for {
			var msg party.Message
			err := ws.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket error: %v", err)
				}
				break
			}
			
			// Rate limiting check
			if !globalRateLimiter.Allow(rateLimitKey) {
				log.Printf("Rate limit exceeded for client %s in room %s", clientIP, room.ID)
				// Send rate limit error to client
				errorMsg := party.Message{
					ID:        fmt.Sprintf("error_%d", time.Now().UnixNano()),
					Type:      "error",
					Content:   "Rate limit exceeded. Please slow down.",
					Timestamp: time.Now(),
				}
				ws.WriteJSON(errorMsg)
				continue
			}
			
			// Validate and sanitize message
			if err := s.validateAndSanitizeMessage(&msg); err != nil {
				log.Printf("Message validation failed from %s in room %s: %v", clientIP, room.ID, err)
				// Send validation error to client
				errorMsg := party.Message{
					ID:        fmt.Sprintf("error_%d", time.Now().UnixNano()),
					Type:      "error",
					Content:   "Invalid message: " + err.Error(),
					Timestamp: time.Now(),
				}
				ws.WriteJSON(errorMsg)
				continue
			}
			
			// Set message timestamp and room ID
			msg.Timestamp = time.Now()
			msg.RoomID = room.ID
			
			// Handle different message types
			switch msg.Type {
			case party.JoinMessage:
				participant = s.handleParticipantJoin(ws, room, &msg)
			case party.LeaveMessage:
				s.handleParticipantLeave(room, participant)
				return
			case party.TextMessage:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					// Stop typing when sending a message
					if participant.IsTyping {
						participant.SetTyping(false)
						s.broadcastTypingStatus(room, participant, false)
					}
					s.handleTextMessage(room, &msg)
				}
			case party.TypingStart:
				if participant != nil {
					participant.SetTyping(true)
					s.broadcastTypingStatus(room, participant, true)
				}
			case party.TypingStop:
				if participant != nil {
					participant.SetTyping(false)
					s.broadcastTypingStatus(room, participant, false)
				}
			case party.WebRTCOffer:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					s.handleWebRTCOffer(room, &msg)
				}
			case party.WebRTCAnswer:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					s.handleWebRTCAnswer(room, &msg)
				}
			case party.WebRTCCandidate:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					s.handleWebRTCCandidate(room, &msg)
				}
			case party.ScreenShareStart:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					s.handleScreenShareStart(room, &msg)
				}
			case party.ScreenShareStop:
				if participant != nil {
					msg.SenderID = participant.ID
					msg.SenderName = participant.Name
					participant.UpdateLastSeen()
					s.handleScreenShareStop(room, &msg)
				}
			default:
				log.Printf("Unknown message type: %s", msg.Type)
			}
		}
	}()
	
	// Handle ping/pong and cleanup
	for {
		select {
		case <-ticker.C:
			ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				// Connection lost, clean up participant
				if participant != nil && !cleanupDone {
					cleanupDone = true
					s.handleParticipantLeave(room, participant)
				}
				return
			}
		case <-typingTicker.C:
			// Clean up expired typing indicators
			if participant != nil {
				s.cleanupExpiredTyping(room)
			}
		case <-done:
			// Connection closed, clean up participant
			if participant != nil && !cleanupDone {
				cleanupDone = true
				s.handleParticipantLeave(room, participant)
			}
			return
		}
	}
}

// handleParticipantJoin processes a participant joining the room
func (s *Server) handleParticipantJoin(ws *websocket.Conn, room *party.Room, msg *party.Message) *party.Participant {
	// Create participant
	participant := &party.Participant{
		ID:       generateParticipantID(),
		Name:     msg.SenderName,
		WSConn:   ws,
		RoomID:   room.ID,
		JoinedAt: time.Now(),
	}
	
	// Add to room
	room.AddParticipant(participant)
	
	log.Printf("Participant %s (%s) joined room %s", participant.Name, participant.ID, room.ID)
	
	// Send recent messages to new participant
	recentMessages := room.GetRecentMessages(50)
	for _, recentMsg := range recentMessages {
		ws.WriteJSON(recentMsg)
	}
	
	// Create enhanced join notification with participant count
	participantCount := room.ParticipantCount()
	joinNotification := party.NewParticipantJoinedMessage(
		fmt.Sprintf("join_%d", time.Now().UnixNano()),
		participant.ID,
		participant.Name,
		room.ID,
		participantCount,
	)
	
	// Broadcast join notification to all participants
	room.BroadcastMessage(joinNotification)
	
	// Send updated participant list to all participants
	s.broadcastParticipantList(room)
	
	return participant
}

// handleParticipantLeave processes a participant leaving the room
func (s *Server) handleParticipantLeave(room *party.Room, participant *party.Participant) {
	if participant == nil {
		return
	}
	
	// Check if participant is still in the room (prevent duplicate leave handling)
	if !room.HasParticipant(participant.ID) {
		log.Printf("Participant %s (%s) already left room %s, skipping duplicate leave", participant.Name, participant.ID, room.ID)
		return
	}
	
	log.Printf("Participant %s (%s) left room %s", participant.Name, participant.ID, room.ID)
	
	// Remove from room first to get accurate count
	room.RemoveParticipant(participant.ID)
	
	// Get remaining participant count
	remainingCount := room.ParticipantCount()
	
	// Create enhanced leave notification with remaining participant count
	leaveNotification := party.NewParticipantLeftMessage(
		fmt.Sprintf("leave_%d", time.Now().UnixNano()),
		participant.ID,
		participant.Name,
		room.ID,
		remainingCount,
	)
	
	// Broadcast leave notification to remaining participants
	room.BroadcastMessage(leaveNotification)
	
	// Send updated participant list to remaining participants
	s.broadcastParticipantList(room)
	
	// Clean up empty room after a delay
	go func() {
		time.Sleep(5 * time.Minute)
		if room.IsEmpty() {
			s.partyManager.DeleteRoom(room.ID)
			log.Printf("Deleted empty room: %s", room.ID)
		}
	}()
}

// handleTextMessage processes a text message
func (s *Server) handleTextMessage(room *party.Room, msg *party.Message) {
	// Additional validation for text messages (already validated in main handler)
	if len(strings.TrimSpace(msg.Content)) == 0 {
		log.Printf("Empty text message from %s in room %s", msg.SenderName, room.ID)
		return
	}
	
	// Add to room message history
	room.AddMessage(*msg)
	
	// Broadcast to all participants
	room.BroadcastMessage(*msg)
	
	log.Printf("Text message from %s in room %s: %s", msg.SenderName, room.ID, msg.Content)
}

// handleWebRTCMessage processes WebRTC signaling messages with proper routing
func (s *Server) handleWebRTCMessage(room *party.Room, msg *party.Message) {
	// Validate WebRTC message using the protocol validator
	validator := party.NewMessageValidator()
	if err := validator.ValidateMessage(msg); err != nil {
		log.Printf("Invalid WebRTC message from %s in room %s: %v", msg.SenderName, room.ID, err)
		return
	}
	
	// Check if this is a targeted message (direct peer-to-peer signaling)
	if msg.TargetID != "" {
		// Route to specific participant
		s.routeWebRTCMessageToParticipant(room, msg, msg.TargetID)
	} else {
		// Broadcast to all other participants (excluding sender)
		s.broadcastWebRTCMessage(room, msg)
	}
	
	log.Printf("WebRTC %s message from %s in room %s", msg.Type, msg.SenderName, room.ID)
}

// routeWebRTCMessageToParticipant sends WebRTC message to a specific participant
func (s *Server) routeWebRTCMessageToParticipant(room *party.Room, msg *party.Message, targetID string) {
	participants := room.GetParticipants()
	
	// Find target participant
	targetParticipant, exists := participants[targetID]
	if !exists {
		log.Printf("Target participant %s not found in room %s for WebRTC message", targetID, room.ID)
		return
	}
	
	// Send message to target participant
	if targetParticipant.WSConn != nil {
		if err := targetParticipant.SendMessage(*msg); err != nil {
			log.Printf("Failed to send WebRTC message to participant %s: %v", targetID, err)
		} else {
			log.Printf("Routed WebRTC %s message from %s to %s in room %s", 
				msg.Type, msg.SenderName, targetParticipant.Name, room.ID)
		}
	}
}

// broadcastWebRTCMessage broadcasts WebRTC message to all participants except sender
func (s *Server) broadcastWebRTCMessage(room *party.Room, msg *party.Message) {
	participants := room.GetParticipants()
	successCount := 0
	errorCount := 0
	
	// Send to all participants except the sender
	for participantID, participant := range participants {
		if participantID != msg.SenderID && participant.WSConn != nil {
			if err := participant.SendMessage(*msg); err != nil {
				log.Printf("Failed to broadcast WebRTC message to participant %s: %v", participantID, err)
				errorCount++
			} else {
				successCount++
			}
		}
	}
	
	log.Printf("Broadcasted WebRTC %s message from %s in room %s to %d participants (%d errors)", 
		msg.Type, msg.SenderName, room.ID, successCount, errorCount)
}

// handleWebRTCOffer processes WebRTC offer messages with enhanced logging
func (s *Server) handleWebRTCOffer(room *party.Room, msg *party.Message) {
	// Extract media type from WebRTC data for logging
	mediaType := "unknown"
	if webrtcData, ok := msg.WebRTCData.(map[string]interface{}); ok {
		if mt, exists := webrtcData["media_type"].(string); exists {
			mediaType = mt
		}
	}
	
	log.Printf("WebRTC offer (%s) from %s in room %s", mediaType, msg.SenderName, room.ID)
	
	// Handle the message using the general WebRTC handler
	s.handleWebRTCMessage(room, msg)
}

// handleWebRTCAnswer processes WebRTC answer messages
func (s *Server) handleWebRTCAnswer(room *party.Room, msg *party.Message) {
	log.Printf("WebRTC answer from %s in room %s", msg.SenderName, room.ID)
	
	// Handle the message using the general WebRTC handler
	s.handleWebRTCMessage(room, msg)
}

// handleWebRTCCandidate processes WebRTC ICE candidate messages
func (s *Server) handleWebRTCCandidate(room *party.Room, msg *party.Message) {
	// Handle the message using the general WebRTC handler
	s.handleWebRTCMessage(room, msg)
}

// handleScreenShareStart processes screen sharing start notifications
func (s *Server) handleScreenShareStart(room *party.Room, msg *party.Message) {
	log.Printf("Screen sharing started by %s in room %s", msg.SenderName, room.ID)
	
	// Broadcast screen sharing start notification to all participants
	room.BroadcastMessage(*msg)
}

// handleScreenShareStop processes screen sharing stop notifications
func (s *Server) handleScreenShareStop(room *party.Room, msg *party.Message) {
	log.Printf("Screen sharing stopped by %s in room %s", msg.SenderName, room.ID)
	
	// Broadcast screen sharing stop notification to all participants
	room.BroadcastMessage(*msg)
}

// broadcastParticipantList sends the current participant list to all participants
func (s *Server) broadcastParticipantList(room *party.Room) {
	participants := room.GetParticipants()
	
	// Convert participants to slice for message creation
	participantSlice := make([]*party.Participant, 0, len(participants))
	for _, p := range participants {
		participantSlice = append(participantSlice, p)
	}
	
	// Create participant list message using the protocol function
	listMessage := party.CreateParticipantListMessage(room.ID, participantSlice)
	
	// Broadcast to all participants using the room's broadcast method
	room.BroadcastMessage(*listMessage)
}

// broadcastTypingStatus broadcasts typing status changes to other participants
func (s *Server) broadcastTypingStatus(room *party.Room, participant *party.Participant, isTyping bool) {
	var typingMessage *party.Message
	
	if isTyping {
		typingMessage = &party.Message{
			ID:         fmt.Sprintf("typing_start_%d", time.Now().UnixNano()),
			Type:       party.TypingStart,
			Content:    participant.Name + " is typing...",
			SenderID:   participant.ID,
			SenderName: participant.Name,
			RoomID:     room.ID,
			Timestamp:  time.Now(),
		}
	} else {
		typingMessage = &party.Message{
			ID:         fmt.Sprintf("typing_stop_%d", time.Now().UnixNano()),
			Type:       party.TypingStop,
			Content:    participant.Name + " stopped typing",
			SenderID:   participant.ID,
			SenderName: participant.Name,
			RoomID:     room.ID,
			Timestamp:  time.Now(),
		}
	}
	
	// Broadcast to all participants except the sender
	participants := room.GetParticipants()
	for _, p := range participants {
		if p.ID != participant.ID && p.WSConn != nil {
			p.SendMessage(*typingMessage)
		}
	}
	
	// Also update the participant list to reflect typing status
	s.broadcastParticipantList(room)
}

// cleanupExpiredTyping cleans up expired typing indicators
func (s *Server) cleanupExpiredTyping(room *party.Room) {
	participants := room.GetParticipants()
	needsUpdate := false
	
	for _, p := range participants {
		if p.IsTypingExpired() {
			p.SetTyping(false)
			needsUpdate = true
			
			// Broadcast typing stop message
			typingStopMsg := &party.Message{
				ID:         fmt.Sprintf("typing_stop_%d", time.Now().UnixNano()),
				Type:       party.TypingStop,
				Content:    p.Name + " stopped typing",
				SenderID:   p.ID,
				SenderName: p.Name,
				RoomID:     room.ID,
				Timestamp:  time.Now(),
			}
			
			// Send to all other participants
			for _, otherP := range participants {
				if otherP.ID != p.ID && otherP.WSConn != nil {
					otherP.SendMessage(*typingStopMsg)
				}
			}
		}
	}
	
	// Update participant list if any typing status changed
	if needsUpdate {
		s.broadcastParticipantList(room)
	}
}

// validateAndSanitizeMessage validates and sanitizes incoming messages
func (s *Server) validateAndSanitizeMessage(msg *party.Message) error {
	// Validate message type
	validTypes := map[party.MessageType]bool{
		party.TextMessage:      true,
		party.JoinMessage:      true,
		party.LeaveMessage:     true,
		party.TypingStart:      true,
		party.TypingStop:       true,
		party.WebRTCOffer:      true,
		party.WebRTCAnswer:     true,
		party.WebRTCCandidate:  true,
		party.ScreenShareStart: true,
		party.ScreenShareStop:  true,
	}
	
	if !validTypes[msg.Type] {
		return fmt.Errorf("invalid message type: %s", msg.Type)
	}
	
	// Validate and sanitize content
	if len(msg.Content) > 1000 {
		return fmt.Errorf("message content too long: %d characters (max 1000)", len(msg.Content))
	}
	
	// Sanitize content
	msg.Content = party.SanitizeMessageContent(msg.Content)
	
	// Validate and sanitize sender name
	if len(msg.SenderName) > 50 {
		return fmt.Errorf("sender name too long: %d characters (max 50)", len(msg.SenderName))
	}
	
	if msg.SenderName != "" {
		msg.SenderName = party.SanitizeMessageContent(msg.SenderName)
	}
	
	// Validate specific message types
	switch msg.Type {
	case party.TextMessage:
		if strings.TrimSpace(msg.Content) == "" {
			return fmt.Errorf("text message content cannot be empty")
		}
	case party.JoinMessage:
		if strings.TrimSpace(msg.SenderName) == "" {
			return fmt.Errorf("participant name cannot be empty")
		}
	}
	
	return nil
}

// sanitizeString removes potentially harmful content from strings
func sanitizeString(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")
	
	// Remove control characters except newlines and tabs
	var result strings.Builder
	for _, r := range input {
		if r == '\n' || r == '\t' || r >= 32 {
			result.WriteRune(r)
		}
	}
	
	return strings.TrimSpace(result.String())
}



// generateParticipantID creates a unique participant ID
func generateParticipantID() string {
	// Simple ID generation - in production, use crypto/rand
	return "participant_" + time.Now().Format("20060102150405") + "_" + 
		   string(rune('a' + time.Now().Nanosecond()%26))
}