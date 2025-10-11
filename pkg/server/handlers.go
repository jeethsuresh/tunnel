package server

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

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
	if _, exists := s.tunnelManager.GetTunnelBySubdomain(subdomain); exists {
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
	tunnels := s.tunnelManager.ListTunnels()
	
	if len(tunnels) == 0 {
		fmt.Fprint(w, "<p>No active tunnels</p>")
		return
	}
	
	for _, tunnel := range tunnels {
		tunnelURL := fmt.Sprintf("https://%s.%s", tunnel.Subdomain, s.domain)
		status := "active"
		if !tunnel.HasActiveConnections() {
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
	
	tunnel, exists := s.tunnelManager.GetTunnelBySubdomain(subdomain)
	if !exists {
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

// TunnelTabHandler serves just the tunnel tab content for HTMX requests
func (s *Server) TunnelTabHandler(w http.ResponseWriter, r *http.Request) {
	// Load the tunnel tab template
	tunnelTabTemplate, err := template.ParseFiles("static/templates/tunnel-tab.html")
	if err != nil {
		log.Printf("Error loading tunnel tab template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	
	// Render the tunnel tab content
	w.Header().Set("Content-Type", "text/html")
	if err := tunnelTabTemplate.Execute(w, nil); err != nil {
		log.Printf("Error rendering tunnel tab template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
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
