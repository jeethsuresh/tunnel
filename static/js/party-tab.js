/**
 * Party Tab Controller
 * Manages the party chat tab functionality, initialization, and coordination
 */
class PartyTabController {
    constructor() {
        this.initialized = false;
        this.roomID = null;
        this.roomURL = null;
        this.participantName = 'User' + Math.floor(Math.random() * 1000);
        this.wsClient = null;
        this.messageDisplay = null;
        this.webrtcManager = null;
        this.lastJoinAttempt = 0;
        this.connectionStartTime = null;
        this.initRetryCount = 0;
        this.maxInitRetries = 10;
    }

    /**
     * Initialize the party tab with room data from server
     */
    init(roomID, roomURL) {
        console.log('PartyTabController.init called with:', roomID, roomURL);

        // Allow re-initialization for HTMX reloads
        if (this.initialized) {
            console.log('Party tab already initialized, reinitializing...');
            this.initialized = false;
        }

        this.roomID = roomID;
        this.roomURL = roomURL;
        this.initialized = true;

        console.log('Initializing party tab with room:', roomID, 'URL:', roomURL);

        this.waitForDependencies();
    }

    /**
     * Wait for required JavaScript classes to be loaded
     */
    waitForDependencies() {
        if (typeof PartyWebSocketClient !== 'undefined' &&
            typeof PartyMessageDisplay !== 'undefined') {
            this.initializeChat();
        } else {
            this.initRetryCount++;
            if (this.initRetryCount > this.maxInitRetries) {
                console.error('Failed to load required classes after maximum retries');
                this.showError('Failed to load chat components. Please refresh the page.');
                return;
            }

            console.log(`Waiting for dependencies... (attempt ${this.initRetryCount}/${this.maxInitRetries})`);
            setTimeout(() => this.waitForDependencies(), 500);
        }
    }

    /**
     * Initialize the chat system
     */
    initializeChat() {
        console.log('Initializing chat system...');

        // Validate DOM elements
        if (!this.validateDOM()) {
            return;
        }

        // Use fallback room ID if needed
        if (!this.roomID || this.roomID === '') {
            this.roomID = this.generateRoomID();
            this.roomURL = window.location.origin + '/party/' + this.roomID;
            this.updateRoomURLDisplay();
        }

        // Initialize message display
        this.initializeMessageDisplay();

        // Set up event listeners
        this.setupEventListeners();

        // Set up copy functionality if not available
        this.setupCopyFunctionality();

        console.log('Party tab initialization complete');
    }

    /**
     * Validate required DOM elements exist
     */
    validateDOM() {
        const requiredElements = ['messages', 'message-input', 'send-btn', 'join-btn'];
        for (const id of requiredElements) {
            if (!document.getElementById(id)) {
                console.error(`Required element not found: ${id}`);
                return false;
            }
        }
        return true;
    }

    /**
     * Initialize the message display system
     */
    initializeMessageDisplay() {
        try {
            this.messageDisplay = new PartyMessageDisplay('messages', {
                maxMessages: 500,
                autoScroll: true,
                showTimestamps: true,
                groupMessages: true,
                animateNewMessages: true
            });

            this.messageDisplay.setCurrentUser(this.participantName);
            this.messageDisplay.addSystemMessage('Party chat initialized successfully!', 'info');

            console.log('Message display initialized successfully');
        } catch (error) {
            console.error('Failed to initialize message display:', error);
            this.showError('Failed to initialize chat display');
        }
    }

    /**
     * Set up event listeners
     */
    setupEventListeners() {
        // Page visibility handling
        document.addEventListener('visibilitychange', () => this.handleVisibilityChange());

        // Page unload handling
        window.addEventListener('beforeunload', () => this.handlePageUnload());

        // Message input handling
        const messageInput = document.getElementById('message-input');
        if (messageInput) {
            messageInput.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') {
                    this.sendMessage();
                }
            });
        }

        // HTMX after swap handling
        document.addEventListener('htmx:afterSwap', (event) => {
            if (event.target.id === 'party-tab') {
                console.log('Party tab reloaded via HTMX');
                this.initialized = false;
                this.initRetryCount = 0;
                this.waitForDependencies();
            }
        });
    }

    /**
     * Join the chat room
     */
    joinRoom() {
        console.log('Joining room:', this.roomID);

        // Prevent multiple connections
        if (this.wsClient && (this.wsClient.isConnected || this.wsClient.isConnecting)) {
            console.log('Already connected or connecting, ignoring join request');
            return;
        }

        // Prevent rapid successive calls
        if (Date.now() - this.lastJoinAttempt < 2000) {
            console.log('Join room called too quickly, ignoring');
            return;
        }
        this.lastJoinAttempt = Date.now();

        // Disconnect existing client
        if (this.wsClient) {
            this.wsClient.disconnect();
            this.wsClient = null;
        }

        // Ensure room ID is available
        if (!this.roomID) {
            this.roomID = this.generateRoomID();
            this.roomURL = window.location.origin + '/party/' + this.roomID;
            this.updateRoomURLDisplay();
        }

        // Create WebSocket client
        this.createWebSocketClient();

        // Connect to room
        this.wsClient.connect();

        // Update join button
        this.updateJoinButton();
    }

    /**
     * Create WebSocket client with event handlers
     */
    createWebSocketClient() {
        this.wsClient = new PartyWebSocketClient(this.roomID, this.participantName, {
            onConnecting: (data) => this.handleConnecting(data),
            onConnected: (data) => this.handleConnected(data),
            onDisconnected: (data) => this.handleDisconnected(data),
            onTextMessage: (message) => this.handleTextMessage(message),
            onParticipantJoined: (message) => this.handleParticipantJoined(message),
            onParticipantLeft: (message) => this.handleParticipantLeft(message),
            onParticipantList: (data) => this.handleParticipantList(data),
            onTypingStart: (data) => this.handleTypingStart(data),
            onTypingStop: (data) => this.handleTypingStop(data),
            onWebRTCMessage: (data) => this.handleWebRTCMessage(data),
            onError: (error) => this.handleError(error),
            onValidationError: (error) => this.handleValidationError(error),
            onRateLimitExceeded: (data) => this.handleRateLimitExceeded(data),
            onNetworkLost: () => this.handleNetworkLost(),
            onNetworkRestored: () => this.handleNetworkRestored(),
            onReconnectScheduled: (data) => this.handleReconnectScheduled(data),
            onReconnectFailed: (data) => this.handleReconnectFailed(data)
        });
    }

    /**
     * Send a text message
     */
    sendMessage() {
        const messageInput = document.getElementById('message-input');
        if (!messageInput || !this.wsClient || !this.wsClient.isConnected) {
            console.log('Cannot send message - input:', !!messageInput, 'client:', !!this.wsClient, 'connected:', this.wsClient?.isConnected);
            return;
        }

        const message = messageInput.value.trim();
        if (message) {
            console.log('Sending message:', message);
            this.wsClient.sendMessage(message);
            messageInput.value = '';
        }
    }

    /**
     * Update connection status display
     */
    updateConnectionStatus(status, message) {
        const statusElement = document.getElementById('connection-status');
        if (statusElement) {
            statusElement.className = `connection-status ${status}`;
            statusElement.textContent = message;
        }
    }

    /**
     * Enable chat input controls
     */
    enableChatInput() {
        const messageInput = document.getElementById('message-input');
        const sendBtn = document.getElementById('send-btn');

        if (messageInput) messageInput.disabled = false;
        if (sendBtn) sendBtn.disabled = false;
    }

    /**
     * Disable chat input controls
     */
    disableChatInput() {
        const messageInput = document.getElementById('message-input');
        const sendBtn = document.getElementById('send-btn');

        if (messageInput) messageInput.disabled = true;
        if (sendBtn) sendBtn.disabled = true;
    }

    /**
     * Update join button state
     */
    updateJoinButton() {
        const joinBtn = document.getElementById('join-btn');
        if (joinBtn) {
            joinBtn.textContent = '🔄 Reconnect';
            joinBtn.onclick = () => {
                if (this.wsClient) {
                    console.log('Manual reconnect requested');
                    this.wsClient.reconnectAttempts = 0;
                    this.wsClient.connect();
                }
            };
        }
    }

    /**
     * Update room URL display
     */
    updateRoomURLDisplay() {
        const urlElement = document.getElementById('room-url-text');
        if (urlElement && this.roomURL) {
            urlElement.textContent = this.roomURL;
        }
    }

    /**
     * Generate a random room ID
     */
    generateRoomID() {
        return 'room-' + Math.random().toString(36).substr(2, 9);
    }

    /**
     * Show error message to user
     */
    showError(message) {
        if (this.messageDisplay) {
            this.messageDisplay.addSystemMessage(message, 'error');
        } else {
            alert(message);
        }
    }

    // Event Handlers
    handleVisibilityChange() {
        if (document.hidden) {
            console.log('Page became hidden, reducing reconnection frequency');
            if (this.wsClient) {
                this.wsClient.updateReconnectionSettings({
                    baseReconnectDelay: 15000,
                    maxReconnectAttempts: 2
                });

                if (this.wsClient.isConnected) {
                    this.updateConnectionStatus('connected', 'Connected (tab inactive - reduced activity)');
                }
            }

            if (this.messageDisplay) {
                this.messageDisplay.addSystemMessage('Tab became inactive - connection activity reduced to save resources', 'info');
            }
        } else {
            console.log('Page became visible, restoring normal reconnection behavior');
            if (this.wsClient) {
                this.wsClient.updateReconnectionSettings({
                    baseReconnectDelay: 5000,
                    maxReconnectAttempts: 3
                });

                if (this.wsClient.isConnected) {
                    this.updateConnectionStatus('connected', 'Connected to chat room');
                }

                if (!this.wsClient.isConnected && !this.wsClient.isConnecting) {
                    console.log('Page visible and disconnected, attempting immediate reconnect');
                    if (this.messageDisplay) {
                        this.messageDisplay.addSystemMessage('Tab became active - reconnecting...', 'info');
                    }
                    setTimeout(() => {
                        if (this.wsClient && !this.wsClient.isConnected) {
                            this.wsClient.reconnectAttempts = 0;
                            this.wsClient.connect();
                        }
                    }, 500);
                }
            }

            if (this.messageDisplay) {
                this.messageDisplay.addSystemMessage('Tab became active - full connection activity restored', 'info');
            }
        }
    }

    handlePageUnload() {
        console.log('Page unloading, closing WebSocket connection');
        if (this.wsClient) {
            this.wsClient.shouldReconnect = false;
            this.wsClient.disconnect();
        }
    }

    handleConnecting(data) {
        console.log('Connecting to party room, attempt:', data.attempt);
        this.updateConnectionStatus('connecting', `Connecting to chat room... (attempt ${data.attempt})`);
    }

    handleConnected(data) {
        console.log('Connected to party room:', data.roomID);
        const statusMessage = document.hidden
            ? 'Connected (tab inactive - reduced activity)'
            : 'Connected to chat room';
        this.updateConnectionStatus('connected', statusMessage);
        this.enableChatInput();
        this.connectionStartTime = Date.now();
        this.updateJoinButton();
        this.initializeWebRTC();
    }

    handleDisconnected(data) {
        console.log('Disconnected from party room:', data);
        this.updateConnectionStatus('disconnected', data.userMessage || 'Disconnected from chat room');
        this.disableChatInput();

        if (this.connectionStartTime) {
            const duration = Date.now() - this.connectionStartTime;
            console.log(`Connection lasted ${Math.round(duration / 1000)} seconds`);
            if (duration < 5000) {
                console.warn('Very short connection duration, possible connection issue');
            }
        }

        this.cleanupMediaResources();
    }

    handleTextMessage(message) {
        console.log('Received text message:', message);
        if (this.messageDisplay) {
            this.messageDisplay.addMessage(message);
        }
    }

    handleParticipantJoined(message) {
        if (this.messageDisplay) {
            const content = message.content || `${message.sender_name} joined the chat`;
            this.messageDisplay.addSystemMessage(content, 'join');
        }
    }

    handleParticipantLeft(message) {
        if (this.messageDisplay) {
            const content = message.content || `${message.sender_name} left the chat`;
            this.messageDisplay.addSystemMessage(content, 'leave');
        }
    }

    handleParticipantList(data) {
        // Update participant list display
        console.log('Participant list updated:', data);
        // Implementation would go here for updating the UI
    }

    handleTypingStart(data) {
        console.log('Typing started:', data);
        // Implementation for typing indicators
    }

    handleTypingStop(data) {
        console.log('Typing stopped:', data);
        // Implementation for typing indicators
    }

    handleWebRTCMessage(data) {
        if (this.webrtcManager) {
            this.webrtcManager.handleSignalingMessage(data);
        }
    }

    handleError(error) {
        console.error('WebSocket error:', error);
        this.showError('Connection error occurred');
    }

    handleValidationError(error) {
        console.error('Validation error:', error);
        this.showError('Message validation failed');
    }

    handleRateLimitExceeded(data) {
        console.warn('Rate limit exceeded:', data);
        this.showError('Sending messages too quickly. Please slow down.');
    }

    handleNetworkLost() {
        console.log('Network connection lost');
        this.updateConnectionStatus('disconnected', 'Network connection lost - attempting to reconnect...');
    }

    handleNetworkRestored() {
        console.log('Network connection restored');
        this.updateConnectionStatus('connecting', 'Network restored - reconnecting...');
    }

    handleReconnectScheduled(data) {
        console.log('Reconnect scheduled:', data);
        this.updateConnectionStatus('connecting', `Reconnecting in ${Math.round(data.delay / 1000)} seconds...`);
    }

    handleReconnectFailed(data) {
        console.error('Reconnect failed:', data);
        this.updateConnectionStatus('disconnected', 'Failed to reconnect. Click "Reconnect" to try again.');
    }

    // WebRTC Methods
    initializeWebRTC() {
        if (typeof WebRTCManager !== 'undefined' && WebRTCManager.isSupported()) {
            const participantId = 'participant_' + Date.now();
            this.webrtcManager = new WebRTCManager(this.wsClient.ws, participantId, this.participantName);
            console.log('WebRTC manager initialized');
        } else {
            console.warn('WebRTC not supported in this browser');
            if (this.messageDisplay) {
                this.messageDisplay.addSystemMessage('WebRTC not supported - voice/video calls unavailable', 'warning');
            }
        }
    }

    cleanupMediaResources() {
        if (this.webrtcManager) {
            this.webrtcManager.cleanup();
        }
    }

    // Copy functionality setup
    setupCopyFunctionality() {
        if (!window.copyRoomURL) {
            console.log('Setting up copy functionality for party tab');
            window.copyRoomURL = () => {
                const urlElement = document.getElementById('room-url-text');
                const urlToCopy = urlElement ? urlElement.textContent.trim() : null;

                if (!urlToCopy || urlToCopy === 'Loading room URL...') {
                    console.error('No valid room URL available to copy');
                    alert('Error: No room URL available to copy');
                    return;
                }

                this.copyToClipboard(urlToCopy);
            };
        }
    }

    copyToClipboard(text) {
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).then(() => {
                this.showCopyFeedback(true);
            }).catch((error) => {
                console.error('Clipboard API failed:', error);
                this.fallbackCopy(text);
            });
        } else {
            this.fallbackCopy(text);
        }
    }

    fallbackCopy(text) {
        try {
            const textArea = document.createElement('textarea');
            textArea.value = text;
            textArea.style.position = 'fixed';
            textArea.style.left = '-999999px';
            textArea.style.top = '-999999px';
            document.body.appendChild(textArea);
            textArea.focus();
            textArea.select();

            const successful = document.execCommand('copy');
            document.body.removeChild(textArea);

            this.showCopyFeedback(successful);

            if (!successful) {
                alert('Failed to copy URL. Please copy manually: ' + text);
            }
        } catch (error) {
            console.error('Fallback copy error:', error);
            this.showCopyFeedback(false);
            alert('Failed to copy URL. Please copy manually: ' + text);
        }
    }

    showCopyFeedback(success) {
        const btn = document.querySelector('.copy-btn');
        if (btn) {
            const originalText = btn.textContent;
            const originalBackground = btn.style.background;

            if (success) {
                btn.textContent = 'Copied!';
                btn.style.background = '#28a745';
            } else {
                btn.textContent = 'Failed';
                btn.style.background = '#dc3545';
            }

            setTimeout(() => {
                btn.textContent = originalText;
                btn.style.background = originalBackground;
            }, 2000);
        }
    }
}

// Factory function to create party tab controller
window.createPartyTabController = function () {
    console.log('party-tab.js: Creating PartyTabController instance...');
    try {
        const controller = new PartyTabController();
        console.log('party-tab.js: PartyTabController created successfully');
        return controller;
    } catch (error) {
        console.error('party-tab.js: Error creating PartyTabController:', error);
        return null;
    }
};

// Create global instance
console.log('party-tab.js: Script loaded, creating global controller instance...');
window.partyTabController = window.createPartyTabController();

// Global functions for backward compatibility - define immediately and override any placeholders
window.joinRoom = function () {
    console.log('joinRoom called, controller available:', !!window.partyTabController);
    if (window.partyTabController) {
        window.partyTabController.joinRoom();
    } else {
        console.error('PartyTabController not available');
    }
};

window.sendMessage = function () {
    console.log('sendMessage called, controller available:', !!window.partyTabController);
    if (window.partyTabController) {
        window.partyTabController.sendMessage();
    } else {
        console.error('PartyTabController not available');
    }
};

window.scrollToBottomManual = function () {
    const messagesContainer = document.getElementById('messages');
    if (messagesContainer) {
        messagesContainer.scrollTop = messagesContainer.scrollHeight;
    }
};

// Media control functions (placeholders for WebRTC functionality)
window.toggleVoice = function () {
    console.log('Voice toggle not implemented');
};

window.toggleVideo = function () {
    console.log('Video toggle not implemented');
};

window.toggleScreenShare = function () {
    console.log('Screen share toggle not implemented');
};

window.toggleMute = function () {
    console.log('Mute toggle not implemented');
};

window.toggleCamera = function () {
    console.log('Camera toggle not implemented');
};

window.adjustVolume = function (value) {
    console.log('Volume adjust not implemented:', value);
};
// Debug: Verify script execution
console.log('party-tab.js: Script execution completed');
console.log('party-tab.js: window.partyTabController available:', !!window.partyTabController);
console.log('party-tab.js: window.joinRoom available:', !!window.joinRoom);