/**
 * Party WebSocket Client
 * Handles real-time communication for party chat rooms
 */

class PartyWebSocketClient {
    constructor(roomID, participantName, callbacks = {}) {
        this.roomID = roomID;
        this.participantName = participantName;
        this.callbacks = callbacks;
        
        // Connection state
        this.ws = null;
        this.isConnected = false;
        this.isConnecting = false;
        this.shouldReconnect = true;
        
        // Reconnection logic
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 3; // Further reduced
        this.baseReconnectDelay = 5000; // 5 seconds (increased)
        this.maxReconnectDelay = 30000; // 30 seconds
        this.reconnectTimer = null;
        this.lastReconnectAttempt = 0;
        
        // Error tracking
        this.errorCount = 0;
        this.lastError = null;
        this.connectionErrors = [];
        this.maxErrorHistory = 10;
        
        // Rate limiting
        this.rateLimitWindow = null;
        
        // Message queue for offline messages
        this.messageQueue = [];
        this.maxQueueSize = 50;
        
        // Heartbeat
        this.heartbeatInterval = null;
        this.heartbeatTimeout = null;
        this.heartbeatIntervalMs = 30000; // 30 seconds
        this.heartbeatTimeoutMs = 65000; // 65 seconds (longer than server ping interval)
        
        // Bind methods
        this.connect = this.connect.bind(this);
        this.disconnect = this.disconnect.bind(this);
        this.sendMessage = this.sendMessage.bind(this);
        this.handleOpen = this.handleOpen.bind(this);
        this.handleMessage = this.handleMessage.bind(this);
        this.handleClose = this.handleClose.bind(this);
        this.handleError = this.handleError.bind(this);
        this.handleNetworkChange = this.handleNetworkChange.bind(this);
        
        // Set up network monitoring
        this.setupNetworkMonitoring();
    }
    
    /**
     * Connect to the WebSocket server
     */
    connect() {
        if (this.isConnecting || this.isConnected) {
            console.log('Already connecting or connected, ignoring connect request');
            return;
        }
        
        // Close any existing connection first
        if (this.ws && this.ws.readyState !== WebSocket.CLOSED) {
            console.log('Closing existing connection before reconnecting');
            this.ws.close();
        }
        
        this.isConnecting = true;
        this.shouldReconnect = true;
        
        // Clear any existing reconnect timer
        if (this.reconnectTimer) {
            clearTimeout(this.reconnectTimer);
            this.reconnectTimer = null;
        }
        
        // Determine WebSocket URL
        const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsURL = `${wsProtocol}//${window.location.host}/ws/party/${this.roomID}`;
        
        console.log(`Connecting to party room: ${this.roomID}`);
        this.triggerCallback('onConnecting', { roomID: this.roomID, attempt: this.reconnectAttempts + 1 });
        
        try {
            this.ws = new WebSocket(wsURL);
            this.ws.onopen = this.handleOpen;
            this.ws.onmessage = this.handleMessage;
            this.ws.onclose = this.handleClose;
            this.ws.onerror = this.handleError;
        } catch (error) {
            console.error('Failed to create WebSocket connection:', error);
            this.isConnecting = false;
            this.scheduleReconnect();
        }
    }
    
    /**
     * Disconnect from the WebSocket server
     */
    disconnect() {
        this.shouldReconnect = false;
        
        // Clear timers
        if (this.reconnectTimer) {
            clearTimeout(this.reconnectTimer);
            this.reconnectTimer = null;
        }
        this.stopHeartbeat();
        
        // Send leave message if connected
        if (this.isConnected) {
            this.sendLeaveMessage();
        }
        
        // Close WebSocket
        if (this.ws) {
            this.ws.close(1000, 'User disconnected');
            this.ws = null;
        }
        
        this.isConnected = false;
        this.isConnecting = false;
        this.reconnectAttempts = 0;
        
        console.log('Disconnected from party room');
        this.triggerCallback('onDisconnected');
    }
    
    /**
     * Send a text message with validation and rate limiting
     */
    sendMessage(content) {
        // Input validation
        const validationResult = this.validateMessage(content);
        if (!validationResult.valid) {
            console.warn('Message validation failed:', validationResult.error);
            if (this.callbacks.onValidationError) {
                this.callbacks.onValidationError(validationResult.error);
            }
            return false;
        }
        
        // Rate limiting check
        if (!this.checkRateLimit()) {
            console.warn('Rate limit exceeded');
            if (this.callbacks.onRateLimitExceeded) {
                this.callbacks.onRateLimitExceeded();
            }
            return false;
        }
        
        const message = {
            type: 'text',
            content: this.sanitizeMessage(content.trim()),
            sender_name: this.participantName,
            timestamp: new Date().toISOString()
        };
        
        return this.sendRawMessage(message);
    }
    
    /**
     * Validate message content
     */
    validateMessage(content) {
        if (!content) {
            return { valid: false, error: 'Message cannot be empty' };
        }
        
        if (typeof content !== 'string') {
            return { valid: false, error: 'Message must be a string' };
        }
        
        const trimmed = content.trim();
        if (trimmed.length === 0) {
            return { valid: false, error: 'Message cannot be empty or only whitespace' };
        }
        
        if (trimmed.length > 1000) {
            return { valid: false, error: 'Message is too long (maximum 1000 characters)' };
        }
        
        // Check for potentially harmful content
        const suspiciousPatterns = [
            /<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi,
            /javascript:/gi,
            /on\w+\s*=/gi,
            /<iframe\b[^>]*>/gi
        ];
        
        for (const pattern of suspiciousPatterns) {
            if (pattern.test(trimmed)) {
                return { valid: false, error: 'Message contains potentially harmful content' };
            }
        }
        
        return { valid: true };
    }
    
    /**
     * Sanitize message content
     */
    sanitizeMessage(content) {
        // Basic HTML entity encoding
        return content
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#x27;')
            .replace(/\//g, '&#x2F;');
    }
    
    /**
     * Check rate limiting
     */
    checkRateLimit() {
        const now = Date.now();
        const windowMs = 60000; // 1 minute
        const maxMessages = 30; // 30 messages per minute
        
        // Initialize rate limit tracking if not exists
        if (!this.rateLimitWindow) {
            this.rateLimitWindow = {
                start: now,
                count: 0
            };
        }
        
        // Reset window if expired
        if (now - this.rateLimitWindow.start > windowMs) {
            this.rateLimitWindow = {
                start: now,
                count: 0
            };
        }
        
        // Check if limit exceeded
        if (this.rateLimitWindow.count >= maxMessages) {
            return false;
        }
        
        // Increment counter
        this.rateLimitWindow.count++;
        return true;
    }
    
    /**
     * Send a raw message object
     */
    sendRawMessage(message) {
        if (!message || typeof message !== 'object') {
            console.warn('Invalid message object');
            return false;
        }
        
        // Add to queue if not connected
        if (!this.isConnected) {
            this.queueMessage(message);
            return false;
        }
        
        try {
            this.ws.send(JSON.stringify(message));
            return true;
        } catch (error) {
            console.error('Failed to send message:', error);
            this.queueMessage(message);
            return false;
        }
    }
    
    /**
     * Queue message for later sending
     */
    queueMessage(message) {
        if (this.messageQueue.length >= this.maxQueueSize) {
            this.messageQueue.shift(); // Remove oldest message
        }
        this.messageQueue.push(message);
        console.log('Message queued for later sending');
    }
    
    /**
     * Send queued messages
     */
    sendQueuedMessages() {
        if (!this.isConnected || this.messageQueue.length === 0) {
            return;
        }
        
        console.log(`Sending ${this.messageQueue.length} queued messages`);
        
        const messages = [...this.messageQueue];
        this.messageQueue = [];
        
        messages.forEach(message => {
            this.sendRawMessage(message);
        });
    }
    
    /**
     * Handle WebSocket open event
     */
    handleOpen() {
        console.log('Connected to party room:', this.roomID);
        
        this.isConnected = true;
        this.isConnecting = false;
        this.reconnectAttempts = 0;
        
        // Start heartbeat
        this.startHeartbeat();
        
        // Send join message
        this.sendJoinMessage();
        
        // Send queued messages
        this.sendQueuedMessages();
        
        this.triggerCallback('onConnected', { roomID: this.roomID });
    }
    
    /**
     * Handle WebSocket message event
     */
    handleMessage(event) {
        try {
            const message = JSON.parse(event.data);
            console.log('Received WebSocket message:', message.type);
            
            // Reset heartbeat timeout on any message
            this.resetHeartbeatTimeout();
            
            // Handle different message types
            switch (message.type) {
                case 'text':
                    this.triggerCallback('onTextMessage', message);
                    break;
                case 'join':
                case 'participant_joined':
                    this.triggerCallback('onParticipantJoined', message);
                    break;
                case 'leave':
                case 'participant_left':
                    this.triggerCallback('onParticipantLeft', message);
                    break;
                case 'participant_list':
                    this.triggerCallback('onParticipantList', message);
                    break;
                case 'typing_start':
                    this.triggerCallback('onTypingStart', message);
                    break;
                case 'typing_stop':
                    this.triggerCallback('onTypingStop', message);
                    break;
                case 'webrtc_offer':
                case 'webrtc_answer':
                case 'webrtc_candidate':
                    this.triggerCallback('onWebRTCMessage', message);
                    break;
                default:
                    console.log('Unknown message type:', message.type);
                    this.triggerCallback('onUnknownMessage', message);
            }
        } catch (error) {
            console.error('Failed to parse WebSocket message:', error);
            this.triggerCallback('onError', { type: 'parse_error', error });
        }
    }
    
    /**
     * Handle WebSocket close event
     */
    handleClose(event) {
        console.log('WebSocket connection closed:', event.code, event.reason, 'wasClean:', event.wasClean);
        
        this.isConnected = false;
        this.isConnecting = false;
        this.stopHeartbeat();
        
        // Determine close reason and user message
        let userMessage = 'Connection closed';
        let shouldReconnect = this.shouldReconnect && !event.wasClean;
        
        switch (event.code) {
            case 1000: // Normal closure
                userMessage = 'Connection closed normally';
                shouldReconnect = false;
                break;
            case 1001: // Going away
                userMessage = 'Page is being refreshed or closed';
                shouldReconnect = false;
                break;
            case 1005: // No status (common when user closes tab)
                userMessage = 'Connection closed by user';
                shouldReconnect = false;
                break;
            case 1006: // Abnormal closure
                userMessage = 'Connection lost unexpectedly';
                // Only reconnect if we haven't had too many recent failures
                shouldReconnect = shouldReconnect && this.reconnectAttempts < 3;
                break;
            case 1011: // Server error
                userMessage = 'Server error occurred';
                break;
            case 1012: // Service restart
                userMessage = 'Server is restarting';
                break;
            case 1013: // Try again later
                userMessage = 'Server is temporarily unavailable';
                break;
            case 1014: // Bad gateway
                userMessage = 'Network gateway error';
                break;
            case 1015: // TLS handshake failure
                userMessage = 'Secure connection failed';
                break;
            default:
                if (event.code >= 4000) {
                    userMessage = 'Application-specific error occurred';
                }
        }
        
        this.triggerCallback('onDisconnected', { 
            code: event.code, 
            reason: event.reason,
            wasClean: event.wasClean,
            userMessage
        });
        
        // Attempt reconnection if appropriate
        if (shouldReconnect) {
            this.scheduleReconnect();
        }
    }
    
    /**
     * Handle WebSocket error event
     */
    handleError(error) {
        this.errorCount++;
        this.lastError = {
            error,
            timestamp: new Date(),
            attempt: this.reconnectAttempts
        };
        
        // Add to error history
        this.connectionErrors.push(this.lastError);
        if (this.connectionErrors.length > this.maxErrorHistory) {
            this.connectionErrors.shift();
        }
        
        console.error('WebSocket error:', error);
        
        // Determine error type and user message
        let userMessage = 'Connection error occurred';
        let errorType = 'websocket_error';
        
        if (error.type === 'error' && !navigator.onLine) {
            userMessage = 'No internet connection. Please check your network.';
            errorType = 'network_error';
        } else if (this.reconnectAttempts > 5) {
            userMessage = 'Having trouble connecting. Please refresh the page.';
            errorType = 'persistent_error';
        }
        
        this.triggerCallback('onError', { 
            type: errorType, 
            error,
            userMessage,
            errorCount: this.errorCount,
            reconnectAttempts: this.reconnectAttempts
        });
    }
    
    /**
     * Schedule reconnection with exponential backoff
     */
    scheduleReconnect() {
        if (!this.shouldReconnect || this.reconnectAttempts >= this.maxReconnectAttempts) {
            console.log('Max reconnection attempts reached or reconnection disabled');
            this.triggerCallback('onReconnectFailed', { attempts: this.reconnectAttempts });
            return;
        }
        
        this.reconnectAttempts++;
        
        // Calculate delay with exponential backoff
        const delay = Math.min(
            this.baseReconnectDelay * Math.pow(2, this.reconnectAttempts - 1),
            this.maxReconnectDelay
        );
        
        console.log(`Scheduling reconnection attempt ${this.reconnectAttempts} in ${delay}ms`);
        this.triggerCallback('onReconnectScheduled', { 
            attempt: this.reconnectAttempts, 
            delay,
            maxAttempts: this.maxReconnectAttempts
        });
        
        this.reconnectTimer = setTimeout(() => {
            this.reconnectTimer = null;
            this.connect();
        }, delay);
    }
    
    /**
     * Start heartbeat mechanism
     */
    startHeartbeat() {
        this.stopHeartbeat();
        
        // Set initial heartbeat timeout
        this.resetHeartbeatTimeout();
        
        // We don't need a client-side ping interval since the server handles pings
        // Just reset the timeout whenever we receive any message
    }
    
    /**
     * Stop heartbeat mechanism
     */
    stopHeartbeat() {
        if (this.heartbeatInterval) {
            clearInterval(this.heartbeatInterval);
            this.heartbeatInterval = null;
        }
        
        if (this.heartbeatTimeout) {
            clearTimeout(this.heartbeatTimeout);
            this.heartbeatTimeout = null;
        }
    }
    
    /**
     * Reset heartbeat timeout
     */
    resetHeartbeatTimeout() {
        if (this.heartbeatTimeout) {
            clearTimeout(this.heartbeatTimeout);
        }
        
        this.heartbeatTimeout = setTimeout(() => {
            console.warn('Heartbeat timeout - connection may be lost');
            if (this.ws) {
                this.ws.close();
            }
        }, this.heartbeatTimeoutMs);
    }
    
    /**
     * Send join message
     */
    sendJoinMessage() {
        const joinMessage = {
            type: 'join',
            sender_name: this.participantName,
            timestamp: new Date().toISOString()
        };
        
        this.sendRawMessage(joinMessage);
    }
    
    /**
     * Send leave message
     */
    sendLeaveMessage() {
        const leaveMessage = {
            type: 'leave',
            sender_name: this.participantName,
            timestamp: new Date().toISOString()
        };
        
        this.sendRawMessage(leaveMessage);
    }
    
    /**
     * Send typing start indicator
     */
    sendTypingStart() {
        const typingMessage = {
            type: 'typing_start',
            sender_name: this.participantName,
            timestamp: new Date().toISOString()
        };
        
        this.sendRawMessage(typingMessage);
    }
    
    /**
     * Send typing stop indicator
     */
    sendTypingStop() {
        const typingMessage = {
            type: 'typing_stop',
            sender_name: this.participantName,
            timestamp: new Date().toISOString()
        };
        
        this.sendRawMessage(typingMessage);
    }
    
    /**
     * Trigger callback if it exists
     */
    triggerCallback(callbackName, data = null) {
        if (this.callbacks[callbackName] && typeof this.callbacks[callbackName] === 'function') {
            try {
                this.callbacks[callbackName](data);
            } catch (error) {
                console.error(`Error in callback ${callbackName}:`, error);
            }
        }
    }
    
    /**
     * Get connection status
     */
    getStatus() {
        return {
            isConnected: this.isConnected,
            isConnecting: this.isConnecting,
            reconnectAttempts: this.reconnectAttempts,
            queuedMessages: this.messageQueue.length,
            roomID: this.roomID,
            participantName: this.participantName
        };
    }
    
    /**
     * Update participant name
     */
    updateParticipantName(newName) {
        if (newName && typeof newName === 'string') {
            this.participantName = newName.trim();
        }
    }
    
    /**
     * Update reconnection settings
     */
    updateReconnectionSettings(settings) {
        if (settings.baseReconnectDelay !== undefined) {
            this.baseReconnectDelay = Math.max(1000, settings.baseReconnectDelay);
        }
        if (settings.maxReconnectAttempts !== undefined) {
            this.maxReconnectAttempts = Math.max(1, settings.maxReconnectAttempts);
        }
        if (settings.maxReconnectDelay !== undefined) {
            this.maxReconnectDelay = Math.max(5000, settings.maxReconnectDelay);
        }
    }
    
    /**
     * Set up network monitoring
     */
    setupNetworkMonitoring() {
        // Monitor online/offline status
        window.addEventListener('online', this.handleNetworkChange);
        window.addEventListener('offline', this.handleNetworkChange);
        
        // Monitor visibility changes (tab switching)
        document.addEventListener('visibilitychange', () => {
            if (!document.hidden && !this.isConnected && this.shouldReconnect) {
                console.log('Tab became visible, checking connection');
                this.connect();
            }
        });
    }
    
    /**
     * Handle network status changes
     */
    handleNetworkChange() {
        if (navigator.onLine) {
            console.log('Network connection restored');
            if (!this.isConnected && this.shouldReconnect) {
                // Reset reconnection attempts on network restore
                this.reconnectAttempts = Math.max(0, this.reconnectAttempts - 2);
                this.connect();
            }
            this.triggerCallback('onNetworkRestored');
        } else {
            console.log('Network connection lost');
            if (this.ws) {
                this.ws.close();
            }
            this.triggerCallback('onNetworkLost');
        }
    }
    
    /**
     * Enhanced reconnection with adaptive delays
     */
    scheduleReconnect() {
        if (!this.shouldReconnect || this.reconnectAttempts >= this.maxReconnectAttempts) {
            console.log('Max reconnection attempts reached or reconnection disabled');
            this.triggerCallback('onReconnectFailed', { 
                attempts: this.reconnectAttempts,
                errors: this.connectionErrors
            });
            return;
        }
        
        // Don't reconnect if offline
        if (!navigator.onLine) {
            console.log('Skipping reconnection - offline');
            return;
        }
        
        // Don't reconnect too quickly - wait at least 2 seconds between attempts
        const timeSinceLastAttempt = Date.now() - (this.lastReconnectAttempt || 0);
        if (timeSinceLastAttempt < 2000) {
            console.log('Throttling reconnection attempts');
            setTimeout(() => this.scheduleReconnect(), 2000 - timeSinceLastAttempt);
            return;
        }
        
        this.reconnectAttempts++;
        this.lastReconnectAttempt = Date.now();
        
        // Calculate delay with exponential backoff and jitter
        const baseDelay = this.baseReconnectDelay * Math.pow(2, this.reconnectAttempts - 1);
        const jitter = Math.random() * 1000; // Add up to 1 second of jitter
        const delay = Math.min(baseDelay + jitter, this.maxReconnectDelay);
        
        console.log(`Scheduling reconnection attempt ${this.reconnectAttempts} in ${Math.round(delay)}ms`);
        this.triggerCallback('onReconnectScheduled', { 
            attempt: this.reconnectAttempts, 
            delay: Math.round(delay),
            maxAttempts: this.maxReconnectAttempts
        });
        
        this.reconnectTimer = setTimeout(() => {
            this.reconnectTimer = null;
            this.connect();
        }, delay);
    }
    
    /**
     * Get error statistics
     */
    getErrorStats() {
        return {
            errorCount: this.errorCount,
            lastError: this.lastError,
            connectionErrors: this.connectionErrors,
            reconnectAttempts: this.reconnectAttempts
        };
    }
    
    /**
     * Reset error tracking
     */
    resetErrorTracking() {
        this.errorCount = 0;
        this.lastError = null;
        this.connectionErrors = [];
        this.reconnectAttempts = 0;
    }
}

// Export for use in other scripts
window.PartyWebSocketClient = PartyWebSocketClient;