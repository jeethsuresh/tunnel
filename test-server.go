package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for testing
	},
}

func main() {
	port := "3000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	// WebSocket handler
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer ws.Close()

		log.Printf("WebSocket connection established on port %s", port)

		// Send welcome message
		ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"welcome","message":"Connected to test server on port `+port+`"}`))

		// Echo messages back
		for {
			messageType, data, err := ws.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				return
			}

			// Echo the message back
			ws.WriteMessage(messageType, data)
		}
	})

	// HTTP handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Test Server</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f0f0f0; }
        .container { background: white; padding: 30px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { color: #333; }
        .info { background: #e7f3ff; padding: 15px; border-radius: 4px; margin: 20px 0; }
        .success { color: #28a745; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎉 Test Server Running!</h1>
        <div class="info">
            <p><strong>Port:</strong> %s</p>
            <p><strong>Request:</strong> %s %s</p>
            <p><strong>Headers:</strong></p>
            <ul>
        `, port, r.Method, r.URL.Path)

		for name, values := range r.Header {
			for _, value := range values {
				fmt.Fprintf(w, "<li><strong>%s:</strong> %s</li>", name, value)
			}
		}

		fmt.Fprintf(w, `
            </ul>
        </div>
        <p class="success">This server is accessible through the tunnel!</p>
        <p>If you can see this page through a tunnel subdomain, the tunnel is working correctly.</p>
    </div>
</body>
</html>
`)
	})

	log.Printf("Test server starting on port %s", port)
	log.Printf("Visit http://localhost:%s to test", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
