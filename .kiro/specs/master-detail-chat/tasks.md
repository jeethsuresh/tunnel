# Implementation Plan

- [x] 1. Create missing tunnel package infrastructure
  - Implement the tunnel package that's currently referenced but missing in the codebase
  - Create Manager, Tunnel, and Connection types to support existing tunnel_handler.go
  - _Requirements: 6.4, 6.5_

- [x] 2. Create party package foundation
  - [x] 2.1 Implement core party data structures
    - Create party package with Manager, Room, Participant, and Message types
    - Implement thread-safe room management with proper locking
    - Write unit tests for room creation, participant management, and message handling
    - _Requirements: 7.1, 7.2, 7.3_

  - [x] 2.2 Implement party WebSocket message protocol
    - Define WebSocket message types for text, join/leave, and WebRTC signaling
    - Create message serialization and validation functions
    - Write unit tests for message parsing and broadcasting
    - _Requirements: 2.2, 2.3, 7.4_

- [x] 3. Add party HTTP handlers and routing
  - [x] 3.1 Create party HTTP handlers
    - Implement party_handlers.go with room creation and deep link handling
    - Add routing for `/party/{roomID}` deep link URLs
    - Create party tab template with basic chat interface structure
    - _Requirements: 3.1, 3.2, 3.3_

  - [x] 3.2 Implement party WebSocket handler
    - Create party_websocket.go with WebSocket upgrade and message handling
    - Add `/ws/party/{roomID}` WebSocket endpoint routing
    - Implement participant join/leave logic with proper cleanup
    - _Requirements: 2.1, 2.6, 7.1, 7.5_

- [x] 4. Transform frontend to master/detail layout
  - [x] 4.1 Restructure main template for tabbed interface
    - Update index.html to include tab navigation and content areas
    - Extract existing tunnel functionality into tunnel-tab.html template
    - Implement tab switching logic using HTMX patterns
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [x] 4.2 Create party tab frontend structure
    - Build party-tab.html template with chat interface layout
    - Add message display area, input field, and participant list
    - Implement shareable URL display with copy functionality
    - _Requirements: 2.1, 3.1, 3.3_

- [x] 5. Implement real-time text chat functionality
  - [x] 5.1 Create chat WebSocket client
    - Implement JavaScript WebSocket connection for party rooms
    - Add message sending functionality with proper error handling
    - Create automatic reconnection logic with exponential backoff
    - _Requirements: 2.2, 2.6_

  - [x] 5.2 Implement chat message display
    - Create message rendering with participant names and timestamps
    - Add auto-scroll functionality for new messages
    - Implement HTMX integration for DOM updates
    - _Requirements: 2.3, 2.4, 2.5, 6.2_

- [x] 6. Add participant management and notifications
  - [x] 6.1 Implement participant join/leave notifications
    - Add system messages for participant events
    - Create participant list display with real-time updates
    - Implement proper participant cleanup on disconnect
    - _Requirements: 3.4, 7.1, 7.5_

  - [x] 6.2 Add participant status indicators
    - Show online/offline status for participants
    - Display participant count in room
    - Add typing indicators for active participants
    - _Requirements: 7.1, 7.2_

- [x] 7. Implement WebRTC signaling infrastructure
  - [x] 7.1 Create WebRTC signaling message types
    - Add offer, answer, and ICE candidate message types to party protocol
    - Implement server-side WebRTC message routing between participants
    - Create WebRTC signaling validation and error handling
    - _Requirements: 4.2, 4.3, 7.4_

  - [x] 7.2 Build WebRTC client foundation
    - Create webrtc.js with peer connection management
    - Implement offer/answer exchange through WebSocket signaling
    - Add ICE candidate handling and connection establishment
    - _Requirements: 4.1, 4.4_

- [x] 8. Add voice and video call functionality
  - [x] 8.1 Implement voice call features
    - Add voice call initiation and acceptance UI controls
    - Create audio stream capture and peer connection setup
    - Implement mute/unmute controls and audio indicators
    - _Requirements: 4.1, 4.2, 4.5_

  - [x] 8.2 Implement video call features
    - Add video call controls and camera stream capture
    - Create video display elements for local and remote streams
    - Implement camera on/off controls and video quality management
    - _Requirements: 4.3, 4.5_

- [x] 9. Add screen sharing capability
  - [x] 9.1 Implement screen sharing controls
    - Add screen share button and browser screen selection integration
    - Create screen stream capture using getDisplayMedia API
    - Implement screen sharing start/stop controls
    - _Requirements: 5.1, 5.2, 5.5_

  - [x] 9.2 Implement screen sharing display
    - Create screen sharing viewer for remote participants
    - Add screen sharing status indicators and notifications
    - Implement proper cleanup when screen sharing stops
    - _Requirements: 5.3, 5.4_

- [x] 10. Add error handling and browser compatibility
  - [x] 10.1 Implement WebRTC error handling
    - Add browser compatibility checks for WebRTC features
    - Create graceful degradation for unsupported features
    - Implement user-friendly error messages for permission issues
    - _Requirements: 4.6, 5.6_

  - [x] 10.2 Add comprehensive error handling
    - Implement WebSocket connection error recovery
    - Add input validation and sanitization for chat messages
    - Create rate limiting for message sending and room creation
    - _Requirements: 2.6, 6.1, 6.3_

- [x] 11. Integration testing and final wiring
  - [x] 11.1 Create end-to-end chat flow tests
    - Write integration tests for complete chat room lifecycle
    - Test message exchange between multiple participants
    - Verify WebRTC signaling and media stream functionality
    - _Requirements: 2.1, 2.2, 2.3, 4.1, 5.1_

  - [x] 11.2 Final integration and cleanup
    - Integrate all components with existing server startup
    - Add proper error handling and logging throughout
    - Verify HTMX integration and tab state preservation
    - _Requirements: 1.4, 6.1, 6.2, 6.3_