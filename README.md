# Tunnel Server

A simple SSH tunneling software similar to ngrok, built with Go, HTMX, and WebAssembly.

## Features

- **Web Interface**: Modern web UI powered by HTMX for tunnel management
- **Subdomain Routing**: Each tunnel gets its own subdomain (e.g., `myapp.yourdomain.com`)
- **WebSocket Communication**: Real-time tunnel data forwarding
- **Pure JavaScript**: Browser-based tunnel client using native JavaScript
- **Direct Localhost Access**: Connects directly to localhost from browser
- **Single Binary**: Easy deployment with a single Go binary

## How It Works

1. **Tunnel Creation**: Create tunnels through the web interface by specifying a subdomain and local port
2. **Browser Connection**: The web interface uses pure JavaScript to connect directly to the tunnel server
3. **Server-Side Localhost Access**: The server connects to your local services (bypassing browser restrictions)
4. **Subdomain Access**: Access your local services through subdomain URLs from any device
5. **Data Forwarding**: WebSocket connections forward data between the browser and your local services

### Architecture

```
Browser (JavaScript) <-> Tunnel Server <-> Local Service
     ^                        ^
     |                        |
External Client <-> Tunnel Server <-> Subdomain URL
```

## Quick Start

### Prerequisites

- Go 1.21 or later
- A domain name (or use localhost for testing)

### Build and Run

1. **Build the project**:
   ```bash
   ./build.sh
   ```

2. **Set environment variables** (optional):
   ```bash
   export TUNNEL_DOMAIN="yourdomain.com"
   export TUNNEL_PORT="8080"
   ```

3. **Run the tunnel server**:
   ```bash
   ./tunnel
   ```

4. **Access the web interface**:
   Open your browser and go to `http://localhost:8080`

### Creating a Tunnel

1. Enter a subdomain name (e.g., "myapp")
2. Enter the local port your service is running on (e.g., 3000)
3. Click "Create Tunnel"
4. Your service will be accessible at `https://myapp.yourdomain.com`

### Browser-Based Tunneling

The web interface uses pure JavaScript to establish tunnels directly from your browser. This allows you to:

- Create tunnels without installing additional software
- Connect directly to localhost services from the browser
- Manage multiple tunnels from a single interface
- Monitor tunnel status in real-time

## Configuration

### Environment Variables

- `TUNNEL_DOMAIN`: The domain name for your tunnel server (default: "localhost:8080")
- `TUNNEL_PORT`: The port to run the server on (default: "8080")

### DNS Setup

For production use, you'll need to configure DNS wildcard records:

```
*.yourdomain.com -> YOUR_SERVER_IP
yourdomain.com -> YOUR_SERVER_IP
```

## Architecture

### Components

1. **HTTP Server**: Serves the web interface and handles tunnel creation
2. **Tunnel Manager**: Manages active tunnels and their connections
3. **WebSocket Handler**: Handles real-time communication
4. **Subdomain Router**: Routes requests to appropriate tunnels
5. **WASM Client**: Browser-based tunnel client

### Data Flow

```
Browser (WASM) <-> WebSocket <-> Tunnel Server <-> Local Service
     ^                                                      ^
     |                                                      |
External Client <-> Subdomain URL <-> Tunnel Server <-> Local Service
```

## Development

### Project Structure

```
tunnel/
├── main.go              # Main server application
├── wasm/
│   └── main.go         # WebAssembly client
├── static/             # Static files (WASM, JS)
├── build.sh           # Build script
└── README.md          # This file
```

### Building WASM

The build script automatically compiles the WASM client:

```bash
cd wasm
GOOS=js GOARCH=wasm go build -o ../static/tunnel.wasm main.go
```

## Limitations

- **Browser Security**: Due to browser security restrictions, the WASM client cannot directly connect to localhost. This is a limitation of the current implementation.
- **HTTPS**: For production use, you'll need to set up SSL certificates for your domain.
- **Authentication**: The current implementation doesn't include authentication or access control.

## Security Considerations

- The current implementation allows all origins for CORS (development only)
- No authentication is implemented
- Consider adding rate limiting and access controls for production use

## License

This project is open source. Feel free to modify and distribute as needed.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.
