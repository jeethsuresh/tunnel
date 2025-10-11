package tunnel

import (
	"net"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Tunnel represents a tunnel connection
type Tunnel struct {
	ID                string
	Subdomain         string
	LocalPort         int
	WebSocketEndpoint string
	Connections       []*Connection
	CreatedAt         time.Time
	responseChannels  map[string]chan map[string]interface{}
	mutex             sync.RWMutex
}

// Connection represents a tunnel connection
type Connection struct {
	ID        string
	TunnelID  string
	WSConn    *websocket.Conn
	Conn      net.Conn
	CreatedAt time.Time
}

// Manager manages tunnels
type Manager struct {
	tunnels map[string]*Tunnel
	mutex   sync.RWMutex
}

// NewManager creates a new tunnel manager
func NewManager() *Manager {
	return &Manager{
		tunnels: make(map[string]*Tunnel),
	}
}

// NewTunnel creates a new tunnel
func NewTunnel(subdomain string, localPort int) *Tunnel {
	return &Tunnel{
		ID:                generateID(),
		Subdomain:         subdomain,
		LocalPort:         localPort,
		WebSocketEndpoint: "",
		Connections:       make([]*Connection, 0),
		CreatedAt:         time.Now(),
		responseChannels:  make(map[string]chan map[string]interface{}),
	}
}

// AddConnection adds a connection to the tunnel
func (t *Tunnel) AddConnection(conn *Connection) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.Connections = append(t.Connections, conn)
}

// RemoveConnection removes a connection from the tunnel
func (t *Tunnel) RemoveConnection(connID string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	for i, conn := range t.Connections {
		if conn.ID == connID {
			t.Connections = append(t.Connections[:i], t.Connections[i+1:]...)
			break
		}
	}
}

// HasActiveConnections checks if the tunnel has active connections
func (t *Tunnel) HasActiveConnections() bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return len(t.Connections) > 0
}

// GetActiveConnection returns the first active connection
func (t *Tunnel) GetActiveConnection() *Connection {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	if len(t.Connections) > 0 {
		return t.Connections[0]
	}
	return nil
}

// SetResponseChannel stores a response channel for a request ID
func (t *Tunnel) SetResponseChannel(requestID string, ch chan map[string]interface{}) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.responseChannels[requestID] = ch
}

// GetResponseChannel retrieves a response channel for a request ID
func (t *Tunnel) GetResponseChannel(requestID string) (chan map[string]interface{}, bool) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	ch, exists := t.responseChannels[requestID]
	return ch, exists
}

// DeleteResponseChannel removes a response channel for a request ID
func (t *Tunnel) DeleteResponseChannel(requestID string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.responseChannels, requestID)
}

// CreateTunnel creates a new tunnel in the manager
func (m *Manager) CreateTunnel(subdomain string, localPort int) *Tunnel {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	tunnel := NewTunnel(subdomain, localPort)
	m.tunnels[tunnel.ID] = tunnel
	return tunnel
}

// GetTunnel retrieves a tunnel by ID
func (m *Manager) GetTunnel(id string) (*Tunnel, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	tunnel, exists := m.tunnels[id]
	return tunnel, exists
}

// GetTunnelBySubdomain retrieves a tunnel by subdomain
func (m *Manager) GetTunnelBySubdomain(subdomain string) (*Tunnel, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	for _, tunnel := range m.tunnels {
		if tunnel.Subdomain == subdomain {
			return tunnel, true
		}
	}
	return nil, false
}

// ListTunnels returns all tunnels
func (m *Manager) ListTunnels() []*Tunnel {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	tunnels := make([]*Tunnel, 0, len(m.tunnels))
	for _, tunnel := range m.tunnels {
		tunnels = append(tunnels, tunnel)
	}
	return tunnels
}

// DeleteTunnel removes a tunnel
func (m *Manager) DeleteTunnel(id string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.tunnels, id)
}

// generateID generates a random ID
func generateID() string {
	// This is a simple implementation - in production you might want to use crypto/rand
	return time.Now().Format("20060102150405") + "-" + randomString(6)
}

// randomString generates a random string of given length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
