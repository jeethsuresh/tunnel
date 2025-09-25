package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	tunnelManager *TunnelManager
	upgrader      websocket.Upgrader
	domain        string
	port          string
}

// NewServer creates a new server instance
func NewServer(domain, port string) *Server {
	return &Server{
		tunnelManager: NewTunnelManager(),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		domain: domain,
		port:   port,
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
	tmpl := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Tunnel Server</title>
    <script src="https://unpkg.com/htmx.org@1.9.10"></script>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
            background: #f5f5f5;
        }
        .container {
            background: white;
            border-radius: 8px;
            padding: 30px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            margin-bottom: 30px;
        }
        .form-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            font-weight: 500;
        }
        input[type="text"], input[type="number"] {
            width: 100%;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-size: 16px;
        }
        button {
            background: #007bff;
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 16px;
            margin-right: 10px;
        }
        button:hover {
            background: #0056b3;
        }
        button:disabled {
            background: #ccc;
            cursor: not-allowed;
        }
        button.danger {
            background: #dc3545;
        }
        button.danger:hover {
            background: #c82333;
        }
        .tunnel-list {
            margin-top: 30px;
        }
        .tunnel-item {
            background: #f8f9fa;
            border: 1px solid #e9ecef;
            border-radius: 4px;
            padding: 15px;
            margin-bottom: 10px;
        }
        .tunnel-url {
            font-family: monospace;
            background: #e9ecef;
            padding: 5px 10px;
            border-radius: 3px;
            display: inline-block;
            margin: 5px 0;
        }
        .status {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 3px;
            font-size: 12px;
            font-weight: 500;
        }
        .status.active {
            background: #d4edda;
            color: #155724;
        }
        .status.inactive {
            background: #f8d7da;
            color: #721c24;
        }
        .error {
            color: #dc3545;
            margin-top: 10px;
        }
        .success {
            color: #28a745;
            margin-top: 10px;
        }
        .tunnel-status {
            margin-top: 20px;
            padding: 10px;
            border-radius: 4px;
            background: #e7f3ff;
            border: 1px solid #b3d9ff;
        }
        .tunnel-status.active {
            background: #d4edda;
            border-color: #c3e6cb;
        }
        .tunnel-status.error {
            background: #f8d7da;
            border-color: #f5c6cb;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚇 Tunnel Server</h1>
        
        <form hx-post="/api/tunnels" hx-target="#result" hx-swap="innerHTML">
            <div class="form-group">
                <label for="subdomain">Subdomain:</label>
                <input type="text" id="subdomain" name="subdomain" placeholder="myapp" required>
            </div>
            <div class="form-group">
                <label for="localPort">Local Port:</label>
                <input type="number" id="localPort" name="localPort" placeholder="3000" required>
            </div>
            <button type="submit">Create Tunnel</button>
        </form>
        
        <div id="result"></div>
        
        <div class="tunnel-list">
            <h3>Active Tunnels</h3>
            <div id="tunnels" hx-get="/api/tunnels" hx-trigger="load, every 2s">
                Loading...
            </div>
        </div>
        
        <div id="tunnel-status" class="tunnel-status">
            <strong>Tunnel Status:</strong> <span id="tunnel-status-text">No active tunnels</span>
        </div>
    </div>

    <script>
        // WebSocket connection for real-time updates
        const ws = new WebSocket('ws://' + window.location.host + '/ws');
        
        ws.onmessage = function(event) {
            const data = JSON.parse(event.data);
            if (data.type === 'tunnel_update') {
                htmx.trigger('#tunnels', 'htmx:trigger');
            }
        };
        
        ws.onopen = function() {
            console.log('WebSocket connected');
        };
        
        ws.onclose = function() {
            console.log('WebSocket disconnected');
        };
        
        // Tunnel management with pure JavaScript
        const tunnelConnections = new Map();
        
        function startTunnelFromBrowser(subdomain, localPort) {
            try {
                // Create a unique tunnel ID
                const tunnelId = subdomain + '_' + localPort + '_' + Date.now();
                console.log('🚀 [TUNNEL START] Starting tunnel for', subdomain, 'on port', localPort);
                console.log('🆔 [TUNNEL START] Tunnel ID:', tunnelId);
                
                // Connect directly to the tunnel subdomain
                const tunnelUrl = 'ws://' + subdomain + '.' + window.location.host;
                console.log('🔌 [TUNNEL START] Connecting to tunnel server:', tunnelUrl);
                const tunnelWs = new WebSocket(tunnelUrl);
                
                tunnelWs.onopen = function() {
                    console.log('✅ [TUNNEL START] Tunnel WebSocket connected for', subdomain);
                    
                    // Store the connection
                    tunnelConnections.set(tunnelId, {
                        ws: tunnelWs,
                        subdomain: subdomain,
                        localPort: localPort,
                        startTime: new Date(),
                        localWs: null
                    });
                    console.log('💾 [TUNNEL START] Connection stored in tunnelConnections');
                    
                    // Start the tunnel by sending a message to the server
                    const startMessage = {
                        type: 'tunnel_start',
                        localPort: localPort,
                        tunnelId: tunnelId
                    };
                    console.log('📤 [TUNNEL START] Sending start message:', startMessage);
                    tunnelWs.send(JSON.stringify(startMessage));
                    
                    alert('Tunnel started! Your local service on port ' + localPort + ' is now accessible at ' + subdomain + '.' + window.location.host);
                };
                
                tunnelWs.onmessage = function(event) {
                    console.log('📨 [TUNNEL] Message received from server:', event.data);
                    
                    try {
                        const data = JSON.parse(event.data);
                        console.log('📋 [TUNNEL] Parsed message type:', data.type);
                        
                        if (data.type === 'tunnel_ready') {
                            console.log('✅ [TUNNEL] Tunnel is ready for connections');
                        } else if (data.type === 'connect_to_localhost') {
                            console.log('🔗 [TUNNEL] Server wants browser to connect to localhost port', data.port);
                            // Connect to localhost from browser
                            connectToLocalhost(tunnelId, data.port);
                        } else if (data.type === 'http_request') {
                            console.log('🌐 [TUNNEL] Server wants browser to make HTTP request');
                            // Handle HTTP request from server
                            handleHttpRequest(tunnelId, data);
                        } else if (data.type === 'error') {
                            console.error('❌ [TUNNEL] Server error:', data.message);
                            alert('Tunnel error: ' + data.message);
                        } else {
                            console.log('ℹ️ [TUNNEL] Unknown message type:', data.type);
                        }
                    } catch (e) {
                        // Handle binary data or non-JSON messages
                        console.log('📦 [TUNNEL] Received binary/non-JSON data:', event.data);
                    }
                };
                
                tunnelWs.onclose = function() {
                    console.log('🔌 [TUNNEL] WebSocket closed for', subdomain);
                    console.log('🗑️ [TUNNEL] Removing connection from tunnelConnections');
                    tunnelConnections.delete(tunnelId);
                };
                
                tunnelWs.onerror = function(error) {
                    console.error('❌ [TUNNEL] WebSocket error:', error);
                    console.error('💥 [TUNNEL] Error details:', error.message);
                    alert('Error connecting to tunnel. Make sure your local service is running on port ' + localPort);
                };
                
            } catch (error) {
                console.error('💥 [TUNNEL] Error starting tunnel:', error);
                console.error('🚫 [TUNNEL] Error details:', error.message);
                alert('Error starting tunnel: ' + error.message);
            }
        }
        
        function connectToLocalhost(tunnelId, port) {
            const connection = tunnelConnections.get(tunnelId);
            if (!connection) {
                console.error('❌ [LOCALHOST] Tunnel connection not found:', tunnelId);
                return;
            }
            
            try {
                console.log('🔗 [LOCALHOST] Attempting to connect to localhost port', port);
                // Connect to localhost from browser
                const localWs = new WebSocket('ws://localhost:' + port);
                
                localWs.onopen = function() {
                    console.log('✅ [LOCALHOST] Connected to localhost port', port);
                    connection.localWs = localWs;
                    
                    // Set up data forwarding between tunnel and localhost
                    localWs.onmessage = function(event) {
                        console.log('📤 [LOCALHOST] Forwarding data from localhost to tunnel server');
                        connection.ws.send(event.data);
                    };
                    
                    connection.ws.onmessage = function(event) {
                        // Forward data from tunnel server to localhost
                        if (connection.localWs && connection.localWs.readyState === WebSocket.OPEN) {
                            console.log('📥 [LOCALHOST] Forwarding data from tunnel server to localhost');
                            connection.localWs.send(event.data);
                        }
                    };
                };
                
                localWs.onclose = function() {
                    console.log('🔌 [LOCALHOST] WebSocket closed for port', port);
                    connection.localWs = null;
                };
                
                localWs.onerror = function(error) {
                    console.error('❌ [LOCALHOST] WebSocket error:', error);
                    alert('Error connecting to localhost port ' + port + '. Make sure your local service supports WebSocket connections.');
                };
                
            } catch (error) {
                console.error('💥 [LOCALHOST] Error connecting to localhost:', error);
                alert('Error connecting to localhost port ' + port + ': ' + error.message);
            }
        }
        
        function handleHttpRequest(tunnelId, requestData) {
            const connection = tunnelConnections.get(tunnelId);
            if (!connection) {
                console.error('❌ Tunnel connection not found:', tunnelId);
                return;
            }
            
            try {
                // Make HTTP request to localhost
                const url = 'http://localhost:' + connection.localPort + requestData.path + 
                           (requestData.query ? '?' + requestData.query : '');
                
                console.log('🌐 [HTTP PROXY] Received request from tunnel server:');
                console.log('   📤 Method:', requestData.method);
                console.log('   🎯 Path:', requestData.path);
                console.log('   ❓ Query:', requestData.query || '(none)');
                console.log('   📋 Headers:', requestData.headers);
                console.log('   🔗 Target URL:', url);
                console.log('   🔢 Local Port from connection:', connection.localPort);
                
                fetch(url, {
                    method: requestData.method,
                    headers: requestData.headers,
                    body: requestData.body || undefined
                })
                .then(response => {
                    console.log('📥 [HTTP PROXY] Response received from localhost:');
                    console.log('   📊 Status:', response.status, response.statusText);
                    console.log('   📋 Response Headers:', Object.fromEntries(response.headers.entries()));
                    
                    // Get response body first
                    response.text().then(body => {
                        console.log('📄 [HTTP PROXY] Response body length:', body.length, 'characters');
                        console.log('📄 [HTTP PROXY] Response body preview:', body.substring(0, 200) + (body.length > 200 ? '...' : ''));
                        
                        // Send response back to tunnel server
                        const responseData = {
                            type: 'http_response',
                            request_id: requestData.request_id,
                            status: response.status,
                            statusText: response.statusText,
                            headers: Object.fromEntries(response.headers.entries()),
                            body: body
                        };
                        
                        connection.ws.send(JSON.stringify(responseData));
                        console.log('✅ [HTTP PROXY] Response sent back to tunnel server');
                        console.log('🔄 [HTTP PROXY] Request cycle complete');
                    });
                })
                .catch(error => {
                    console.error('❌ [HTTP PROXY] Request failed:', error);
                    console.error('   🚫 Error details:', error.message);
                    
                    // Send error response back to tunnel server
                    const errorResponse = {
                        type: 'http_error',
                        request_id: requestData.request_id,
                        error: error.message
                    };
                    connection.ws.send(JSON.stringify(errorResponse));
                    console.log('📤 [HTTP PROXY] Error response sent to tunnel server');
                });
                
            } catch (error) {
                console.error('💥 [HTTP PROXY] Unexpected error:', error);
            }
        }
        
        function stopTunnel(tunnelId) {
            const connection = tunnelConnections.get(tunnelId);
            if (connection) {
                connection.ws.close();
                tunnelConnections.delete(tunnelId);
                console.log('Tunnel stopped:', tunnelId);
            }
        }
        
        // Update status display
        function updateTunnelStatus() {
            const statusElement = document.getElementById('tunnel-status');
            const statusText = document.getElementById('tunnel-status-text');
            
            if (tunnelConnections.size > 0) {
                statusElement.className = 'tunnel-status active';
                statusText.textContent = 'Active tunnels: ' + tunnelConnections.size;
            } else {
                statusElement.className = 'tunnel-status';
                statusText.textContent = 'No active tunnels';
            }
        }
        
        // Update status every 5 seconds
        setInterval(updateTunnelStatus, 5000);
        updateTunnelStatus();
        
        // Add start tunnel buttons to tunnel items
        document.addEventListener('htmx:afterSwap', function(event) {
            if (event.target.id === 'tunnels') {
                // Add start tunnel functionality to each tunnel item
                const tunnelItems = event.target.querySelectorAll('.tunnel-item');
                tunnelItems.forEach(item => {
                    const subdomain = item.querySelector('strong').textContent;
                    const localPort = item.querySelector('small').textContent.match(/Local port: (\d+)/)[1];
                    
                    // Add start tunnel button if not already present
                    if (!item.querySelector('.start-tunnel-btn')) {
                        const startBtn = document.createElement('button');
                        startBtn.className = 'start-tunnel-btn';
                        startBtn.textContent = 'Start Tunnel';
                        startBtn.onclick = () => startTunnelFromBrowser(subdomain, parseInt(localPort));
                        item.appendChild(startBtn);
                    }
                });
            }
        });
    </script>
</body>
</html>
`
	
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, tmpl)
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
		fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Tunnel Not Active</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f0f0f0; }
        .container { background: white; padding: 30px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); text-align: center; }
        h1 { color: #333; }
        .info { background: #fff3cd; padding: 15px; border-radius: 4px; margin: 20px 0; border: 1px solid #ffeaa7; }
        .success { color: #28a745; font-weight: bold; }
        .button { background: #007bff; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; text-decoration: none; display: inline-block; margin: 10px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚇 Tunnel Not Active</h1>
        <div class="info">
            <p><strong>Subdomain:</strong> %s</p>
            <p><strong>Local Port:</strong> %d</p>
            <p>This tunnel is not currently active. You need to start it from the browser.</p>
        </div>
        <p>To activate this tunnel:</p>
        <ol style="text-align: left; max-width: 400px; margin: 0 auto;">
            <li>Go to <a href="http://localhost:8080">http://localhost:8080</a></li>
            <li>Find the tunnel for subdomain "%s"</li>
            <li>Click "Start Tunnel" button</li>
            <li>Make sure your local service is running on port %d</li>
        </ol>
        <a href="http://localhost:8080" class="button">Go to Tunnel Manager</a>
    </div>
</body>
</html>
`, tunnel.Subdomain, tunnel.LocalPort, tunnel.Subdomain, tunnel.LocalPort)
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
