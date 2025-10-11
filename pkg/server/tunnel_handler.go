package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jeethsuresh/tunnel/pkg/tunnel"
)

// handleWebSocketTunnel handles WebSocket tunnel connections
func (s *Server) handleWebSocketTunnel(ws *websocket.Conn, t *tunnel.Tunnel) {
	// Create tunnel connection
	connID := generateID()
	conn := &tunnel.Connection{
		ID:       connID,
		TunnelID: t.ID,
		WSConn:   ws,
		CreatedAt: time.Now(),
	}
	
	t.AddConnection(conn)
	defer t.RemoveConnection(connID)
	
	// Send ready message to client
	ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"tunnel_ready","message":"Tunnel is ready for connections"}`))
	
	// Handle tunnel messages
	for {
		messageType, data, err := ws.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			return
		}
		
		if messageType == websocket.TextMessage {
			// Handle control messages
			var msg map[string]interface{}
			if err := json.Unmarshal(data, &msg); err == nil {
				if msgType, ok := msg["type"].(string); ok {
					switch msgType {
					case "tunnel_start":
						// Client wants to start the tunnel
						log.Printf("Tunnel start requested for port %d", t.LocalPort)
						
						// Send instructions to browser to connect to localhost
						ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"connect_to_localhost","port":`+fmt.Sprintf("%d", t.LocalPort)+`}`))
						
						// Send success message
						ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"tunnel_ready","message":"Browser should now connect to localhost:`+fmt.Sprintf("%d", t.LocalPort)+`"}`))
						
					case "tunnel_stop":
						// Client wants to stop the tunnel
						if conn.Conn != nil {
							conn.Conn.Close()
							conn.Conn = nil
						}
						ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"tunnel_stopped","message":"Tunnel stopped"}`))
					
					case "http_response":
						// Browser sent HTTP response
						if requestID, ok := msg["request_id"].(string); ok {
							if responseChan, exists := t.GetResponseChannel(requestID); exists {
								responseChan <- msg
							}
						}
					
					case "http_error":
						// Browser sent HTTP error
						if requestID, ok := msg["request_id"].(string); ok {
							if responseChan, exists := t.GetResponseChannel(requestID); exists {
								responseChan <- msg
							}
						}
					}
				}
			}
		} else {
			// Forward binary data to local connection if it exists
			if conn.Conn != nil {
				conn.Conn.Write(data)
			}
		}
	}
}

// handleHTTPTunnel handles HTTP requests by waiting for browser connection
func (s *Server) handleHTTPTunnel(w http.ResponseWriter, r *http.Request, t *tunnel.Tunnel) {
	log.Printf("HTTP tunnel request: %s %s", r.Method, r.URL.Path)
	
	// Check if there's an active browser connection for this tunnel
	if !t.HasActiveConnections() {
		// No browser connection - return a page that tells user to start tunnel
		w.Header().Set("Content-Type", "text/html")
		data := InactiveTunnelData{
			Subdomain: t.Subdomain,
			LocalPort: t.LocalPort,
		}
		s.inactiveTemplate.Execute(w, data)
		return
	}
	
	// There's an active browser connection - relay the HTTP request through WebSocket
	log.Printf("Relaying HTTP request through browser connection")
	
	// Find an active browser connection
	activeConn := t.GetActiveConnection()
	if activeConn == nil {
		http.Error(w, "No active browser connection", http.StatusServiceUnavailable)
		return
	}
	
	// Create a unique request ID
	requestID := generateID()
	
	// Prepare HTTP request data
	requestData := map[string]interface{}{
		"type": "http_request",
		"request_id": requestID,
		"method": r.Method,
		"path": r.URL.Path,
		"query": r.URL.RawQuery,
		"headers": r.Header,
		"body": "", // For now, we'll handle GET requests only
	}
	
	// Create a channel to receive the response
	responseChan := make(chan map[string]interface{}, 1)
	
	// Store the response channel with the request ID for later retrieval
	t.SetResponseChannel(requestID, responseChan)
	
	// Clean up the response channel when done
	defer func() {
		t.DeleteResponseChannel(requestID)
		close(responseChan)
	}()
	
	// Send request to browser
	requestJSON, _ := json.Marshal(requestData)
	err := activeConn.WSConn.WriteMessage(websocket.TextMessage, requestJSON)
	if err != nil {
		log.Printf("Failed to send HTTP request to browser: %v", err)
		http.Error(w, "Failed to relay request to browser", http.StatusServiceUnavailable)
		return
	}
	
	// Wait for response from browser with timeout
	select {
	case response := <-responseChan:
		// Write response headers
		if headers, ok := response["headers"].(map[string]interface{}); ok {
			for key, value := range headers {
				if strValue, ok := value.(string); ok {
					w.Header().Set(key, strValue)
				}
			}
		}
		
		// Write status code
		if status, ok := response["status"].(float64); ok {
			w.WriteHeader(int(status))
		} else {
			w.WriteHeader(http.StatusOK)
		}
		
		// Write response body
		if body, ok := response["body"].(string); ok {
			fmt.Fprint(w, body)
		}
		
	case <-time.After(10 * time.Second):
		log.Printf("Timeout waiting for HTTP response from browser")
		http.Error(w, "Request timeout", http.StatusGatewayTimeout)
	}
}

// generateID generates a random ID (moved from tunnel package to avoid circular dependency)
func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
