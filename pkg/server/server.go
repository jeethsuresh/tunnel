package server

import (
	"html/template"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/cors"
	"tunnel/pkg/tunnel"
)

// InactiveTunnelData represents data for the inactive tunnel template
type InactiveTunnelData struct {
	Subdomain string
	LocalPort int
}

// Server represents the main server
type Server struct {
	tunnelManager     *tunnel.Manager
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
		tunnelManager: tunnel.NewManager(),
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

// SetupRoutes configures all the HTTP routes
func (s *Server) SetupRoutes() *mux.Router {
	r := mux.NewRouter()
	
	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
	
	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tunnels", s.CreateTunnelHandler).Methods("POST")
	api.HandleFunc("/tunnels", s.ListTunnelsHandler).Methods("GET")
	
	// WebSocket route
	r.HandleFunc("/ws", s.WebSocketHandler)
	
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
