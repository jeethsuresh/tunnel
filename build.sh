#!/bin/bash

# Build the main server
echo "Building tunnel server..."
go build -o tunnel main.go

# Build the test server
echo "Building test server..."
go build -o test-server test-server.go

echo "Build complete!"
echo ""
echo "To run the system:"
echo "1. Start tunnel server: ./tunnel"
echo "2. Visit http://localhost:8080 to manage tunnels"
echo "3. Start your local service (e.g., ./test-server 3000)"
echo "4. Create a tunnel and click 'Start Tunnel' in the browser"
