#!/bin/bash

echo "🚇 Tunnel Server Demo"
echo "===================="
echo ""

# Check if tunnel server is running
if ! curl -s http://localhost:8080 > /dev/null; then
    echo "❌ Tunnel server is not running!"
    echo "Please start it with: ./tunnel"
    exit 1
fi

echo "✅ Tunnel server is running on http://localhost:8080"
echo ""

# Start test server in background
echo "🔧 Starting test server on port 3000..."
./test-server 3000 &
TEST_SERVER_PID=$!

# Wait a moment for server to start
sleep 2

echo "✅ Test server started (PID: $TEST_SERVER_PID)"
echo ""

# Create a tunnel
echo "🌐 Creating tunnel 'demo' for port 3000..."
TUNNEL_RESPONSE=$(curl -s -X POST -d "subdomain=demo&localPort=3000" http://localhost:8080/api/tunnels)
echo "$TUNNEL_RESPONSE"
echo ""

# Wait a moment
sleep 1

# List tunnels
echo "📋 Active tunnels:"
curl -s http://localhost:8080/api/tunnels
echo ""
echo ""

echo "🔍 How to test the complete system:"
echo ""
echo "1. 🌐 Web Interface: http://localhost:8080"
echo "   - Create and manage tunnels"
echo "   - Click 'Start Tunnel' to connect from browser"
echo ""
echo "2. 🧪 Test Service: http://localhost:3000"
echo "   - Your local service that will be tunneled"
echo ""
echo "3. 🚇 How it works:"
echo "   - Browser connects to tunnel subdomain via WebSocket"
echo "   - Server connects to your local service (port 3000)"
echo "   - Data flows: Browser ↔ Server ↔ Local Service"
echo "   - No local proxy needed - pure JavaScript!"
echo ""
echo "4. 🧪 Test the tunnel:"
echo "   - Open http://localhost:8080 in your browser"
echo "   - Click 'Start Tunnel' on the demo tunnel"
echo "   - The browser will connect directly to localhost:3000"
echo ""

# Cleanup function
cleanup() {
    echo ""
    echo "🧹 Cleaning up..."
    kill $TEST_SERVER_PID 2>/dev/null
    echo "✅ Demo complete!"
}

# Set up cleanup on script exit
trap cleanup EXIT

echo "Press Ctrl+C to stop the demo and cleanup..."
echo ""

# Keep the script running
while true; do
    sleep 1
done
