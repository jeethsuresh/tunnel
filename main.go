package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

// Tunnel represents an active tunnel
type Tunnel struct {
	ID               string
	Subdomain        string
	LocalPort        int
	CreatedAt        time.Time
	Connections      map[string]*TunnelConnection
	responseChannels map[string]chan map[string]interface{}
	mu               sync.RWMutex
}

// TunnelConnection represents a connection through a tunnel
type TunnelConnection struct {
	ID       string
	TunnelID string
	Conn     net.Conn
	WSConn   *websocket.Conn
	CreatedAt time.Time
}

// InactiveTunnelData represents data for the inactive tunnel template
type InactiveTunnelData struct {
	Subdomain string
	LocalPort int
}

// TunnelManager manages all active tunnels
type TunnelManager struct {
	tunnels map[string]*Tunnel
	mu      sync.RWMutex
}

// NewTunnelManager creates a new tunnel manager
func NewTunnelManager() *TunnelManager {
	return &TunnelManager{
		tunnels: make(map[string]*Tunnel),
	}
}

// CreateTunnel creates a new tunnel
func (tm *TunnelManager) CreateTunnel(subdomain string, localPort int) *Tunnel {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	id := generateID()
	tunnel := &Tunnel{
		ID:          id,
		Subdomain:   subdomain,
		LocalPort:   localPort,
		CreatedAt:   time.Now(),
		Connections: make(map[string]*TunnelConnection),
	}

	tm.tunnels[id] = tunnel
	return tunnel
}

// GetTunnelBySubdomain retrieves a tunnel by subdomain
func (tm *TunnelManager) GetTunnelBySubdomain(subdomain string) *Tunnel {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	for _, tunnel := range tm.tunnels {
		if tunnel.Subdomain == subdomain {
			return tunnel
		}
	}
	return nil
}

// GetTunnelByID retrieves a tunnel by ID
func (tm *TunnelManager) GetTunnelByID(id string) *Tunnel {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	return tm.tunnels[id]
}

// DeleteTunnel removes a tunnel
func (tm *TunnelManager) DeleteTunnel(id string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tunnel, exists := tm.tunnels[id]; exists {
		// Close all connections
		tunnel.mu.Lock()
		for _, conn := range tunnel.Connections {
			if conn.Conn != nil {
				conn.Conn.Close()
			}
			if conn.WSConn != nil {
				conn.WSConn.Close()
			}
		}
		tunnel.mu.Unlock()
		delete(tm.tunnels, id)
	}
}

// AddConnection adds a connection to a tunnel
func (t *Tunnel) AddConnection(conn *TunnelConnection) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Connections[conn.ID] = conn
}

// RemoveConnection removes a connection from a tunnel
func (t *Tunnel) RemoveConnection(connID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if conn, exists := t.Connections[connID]; exists {
		if conn.Conn != nil {
			conn.Conn.Close()
		}
		if conn.WSConn != nil {
			conn.WSConn.Close()
		}
		delete(t.Connections, connID)
	}
}

// Server represents the main server
type Server struct {
	tunnelManager     *TunnelManager
	upgrader          websocket.Upgrader
	domain            string
	port              string
	homeTemplate      *template.Template
	inactiveTemplate  *template.Template
}

// NewServer creates a new server instance
func NewServer(domain, port string) *Server {
	// Load HTML templates
	homeTemplate, err := template.ParseFiles("static/templates/index.html")
	if err != nil {
		log.Fatal("Failed to load home template:", err)
	}
	
	inactiveTemplate, err := template.ParseFiles("static/templates/inactive-tunnel.html")
	if err != nil {
		log.Fatal("Failed to load inactive template:", err)
	}
	
	return &Server{
		tunnelManager: NewTunnelManager(),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		domain:           domain,
		port:             port,
		homeTemplate:     homeTemplate,
		inactiveTemplate: inactiveTemplate,
	}
}

// generateID generates a random ID
func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// HomeHandler serves the main webpage
func (s *Server) HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	s.homeTemplate.Execute(w, nil)
}

// CreateTunnelHandler handles tunnel creation
func (s *Server) CreateTunnelHandler(w http.ResponseWriter, r *http.Request) {
	subdomain := r.FormValue("subdomain")
	localPortStr := r.FormValue("localPort")
	
	if subdomain == "" || localPortStr == "" {
		http.Error(w, "Subdomain and local port are required", http.StatusBadRequest)
		return
	}
	
	var localPort int
	if _, err := fmt.Sscanf(localPortStr, "%d", &localPort); err != nil {
		http.Error(w, "Invalid local port", http.StatusBadRequest)
		return
	}
	
	// Check if subdomain already exists
	if s.tunnelManager.GetTunnelBySubdomain(subdomain) != nil {
		fmt.Fprintf(w, `<div class="error">Subdomain "%s" is already in use</div>`, subdomain)
		return
	}
	
	s.tunnelManager.CreateTunnel(subdomain, localPort)
	tunnelURL := fmt.Sprintf("https://%s.%s", subdomain, s.domain)
	
	fmt.Fprintf(w, `
		<div class="success">
			<strong>Tunnel created successfully!</strong><br>
			<div class="tunnel-url">%s</div>
			<p>Your local service on port %d is now accessible at the above URL.</p>
		</div>
	`, tunnelURL, localPort)
}

// ListTunnelsHandler lists all active tunnels
func (s *Server) ListTunnelsHandler(w http.ResponseWriter, r *http.Request) {
	s.tunnelManager.mu.RLock()
	defer s.tunnelManager.mu.RUnlock()
	
	if len(s.tunnelManager.tunnels) == 0 {
		fmt.Fprint(w, "<p>No active tunnels</p>")
		return
	}
	
	for _, tunnel := range s.tunnelManager.tunnels {
		tunnelURL := fmt.Sprintf("https://%s.%s", tunnel.Subdomain, s.domain)
		status := "active"
		if len(tunnel.Connections) == 0 {
			status = "inactive"
		}
		
		fmt.Fprintf(w, `
			<div class="tunnel-item">
				<strong>%s</strong>
				<span class="status %s">%s</span><br>
				<div class="tunnel-url">%s</div>
				<small>Local port: %d | Created: %s | Connections: %d</small>
			</div>
		`, tunnel.Subdomain, status, status, tunnelURL, tunnel.LocalPort, 
		   tunnel.CreatedAt.Format("15:04:05"), len(tunnel.Connections))
	}
}

// TunnelHandler handles requests to tunnel subdomains
func (s *Server) TunnelHandler(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	subdomain := strings.Split(host, ".")[0]
	
	log.Printf("Tunnel request: host=%s, subdomain=%s, upgrade=%s", host, subdomain, r.Header.Get("Upgrade"))
	
	tunnel := s.tunnelManager.GetTunnelBySubdomain(subdomain)
	if tunnel == nil {
		log.Printf("Tunnel not found for subdomain: %s", subdomain)
		http.Error(w, "Tunnel not found", http.StatusNotFound)
		return
	}
	
	// Check if this is a WebSocket upgrade request
	if r.Header.Get("Upgrade") == "websocket" {
		log.Printf("Handling WebSocket tunnel for subdomain: %s", subdomain)
		// Handle WebSocket connection for tunnel communication
		ws, err := s.upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer ws.Close()
		
		s.handleWebSocketTunnel(ws, tunnel)
	} else {
		log.Printf("Handling HTTP tunnel for subdomain: %s", subdomain)
		// Handle HTTP request - proxy to local service
		s.handleHTTPTunnel(w, r, tunnel)
	}
}

// handleWebSocketTunnel handles WebSocket tunnel connections
func (s *Server) handleWebSocketTunnel(ws *websocket.Conn, tunnel *Tunnel) {
	// Create tunnel connection
	connID := generateID()
	conn := &TunnelConnection{
		ID:       connID,
		TunnelID: tunnel.ID,
		WSConn:   ws,
		CreatedAt: time.Now(),
	}
	
	tunnel.AddConnection(conn)
	defer tunnel.RemoveConnection(connID)
	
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
						log.Printf("Tunnel start requested for port %d", tunnel.LocalPort)
						
						// Send instructions to browser to connect to localhost
						ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"connect_to_localhost","port":`+fmt.Sprintf("%d", tunnel.LocalPort)+`}`))
						
						// Send success message
						ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"tunnel_ready","message":"Browser should now connect to localhost:`+fmt.Sprintf("%d", tunnel.LocalPort)+`"}`))
						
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
							tunnel.mu.RLock()
							if responseChan, exists := tunnel.responseChannels[requestID]; exists {
								responseChan <- msg
							}
							tunnel.mu.RUnlock()
						}
					
					case "http_error":
						// Browser sent HTTP error
						if requestID, ok := msg["request_id"].(string); ok {
							tunnel.mu.RLock()
							if responseChan, exists := tunnel.responseChannels[requestID]; exists {
								responseChan <- msg
							}
							tunnel.mu.RUnlock()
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
func (s *Server) handleHTTPTunnel(w http.ResponseWriter, r *http.Request, tunnel *Tunnel) {
	log.Printf("HTTP tunnel request: %s %s", r.Method, r.URL.Path)
	
	// Check if there's an active browser connection for this tunnel
	tunnel.mu.RLock()
	hasActiveConnection := len(tunnel.Connections) > 0
	tunnel.mu.RUnlock()
	
	if !hasActiveConnection {
		// No browser connection - return a page that tells user to start tunnel
		w.Header().Set("Content-Type", "text/html")
		data := InactiveTunnelData{
			Subdomain: tunnel.Subdomain,
			LocalPort: tunnel.LocalPort,
		}
		s.inactiveTemplate.Execute(w, data)
		return
	}
	
	// There's an active browser connection - relay the HTTP request through WebSocket
	log.Printf("Relaying HTTP request through browser connection")
	
	// Find an active browser connection
	var activeConn *TunnelConnection
	tunnel.mu.RLock()
	for _, conn := range tunnel.Connections {
		if conn.WSConn != nil {
			activeConn = conn
			break
		}
	}
	tunnel.mu.RUnlock()
	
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
	tunnel.mu.Lock()
	if tunnel.responseChannels == nil {
		tunnel.responseChannels = make(map[string]chan map[string]interface{})
	}
	tunnel.responseChannels[requestID] = responseChan
	tunnel.mu.Unlock()
	
	// Clean up the response channel when done
	defer func() {
		tunnel.mu.Lock()
		delete(tunnel.responseChannels, requestID)
		tunnel.mu.Unlock()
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

// proxyWebSocketToLocal proxies data from WebSocket to local connection
func (s *Server) proxyWebSocketToLocal(ws *websocket.Conn, localConn net.Conn) {
	defer localConn.Close()
	
	for {
		messageType, data, err := ws.ReadMessage()
		if err != nil {
			return
		}
		
		if messageType == websocket.BinaryMessage {
			localConn.Write(data)
		}
	}
}

// proxyLocalToWebSocket proxies data from local connection to WebSocket
func (s *Server) proxyLocalToWebSocket(localConn net.Conn, ws *websocket.Conn) {
	defer ws.Close()
	
	buffer := make([]byte, 4096)
	for {
		n, err := localConn.Read(buffer)
		if err != nil {
			return
		}
		ws.WriteMessage(websocket.BinaryMessage, buffer[:n])
	}
}

// WebSocketHandler handles WebSocket connections for real-time updates
func (s *Server) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer ws.Close()
	
	// Keep connection alive and send periodic updates
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Send tunnel update
			ws.WriteJSON(map[string]interface{}{
				"type": "tunnel_update",
				"timestamp": time.Now(),
			})
		}
	}
}

func main() {
	// Get configuration from environment variables
	domain := os.Getenv("TUNNEL_DOMAIN")
	if domain == "" {
		domain = "localhost:8080"
	}
	
	port := os.Getenv("TUNNEL_PORT")
	if port == "" {
		port = "8080"
	}
	
	server := NewServer(domain, port)
	
	// Setup routes
	r := mux.NewRouter()
	
	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
	
	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tunnels", server.CreateTunnelHandler).Methods("POST")
	api.HandleFunc("/tunnels", server.ListTunnelsHandler).Methods("GET")
	
	// WebSocket route
	r.HandleFunc("/ws", server.WebSocketHandler)
	
	// Tunnel subdomain handler - catch all paths for subdomains
	r.PathPrefix("/").HandlerFunc(server.TunnelHandler).Host("{subdomain}." + domain)
	
	// Home page
	r.HandleFunc("/", server.HomeHandler)
	
	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})
	
	handler := c.Handler(r)
	
	log.Printf("Starting tunnel server on port %s", port)
	log.Printf("Domain: %s", domain)
	log.Printf("Visit http://localhost:%s to manage tunnels", port)
	
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
