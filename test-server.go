package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for testing
	},
}

// getHeadersJSON returns headers as JSON string
func getHeadersJSON(r *http.Request) string {
	headers := make(map[string]string)
	for key, values := range r.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	jsonBytes, _ := json.Marshal(headers)
	return string(jsonBytes)
}

func maina() {
	port := "3000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	// WebSocket handlers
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

	// WebSocket echo endpoint
	http.HandleFunc("/ws/echo", func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer ws.Close()

		log.Printf("Echo WebSocket connection established on port %s", port)

		for {
			messageType, data, err := ws.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				return
			}

			// Echo the message back with a prefix
			echoData := append([]byte("Echo: "), data...)
			ws.WriteMessage(messageType, echoData)
		}
	})

	// WebSocket chat endpoint
	http.HandleFunc("/ws/chat", func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer ws.Close()

		log.Printf("Chat WebSocket connection established on port %s", port)

		// Send welcome message
		ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"chat_welcome","message":"Welcome to the chat room!"}`))

		for {
			messageType, data, err := ws.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				return
			}

			// Broadcast message to all connected clients (simplified - just echo back)
			response := fmt.Sprintf(`{"type":"chat_message","from":"server","message":"You said: %s"}`, string(data))
			ws.WriteMessage(messageType, []byte(response))
		}
	})

	// CORS middleware function
	corsHandler := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// Set CORS headers
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			
			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next(w, r)
		}
	}

	// HTTP API endpoints (must be before catch-all handler)
	http.HandleFunc("/api/status", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"running","port":"%s","timestamp":"%s"}`, port, time.Now().Format(time.RFC3339))
	}))

	http.HandleFunc("/api/echo", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		message := r.URL.Query().Get("message")
		if message == "" {
			message = "Hello from test server!"
		}
		fmt.Fprintf(w, `{"echo":"%s","timestamp":"%s"}`, message, time.Now().Format(time.RFC3339))
	}))

	http.HandleFunc("/api/test", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"method":"%s",
			"path":"%s",
			"headers":%s,
			"timestamp":"%s"
		}`, r.Method, r.URL.Path, getHeadersJSON(r), time.Now().Format(time.RFC3339))
	}))

	// Favicon handler
	http.HandleFunc("/favicon.ico", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.WriteHeader(http.StatusNoContent)
	}))

	// HTTP handler (catch-all, must be last)
	http.HandleFunc("/", corsHandler(func(w http.ResponseWriter, r *http.Request) {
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
        
        <h3>Available Endpoints:</h3>
        <div style="background: #f8f9fa; padding: 15px; border-radius: 4px; margin: 20px 0;">
            <h4>HTTP API:</h4>
            <ul>
                <li><code>GET /api/status</code> - Server status</li>
                <li><code>GET /api/echo?message=hello</code> - Echo API</li>
                <li><code>GET /api/test</code> - Request info</li>
            </ul>
            
            <h4>WebSocket:</h4>
            <ul>
                <li><code>ws://localhost:%s/ws</code> - Basic echo</li>
                <li><code>ws://localhost:%s/ws/echo</code> - Echo with prefix</li>
                <li><code>ws://localhost:%s/ws/chat</code> - Chat room</li>
            </ul>
        </div>
    </div>
</body>
</html>
`, port, port, port)
	}))

	log.Printf("Test server starting on port %s", port)
	log.Printf("Visit http://localhost:%s to test", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
