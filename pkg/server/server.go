package server

import (
	"html/template"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/cors"
	"github.com/jeethsuresh/tunnel/pkg/party"
	"github.com/jeethsuresh/tunnel/pkg/tunnel"
)

// InactiveTunnelData represents data for the inactive tunnel template
type InactiveTunnelData struct {
	Subdomain string
	LocalPort int
}

// Server represents the main server
type Server struct {
	tunnelManager     *tunnel.Manager
	partyManager      *party.PartyManager
	upgrader          websocket.Upgrader
	domain            string
	port              string
	homeTemplate      *template.Template
	inactiveTemplate  *template.Template
	partyTemplate     *template.Template
	partyTabTemplate  *template.Template
}

// NewServer creates a new server instance
func NewServer(domain, port string) *Server {
	log.Printf("Initializing server with domain: %s, port: %s", domain, port)
	
	// Load HTML templates
	homeTemplate, err := template.ParseFiles("static/templates/index.html")
	if err != nil {
		log.Fatal("Failed to load home template:", err)
	}
	log.Printf("Successfully loaded home template")
	
	inactiveTemplate, err := template.ParseFiles("static/templates/inactive-tunnel.html")
	if err != nil {
		log.Fatal("Failed to load inactive template:", err)
	}
	log.Printf("Successfully loaded inactive tunnel template")
	
	partyTemplate, err := template.ParseFiles("static/templates/party-tab.html")
	if err != nil {
		log.Fatal("Failed to load party template:", err)
	}
	log.Printf("Successfully loaded party template")
	
	// For now, use the same template for both full page and tab content
	partyTabTemplate := partyTemplate
	
	server := &Server{
		tunnelManager:    tunnel.NewManager(),
		partyManager:     party.NewPartyManager(),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		domain:           domain,
		port:             port,
		homeTemplate:     homeTemplate,
		inactiveTemplate: inactiveTemplate,
		partyTemplate:    partyTemplate,
		partyTabTemplate: partyTabTemplate,
	}
	
	log.Printf("Server initialized successfully with %d active rooms", len(server.partyManager.GetActiveRooms()))
	return server
}

// SetupRoutes configures all the HTTP routes
func (s *Server) SetupRoutes() *mux.Router {
	r := mux.NewRouter()
	
	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
	
	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tunnels", s.CreateTunnelHandler).Methods("POST")
	api.HandleFunc("/tunnels", s.ListTunnelsHandler).Methods("GET")
	
	// WebSocket routes
	r.HandleFunc("/ws", s.WebSocketHandler)
	r.HandleFunc("/ws/party/{roomID}", s.PartyWebSocketHandler)
	
	// Party routes
	r.HandleFunc("/party/{roomID}", s.PartyHandler).Methods("GET")
	r.HandleFunc("/party-tab", s.PartyTabHandler).Methods("GET")
	
	// Tab content routes
	r.HandleFunc("/tunnel-tab", s.TunnelTabHandler).Methods("GET")
	
	// Tunnel subdomain handler - catch all paths for subdomains
	r.PathPrefix("/").HandlerFunc(s.TunnelHandler).Host("{subdomain}." + s.domain)
	
	// Home page
	r.HandleFunc("/", s.HomeHandler)
	
	return r
}

// Start starts the server
func (s *Server) Start() error {
	// Setup routes
	r := s.SetupRoutes()
	
	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})
	
	handler := c.Handler(r)
	
	log.Printf("Starting tunnel server on port %s", s.port)
	log.Printf("Domain: %s", s.domain)
	log.Printf("Visit http://localhost:%s to manage tunnels", s.port)
	
	return http.ListenAndServe(":"+s.port, handler)
}

// GetTunnelManager returns the tunnel manager
func (s *Server) GetTunnelManager() *tunnel.Manager {
	return s.tunnelManager
}
