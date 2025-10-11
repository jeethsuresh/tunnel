package main

import (
	"log"
	"os"

	"github.com/jeethsuresh/tunnel/pkg/server"
)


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
	
	// Create and start the server
	srv := server.NewServer(domain, port)
	if err := srv.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
