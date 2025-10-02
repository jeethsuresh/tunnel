# Requirements Document

## Introduction

This feature transforms the existing single-page tunnel management interface into a master/detail view with two main tabs: the existing Tunnel functionality and a new Party tab with comprehensive chat capabilities. The Party tab will provide real-time text chat, voice/video communication, and screen sharing through WebRTC, all coordinated by the server with shareable deep links for instant room access.

## Requirements

### Requirement 1

**User Story:** As a user, I want to navigate between Tunnel and Party functionality through a tabbed interface, so that I can access both tunnel management and chat features in a unified application.

#### Acceptance Criteria

1. WHEN the application loads THEN the system SHALL display a master/detail view with two tabs: "Tunnel" and "Party"
2. WHEN I click the "Tunnel" tab THEN the system SHALL display the existing tunnel management interface
3. WHEN I click the "Party" tab THEN the system SHALL display the chat interface
4. WHEN I switch between tabs THEN the system SHALL preserve the state of each tab's content
5. IF no tab is explicitly selected THEN the system SHALL default to the "Tunnel" tab

### Requirement 2

**User Story:** As a user, I want to participate in real-time text chat with other participants, so that I can communicate instantly with others in the same chat room.

#### Acceptance Criteria

1. WHEN I enter the Party tab THEN the system SHALL display a text chat interface with message history
2. WHEN I type a message and press enter THEN the system SHALL send the message via WebSocket to all participants
3. WHEN another participant sends a message THEN the system SHALL display it immediately in my chat interface
4. WHEN a message is displayed THEN the system SHALL show the participant's name and timestamp
5. WHEN the chat area becomes full THEN the system SHALL automatically scroll to show the newest messages
6. IF the WebSocket connection is lost THEN the system SHALL attempt to reconnect automatically

### Requirement 3

**User Story:** As a user, I want to share a deep link to invite others to join my chat room, so that people can join the conversation immediately without additional setup.

#### Acceptance Criteria

1. WHEN I create or join a chat room THEN the system SHALL generate a unique shareable URL
2. WHEN someone visits the shareable URL THEN the system SHALL automatically join them to the corresponding chat room
3. WHEN I share the URL THEN the system SHALL display it prominently for easy copying
4. WHEN a new participant joins via the shared link THEN the system SHALL notify existing participants
5. IF the chat room doesn't exist THEN the system SHALL create it automatically when the first person joins

### Requirement 4

**User Story:** As a user, I want to engage in voice and video calls with other participants, so that I can have richer communication beyond text chat.

#### Acceptance Criteria

1. WHEN I am in a chat room THEN the system SHALL provide buttons to start voice and video calls
2. WHEN I initiate a voice call THEN the system SHALL use WebRTC to establish peer-to-peer audio communication
3. WHEN I initiate a video call THEN the system SHALL use WebRTC to establish peer-to-peer video communication
4. WHEN another participant starts a call THEN the system SHALL notify me and allow me to join
5. WHEN I join a call THEN the system SHALL display appropriate controls for muting/unmuting and camera on/off
6. IF WebRTC is not supported THEN the system SHALL display an appropriate error message

### Requirement 5

**User Story:** As a user, I want to share my screen with other participants, so that I can demonstrate applications or collaborate on visual content.

#### Acceptance Criteria

1. WHEN I am in a chat room THEN the system SHALL provide a screen sharing button
2. WHEN I click screen share THEN the system SHALL prompt me to select which screen or application to share
3. WHEN I start screen sharing THEN the system SHALL broadcast my screen to all participants via WebRTC
4. WHEN another participant shares their screen THEN the system SHALL display their screen in my interface
5. WHEN screen sharing is active THEN the system SHALL provide controls to stop sharing
6. IF screen sharing is not supported by the browser THEN the system SHALL display an appropriate error message

### Requirement 6

**User Story:** As a developer, I want the chat functionality to integrate seamlessly with the existing HTMX architecture, so that the application maintains consistent patterns and performance.

#### Acceptance Criteria

1. WHEN implementing the chat interface THEN the system SHALL use HTMX for DOM updates where appropriate
2. WHEN WebSocket messages are received THEN the system SHALL update the DOM using HTMX patterns
3. WHEN the user interacts with chat elements THEN the system SHALL follow existing HTMX conventions for form handling
4. WHEN the application loads THEN the system SHALL maintain the existing small file structure and packaging approach
5. IF new Go packages are needed THEN the system SHALL follow the existing pkg/ directory structure

### Requirement 7

**User Story:** As a user, I want the chat rooms to be coordinated by the server, so that all participants see consistent state and message ordering.

#### Acceptance Criteria

1. WHEN participants join a chat room THEN the server SHALL maintain a list of active participants
2. WHEN a message is sent THEN the server SHALL broadcast it to all participants in the correct order
3. WHEN a participant joins or leaves THEN the server SHALL notify other participants
4. WHEN WebRTC signaling occurs THEN the server SHALL coordinate the peer-to-peer connection setup
5. IF a participant disconnects unexpectedly THEN the server SHALL clean up their session after a timeout period