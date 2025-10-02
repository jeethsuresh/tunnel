# Design Document

## Overview

This design transforms the existing single-page tunnel management application into a master/detail view with two primary sections: the existing Tunnel functionality and a new Party chat system. The architecture maintains the current Go backend with Gorilla WebSocket, vanilla JavaScript frontend, and HTMX for DOM updates, while adding comprehensive real-time chat capabilities including text messaging, voice/video calls, and screen sharing.

## Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "Frontend (Browser)"
        A[Master/Detail UI] --> B[Tunnel Tab]
        A --> C[Party Tab]
        C --> D[Text Chat]
        C --> E[Voice/Video]
        C --> F[Screen Share]
    end
    
    subgraph "Backend (Go Server)"
        G[HTTP Router] --> H[Tunnel Handlers]
        G --> I[Party Handlers]
        I --> J[Chat Manager]
        I --> K[WebRTC Signaling]
    end
    
    subgraph "Communication"
        L[WebSocket - Tunnel]
        M[WebSocket - Chat]
        N[WebRTC P2P]
    end
    
    B -.-> L
    D -.-> M
    E -.-> N
    F -.-> N
    
    L -.-> H
    M -.-> J
```

### Directory Structure

```
pkg/
├── server/
│   ├── server.go           # Main server with routing
│   ├── handlers.go         # Existing tunnel handlers
│   ├── tunnel_handler.go   # Existing tunnel WebSocket logic
│   ├── party_handlers.go   # New chat HTTP handlers
│   └── party_websocket.go  # New chat WebSocket logic
├── tunnel/                 # Existing tunnel management (to be created)
│   ├── manager.go
│   ├── tunnel.go
│   └── connection.go
└── party/                  # New chat management
    ├── manager.go          # Chat room management
    ├── room.go             # Individual chat room
    ├── participant.go      # Chat participant
    └── message.go          # Chat message types

static/
├── templates/
│   ├── index.html          # Updated with master/detail layout
│   ├── tunnel-tab.html     # Tunnel content (extracted)
│   ├── party-tab.html      # Chat interface
│   └── inactive-tunnel.html # Existing
└── js/                     # New directory for organized JS
    ├── tunnel.js           # Tunnel-specific logic (extracted)
    ├── party.js            # Chat functionality
    └── webrtc.js           # WebRTC handling
```

## Components and Interfaces

### Frontend Components

#### Master/Detail Layout
- **Tab Navigation**: Simple tab switching between Tunnel and Party
- **Content Areas**: Dynamic content loading using HTMX
- **State Preservation**: Maintain tab state during navigation

#### Party Tab Components
- **Chat Interface**: Message list with auto-scroll and input field
- **Participant List**: Show active participants with status indicators
- **Media Controls**: Buttons for voice, video, and screen sharing
- **Room URL Display**: Shareable deep link with copy functionality

### Backend Components

#### Party Manager
```go
type PartyManager struct {
    rooms map[string]*Room
    mutex sync.RWMutex
}

func (pm *PartyManager) GetOrCreateRoom(roomID string) *Room
func (pm *PartyManager) DeleteRoom(roomID string)
func (pm *PartyManager) GetRoom(roomID string) *Room
```

#### Room
```go
type Room struct {
    ID           string
    Participants map[string]*Participant
    Messages     []Message
    CreatedAt    time.Time
    mutex        sync.RWMutex
}

func (r *Room) AddParticipant(p *Participant)
func (r *Room) RemoveParticipant(participantID string)
func (r *Room) BroadcastMessage(msg Message)
func (r *Room) GetRecentMessages(limit int) []Message
```

#### Participant
```go
type Participant struct {
    ID       string
    Name     string
    WSConn   *websocket.Conn
    RoomID   string
    JoinedAt time.Time
}
```

#### Message Types
```go
type MessageType string

const (
    TextMessage      MessageType = "text"
    JoinMessage      MessageType = "join"
    LeaveMessage     MessageType = "leave"
    WebRTCOffer      MessageType = "webrtc_offer"
    WebRTCAnswer     MessageType = "webrtc_answer"
    WebRTCCandidate  MessageType = "webrtc_candidate"
)

type Message struct {
    ID           string      `json:"id"`
    Type         MessageType `json:"type"`
    Content      string      `json:"content"`
    SenderID     string      `json:"sender_id"`
    SenderName   string      `json:"sender_name"`
    RoomID       string      `json:"room_id"`
    Timestamp    time.Time   `json:"timestamp"`
    WebRTCData   interface{} `json:"webrtc_data,omitempty"`
}
```

## Data Models

### URL Structure
- **Main App**: `/` - Master/detail interface
- **Party Deep Link**: `/party/{roomID}` - Direct room access
- **WebSocket Endpoints**:
  - `/ws` - Existing tunnel WebSocket
  - `/ws/party/{roomID}` - Chat room WebSocket

### WebSocket Message Protocol

#### Chat Messages
```json
{
  "type": "text|join|leave|webrtc_offer|webrtc_answer|webrtc_candidate",
  "content": "message content",
  "sender_id": "participant_id",
  "sender_name": "display_name",
  "timestamp": "2024-01-01T12:00:00Z",
  "webrtc_data": { /* WebRTC signaling data */ }
}
```

#### System Messages
```json
{
  "type": "participant_joined|participant_left|room_created",
  "participant_id": "id",
  "participant_name": "name",
  "participant_count": 5
}
```

### Room State Management
- **In-Memory Storage**: Rooms stored in memory with cleanup for empty rooms
- **Message History**: Keep last 100 messages per room
- **Participant Tracking**: Active WebSocket connections with heartbeat
- **Room Cleanup**: Remove empty rooms after 5 minutes of inactivity

## Error Handling

### WebSocket Connection Management
- **Connection Loss**: Automatic reconnection with exponential backoff
- **Message Delivery**: Best-effort delivery with client-side retry for critical messages
- **Participant Cleanup**: Remove participants on connection close with grace period

### WebRTC Error Handling
- **Browser Compatibility**: Feature detection with graceful degradation
- **Permission Errors**: Clear user messaging for camera/microphone access
- **Connection Failures**: Fallback to text chat with retry mechanisms

### Room Management Errors
- **Invalid Room IDs**: Generate new room if ID is malformed
- **Concurrent Access**: Thread-safe operations with proper locking
- **Resource Limits**: Limit participants per room (default: 10)

## Testing Strategy

### Unit Tests
- **Party Manager**: Room creation, deletion, and participant management
- **Message Handling**: Serialization, validation, and broadcasting
- **WebSocket Protocol**: Message parsing and response generation

### Integration Tests
- **End-to-End Chat Flow**: Send message from one client, receive on another
- **Room Lifecycle**: Create room, join participants, exchange messages, cleanup
- **WebRTC Signaling**: Offer/answer exchange through server coordination

### Browser Tests
- **Tab Navigation**: Switch between Tunnel and Party tabs
- **Real-time Updates**: Message display and participant list updates
- **WebRTC Features**: Voice/video call initiation and screen sharing

### Load Testing
- **Concurrent Rooms**: Multiple active chat rooms with participants
- **Message Throughput**: High-frequency message exchange
- **WebSocket Connections**: Many simultaneous connections per room

## Security Considerations

### Input Validation
- **Message Content**: Sanitize HTML and limit message length
- **Room IDs**: Validate format and prevent path traversal
- **Participant Names**: Sanitize and enforce length limits

### Rate Limiting
- **Message Frequency**: Limit messages per participant per minute
- **Room Creation**: Prevent spam room creation from single IP
- **WebSocket Connections**: Limit concurrent connections per IP

### WebRTC Security
- **STUN/TURN Configuration**: Use secure servers for NAT traversal
- **Peer Connection**: Validate signaling messages
- **Media Permissions**: Respect browser security policies

## Performance Considerations

### Memory Management
- **Message Cleanup**: Automatic cleanup of old messages
- **Room Cleanup**: Remove empty rooms to prevent memory leaks
- **Connection Pooling**: Efficient WebSocket connection management

### Scalability
- **Horizontal Scaling**: Design for future Redis-based room storage
- **Message Broadcasting**: Efficient fan-out for room participants
- **Static Asset Serving**: Leverage existing static file serving

### Browser Performance
- **DOM Updates**: Use HTMX for efficient partial updates
- **Message Rendering**: Virtual scrolling for large message histories
- **WebRTC Optimization**: Proper cleanup of media streams and connections