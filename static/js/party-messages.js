/**
 * Party Message Display Manager
 * Handles message rendering, auto-scroll, and HTMX integration
 */

class PartyMessageDisplay {
    constructor(containerId, options = {}) {
        this.container = document.getElementById(containerId);
        if (!this.container) {
            throw new Error(`Message container with ID '${containerId}' not found`);
        }
        
        // Configuration options
        this.options = {
            maxMessages: options.maxMessages || 1000,
            autoScroll: options.autoScroll !== false,
            showTimestamps: options.showTimestamps !== false,
            groupMessages: options.groupMessages !== false,
            messageGroupTimeout: options.messageGroupTimeout || 300000, // 5 minutes
            animateNewMessages: options.animateNewMessages !== false,
            ...options
        };
        
        // State
        this.messages = [];
        this.lastMessageSender = null;
        this.lastMessageTime = null;
        this.isScrolledToBottom = true;
        this.currentUser = null;
        
        // Bind methods
        this.addMessage = this.addMessage.bind(this);
        this.addSystemMessage = this.addSystemMessage.bind(this);
        this.scrollToBottom = this.scrollToBottom.bind(this);
        this.handleScroll = this.handleScroll.bind(this);
        
        // Set up event listeners
        this.setupEventListeners();
    }
    
    /**
     * Set the current user for message ownership detection
     */
    setCurrentUser(username) {
        this.currentUser = username;
    }
    
    /**
     * Add a text message to the display
     */
    addMessage(message) {
        // Validate message first
        const validation = this.validateMessage(message);
        if (!validation.valid) {
            console.warn('Message validation failed:', validation.errors);
            this.triggerHTMXEvent('party:messageValidationFailed', { 
                errors: validation.errors,
                message 
            });
            return;
        }
        
        // Sanitize message content
        const sanitizedMessage = {
            ...message,
            content: this.sanitizeContent(message.content),
            sender_name: this.sanitizeContent(message.sender_name || 'Unknown'),
            timestamp: message.timestamp || new Date().toISOString()
        };
        
        // Add to messages array
        this.messages.push(sanitizedMessage);
        
        // Trim messages if we exceed max
        if (this.messages.length > this.options.maxMessages) {
            this.messages = this.messages.slice(-this.options.maxMessages);
            this.rebuildMessageDisplay();
            return;
        }
        
        // Check if we should group with previous message
        const shouldGroup = this.shouldGroupMessage(sanitizedMessage);
        
        // Create message element
        const messageElement = this.createMessageElement(sanitizedMessage, shouldGroup);
        
        // Add to DOM
        this.appendMessageElement(messageElement);
        
        // Update state
        this.lastMessageSender = sanitizedMessage.sender_name;
        this.lastMessageTime = new Date(sanitizedMessage.timestamp);
        
        // Auto-scroll if needed
        if (this.options.autoScroll && this.isScrolledToBottom) {
            this.scrollToBottom();
        }
        
        // Trigger HTMX event for integration
        this.triggerHTMXEvent('party:messageAdded', { message: sanitizedMessage });
    }
    
    /**
     * Add a system message to the display
     */
    addSystemMessage(content, type = 'info') {
        const systemMessage = {
            type: 'system',
            content: this.sanitizeContent(content),
            timestamp: new Date().toISOString(),
            systemType: type
        };
        
        this.messages.push(systemMessage);
        
        const messageElement = this.createSystemMessageElement(systemMessage);
        this.appendMessageElement(messageElement);
        
        // Reset grouping since system messages break the flow
        this.lastMessageSender = null;
        this.lastMessageTime = null;
        
        if (this.options.autoScroll && this.isScrolledToBottom) {
            this.scrollToBottom();
        }
        
        this.triggerHTMXEvent('party:systemMessageAdded', { message: systemMessage });
    }
    
    /**
     * Check if message should be grouped with previous message
     */
    shouldGroupMessage(message) {
        if (!this.options.groupMessages) return false;
        if (!this.lastMessageSender || !this.lastMessageTime) return false;
        if (this.lastMessageSender !== message.sender_name) return false;
        
        const messageTime = new Date(message.timestamp);
        const timeDiff = messageTime - this.lastMessageTime;
        
        return timeDiff < this.options.messageGroupTimeout;
    }
    
    /**
     * Create a message element
     */
    createMessageElement(message, isGrouped = false) {
        const messageDiv = document.createElement('div');
        messageDiv.className = 'message';
        messageDiv.setAttribute('data-message-id', message.id || Date.now());
        messageDiv.setAttribute('data-sender', message.sender_name);
        
        // Add classes based on message properties
        if (this.currentUser && message.sender_name === this.currentUser) {
            messageDiv.classList.add('own');
        }
        
        if (isGrouped) {
            messageDiv.classList.add('grouped');
        }
        
        // Create message content
        const content = this.createMessageContent(message, isGrouped);
        messageDiv.appendChild(content);
        
        // Add animation class if enabled
        if (this.options.animateNewMessages) {
            messageDiv.classList.add('message-entering');
            setTimeout(() => {
                messageDiv.classList.remove('message-entering');
            }, 300);
        }
        
        return messageDiv;
    }
    
    /**
     * Create message content HTML
     */
    createMessageContent(message, isGrouped) {
        const contentDiv = document.createElement('div');
        contentDiv.className = 'message-content-wrapper';
        
        // Add header if not grouped
        if (!isGrouped && this.options.showTimestamps) {
            const header = document.createElement('div');
            header.className = 'message-header';
            header.innerHTML = `
                <span class="message-sender">${message.sender_name}</span>
                <span class="message-timestamp">${this.formatTimestamp(message.timestamp)}</span>
            `;
            contentDiv.appendChild(header);
        }
        
        // Add message content
        const content = document.createElement('div');
        content.className = 'message-content';
        content.innerHTML = this.formatMessageContent(message.content);
        contentDiv.appendChild(content);
        
        return contentDiv;
    }
    
    /**
     * Create a system message element
     */
    createSystemMessageElement(message) {
        const messageDiv = document.createElement('div');
        messageDiv.className = `message system system-${message.systemType}`;
        messageDiv.setAttribute('data-message-id', Date.now());
        
        const content = document.createElement('div');
        content.className = 'message-content';
        content.innerHTML = this.formatMessageContent(message.content);
        
        if (this.options.showTimestamps) {
            const timestamp = document.createElement('span');
            timestamp.className = 'system-timestamp';
            timestamp.textContent = this.formatTimestamp(message.timestamp);
            content.appendChild(timestamp);
        }
        
        messageDiv.appendChild(content);
        
        if (this.options.animateNewMessages) {
            messageDiv.classList.add('message-entering');
            setTimeout(() => {
                messageDiv.classList.remove('message-entering');
            }, 300);
        }
        
        return messageDiv;
    }
    
    /**
     * Append message element to container
     */
    appendMessageElement(element) {
        this.container.appendChild(element);
        
        // Trigger HTMX processing for any HTMX attributes in the new content
        if (window.htmx) {
            htmx.process(element);
        }
    }
    
    /**
     * Format message content with basic formatting support
     */
    formatMessageContent(content) {
        // Basic URL detection and linking
        const urlRegex = /(https?:\/\/[^\s]+)/g;
        let formatted = content.replace(urlRegex, '<a href="$1" target="_blank" rel="noopener noreferrer">$1</a>');
        
        // Basic emoji support (if needed)
        // formatted = this.replaceEmojis(formatted);
        
        // Convert line breaks
        formatted = formatted.replace(/\n/g, '<br>');
        
        return formatted;
    }
    
    /**
     * Format timestamp for display
     */
    formatTimestamp(timestamp) {
        const date = new Date(timestamp);
        const now = new Date();
        
        // If message is from today, show only time
        if (date.toDateString() === now.toDateString()) {
            return date.toLocaleTimeString([], { 
                hour: '2-digit', 
                minute: '2-digit',
                hour12: false
            });
        } else {
            // If from another day, show date and time
            return date.toLocaleString([], { 
                month: 'short', 
                day: 'numeric', 
                hour: '2-digit', 
                minute: '2-digit',
                hour12: false
            });
        }
    }
    
    /**
     * Sanitize content to prevent XSS
     */
    sanitizeContent(content) {
        if (typeof content !== 'string') return '';
        
        // First pass: basic HTML entity encoding
        let sanitized = content
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#x27;')
            .replace(/\//g, '&#x2F;');
        
        // Remove any remaining potentially dangerous patterns
        const dangerousPatterns = [
            /javascript:/gi,
            /vbscript:/gi,
            /data:/gi,
            /on\w+\s*=/gi,
            /<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi,
            /<iframe\b[^>]*>/gi,
            /<object\b[^>]*>/gi,
            /<embed\b[^>]*>/gi,
            /<link\b[^>]*>/gi,
            /<meta\b[^>]*>/gi
        ];
        
        dangerousPatterns.forEach(pattern => {
            sanitized = sanitized.replace(pattern, '');
        });
        
        // Limit length to prevent DoS
        if (sanitized.length > 2000) {
            sanitized = sanitized.substring(0, 2000) + '...';
        }
        
        return sanitized;
    }
    
    /**
     * Validate message before adding to display
     */
    validateMessage(message) {
        const errors = [];
        
        if (!message || typeof message !== 'object') {
            errors.push('Invalid message object');
            return { valid: false, errors };
        }
        
        if (!message.content || typeof message.content !== 'string') {
            errors.push('Message content is required and must be a string');
        } else if (message.content.length > 1000) {
            errors.push('Message content is too long');
        }
        
        if (message.sender_name && typeof message.sender_name !== 'string') {
            errors.push('Sender name must be a string');
        } else if (message.sender_name && message.sender_name.length > 50) {
            errors.push('Sender name is too long');
        }
        
        if (message.timestamp && !this.isValidTimestamp(message.timestamp)) {
            errors.push('Invalid timestamp format');
        }
        
        return {
            valid: errors.length === 0,
            errors
        };
    }
    
    /**
     * Check if timestamp is valid
     */
    isValidTimestamp(timestamp) {
        if (typeof timestamp !== 'string') return false;
        
        const date = new Date(timestamp);
        return !isNaN(date.getTime()) && date.getTime() > 0;
    }
    
    /**
     * Scroll to bottom of message container
     */
    scrollToBottom(smooth = true) {
        if (smooth) {
            this.container.scrollTo({
                top: this.container.scrollHeight,
                behavior: 'smooth'
            });
        } else {
            this.container.scrollTop = this.container.scrollHeight;
        }
    }
    
    /**
     * Check if container is scrolled to bottom
     */
    updateScrollState() {
        const threshold = 50; // pixels from bottom
        this.isScrolledToBottom = 
            this.container.scrollHeight - this.container.clientHeight <= 
            this.container.scrollTop + threshold;
    }
    
    /**
     * Handle scroll events
     */
    handleScroll() {
        this.updateScrollState();
        
        // Show/hide scroll-to-bottom button if needed
        this.updateScrollButton();
    }
    
    /**
     * Update scroll-to-bottom button visibility
     */
    updateScrollButton() {
        const scrollButton = document.getElementById('scroll-to-bottom-btn');
        if (scrollButton) {
            if (this.isScrolledToBottom) {
                scrollButton.style.display = 'none';
            } else {
                scrollButton.style.display = 'block';
            }
        }
    }
    
    /**
     * Setup event listeners
     */
    setupEventListeners() {
        // Scroll event listener
        this.container.addEventListener('scroll', this.handleScroll);
        
        // Resize observer to handle container size changes
        if (window.ResizeObserver) {
            const resizeObserver = new ResizeObserver(() => {
                this.updateScrollState();
                if (this.isScrolledToBottom) {
                    this.scrollToBottom(false);
                }
            });
            resizeObserver.observe(this.container);
        }
    }
    
    /**
     * Rebuild entire message display (for when messages are trimmed)
     */
    rebuildMessageDisplay() {
        this.container.innerHTML = '';
        this.lastMessageSender = null;
        this.lastMessageTime = null;
        
        this.messages.forEach((message, index) => {
            if (message.type === 'system') {
                const element = this.createSystemMessageElement(message);
                this.appendMessageElement(element);
            } else {
                const shouldGroup = index > 0 && 
                    this.messages[index - 1].sender_name === message.sender_name &&
                    this.messages[index - 1].type !== 'system';
                
                const element = this.createMessageElement(message, shouldGroup);
                this.appendMessageElement(element);
            }
        });
        
        if (this.options.autoScroll) {
            this.scrollToBottom(false);
        }
    }
    
    /**
     * Clear all messages
     */
    clearMessages() {
        this.messages = [];
        this.container.innerHTML = '';
        this.lastMessageSender = null;
        this.lastMessageTime = null;
        
        this.triggerHTMXEvent('party:messagesCleared');
    }
    
    /**
     * Get message count
     */
    getMessageCount() {
        return this.messages.length;
    }
    
    /**
     * Get recent messages
     */
    getRecentMessages(count = 10) {
        return this.messages.slice(-count);
    }
    
    /**
     * Trigger HTMX event for integration
     */
    triggerHTMXEvent(eventName, detail = {}) {
        if (window.htmx) {
            htmx.trigger(this.container, eventName, detail);
        }
        
        // Also trigger regular DOM event
        const event = new CustomEvent(eventName, { detail });
        this.container.dispatchEvent(event);
    }
    
    /**
     * Update configuration
     */
    updateOptions(newOptions) {
        this.options = { ...this.options, ...newOptions };
    }
}

// Export for use in other scripts
window.PartyMessageDisplay = PartyMessageDisplay;