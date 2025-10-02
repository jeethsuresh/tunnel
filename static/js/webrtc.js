/**
 * WebRTC Client Foundation
 * Handles peer-to-peer connections for voice, video, and screen sharing
 */

class WebRTCManager {
    constructor(websocket, participantId, participantName) {
        this.websocket = websocket;
        this.participantId = participantId;
        this.participantName = participantName;
        
        // Browser compatibility flags
        this.browserSupport = this.checkBrowserSupport();
        
        // Error handling callbacks
        this.onError = null;
        this.onWarning = null;
        
        // Peer connections map: participantId -> RTCPeerConnection
        this.peerConnections = new Map();
        
        // Local media streams
        this.localAudioStream = null;
        this.localVideoStream = null;
        this.localScreenStream = null;
        
        // Configuration for ICE servers
        this.iceConfiguration = {
            iceServers: [
                { urls: 'stun:stun.l.google.com:19302' },
                { urls: 'stun:stun1.l.google.com:19302' }
            ]
        };
        
        // Event handlers
        this.onRemoteStreamReceived = null;
        this.onRemoteStreamRemoved = null;
        this.onConnectionStateChanged = null;
        this.onScreenShareStarted = null;
        this.onScreenShareStopped = null;
        this.onScreenShareEnded = null;
        
        // Bind WebSocket message handler
        this.setupWebSocketHandlers();
    }
    
    /**
     * Set up WebSocket message handlers for WebRTC signaling
     */
    setupWebSocketHandlers() {
        // Store original message handler
        const originalHandler = this.websocket.onmessage;
        
        this.websocket.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                
                // Handle WebRTC signaling messages
                if (data.type === 'webrtc_offer') {
                    this.handleOffer(data);
                } else if (data.type === 'webrtc_answer') {
                    this.handleAnswer(data);
                } else if (data.type === 'webrtc_candidate') {
                    this.handleIceCandidate(data);
                } else if (data.type === 'screen_share_start') {
                    this.handleScreenShareStart(data);
                } else if (data.type === 'screen_share_stop') {
                    this.handleScreenShareStop(data);
                } else if (originalHandler) {
                    // Pass non-WebRTC messages to original handler
                    originalHandler(event);
                }
            } catch (error) {
                console.error('Error handling WebSocket message:', error);
                if (originalHandler) {
                    originalHandler(event);
                }
            }
        };
    }
    
    /**
     * Create a peer connection for a specific participant
     */
    createPeerConnection(participantId) {
        if (this.peerConnections.has(participantId)) {
            return this.peerConnections.get(participantId);
        }
        
        try {
            const peerConnection = new RTCPeerConnection(this.iceConfiguration);
            
            // Handle ICE candidates
            peerConnection.onicecandidate = (event) => {
                try {
                    if (event.candidate) {
                        this.sendIceCandidate(participantId, event.candidate);
                    }
                } catch (error) {
                    console.error('Error handling ICE candidate:', error);
                }
            };
            
            // Handle remote streams
            peerConnection.ontrack = (event) => {
                try {
                    console.log('Received remote stream from', participantId);
                    const stream = event.streams[0];
                    
                    // Detect if this is a screen share stream
                    const videoTracks = stream.getVideoTracks();
                    let isScreenShare = false;
                    
                    if (videoTracks.length > 0) {
                        const track = videoTracks[0];
                        const settings = track.getSettings();
                        
                        // Check if this is a screen share based on track settings
                        if (settings.displaySurface || 
                            settings.width > 1920 || 
                            track.label.includes('screen') || 
                            track.label.includes('window') ||
                            track.label.includes('tab')) {
                            isScreenShare = true;
                        }
                    }
                    
                    if (this.onRemoteStreamReceived) {
                        this.onRemoteStreamReceived(participantId, stream, isScreenShare);
                    }
                } catch (error) {
                    console.error('Error handling remote stream:', error);
                }
            };
            
            // Handle connection state changes
            peerConnection.onconnectionstatechange = () => {
                try {
                    console.log(`Connection state with ${participantId}:`, peerConnection.connectionState);
                    
                    if (this.onConnectionStateChanged) {
                        this.onConnectionStateChanged(participantId, peerConnection.connectionState);
                    }
                    
                    // Handle failed connections
                    if (peerConnection.connectionState === 'failed') {
                        console.warn(`Connection failed with ${participantId}, attempting to restart ICE`);
                        peerConnection.restartIce();
                    }
                    
                    // Clean up closed connections
                    if (peerConnection.connectionState === 'closed') {
                        this.closePeerConnection(participantId);
                    }
                } catch (error) {
                    console.error('Error handling connection state change:', error);
                }
            };
            
            // Handle ICE connection state changes
            peerConnection.oniceconnectionstatechange = () => {
                try {
                    console.log(`ICE connection state with ${participantId}:`, peerConnection.iceConnectionState);
                    
                    if (peerConnection.iceConnectionState === 'failed') {
                        console.warn(`ICE connection failed with ${participantId}`);
                        if (this.onError) {
                            this.onError({
                                userMessage: 'Connection failed. Please check your network connection.',
                                technicalMessage: `ICE connection failed with participant ${participantId}`,
                                context: 'ICE connection failure'
                            });
                        }
                    }
                } catch (error) {
                    console.error('Error handling ICE connection state change:', error);
                }
            };
            
            // Handle ICE gathering state changes
            peerConnection.onicegatheringstatechange = () => {
                console.log(`ICE gathering state with ${participantId}:`, peerConnection.iceGatheringState);
            };
            
            this.peerConnections.set(participantId, peerConnection);
            return peerConnection;
        } catch (error) {
            const userMessage = this.handleWebRTCError(error, 'Creating peer connection');
            throw new Error(userMessage);
        }
    }
    
    /**
     * Start an audio call with another participant
     */
    async startAudioCall(targetParticipantId) {
        try {
            // Check browser support first
            if (!this.browserSupport.webrtc) {
                throw new Error('WebRTC is not supported in this browser');
            }
            
            if (!this.browserSupport.getUserMedia) {
                throw new Error('Camera and microphone access is not supported');
            }
            
            // Get user media (audio only)
            this.localAudioStream = await navigator.mediaDevices.getUserMedia({
                audio: {
                    echoCancellation: true,
                    noiseSuppression: true,
                    autoGainControl: true
                },
                video: false
            });
            
            // Create peer connection and add local stream
            const peerConnection = this.createPeerConnection(targetParticipantId);
            this.localAudioStream.getTracks().forEach(track => {
                peerConnection.addTrack(track, this.localAudioStream);
            });
            
            // Create and send offer
            const offer = await peerConnection.createOffer();
            await peerConnection.setLocalDescription(offer);
            
            this.sendOffer(targetParticipantId, offer, 'audio');
            
            return this.localAudioStream;
        } catch (error) {
            const userMessage = this.handleWebRTCError(error, 'Starting audio call');
            throw new Error(userMessage);
        }
    }
    
    /**
     * Start a video call with another participant
     */
    async startVideoCall(targetParticipantId) {
        try {
            // Check browser support first
            if (!this.browserSupport.webrtc) {
                throw new Error('WebRTC is not supported in this browser');
            }
            
            if (!this.browserSupport.getUserMedia) {
                throw new Error('Camera and microphone access is not supported');
            }
            
            // Get user media (audio and video)
            this.localVideoStream = await navigator.mediaDevices.getUserMedia({
                audio: {
                    echoCancellation: true,
                    noiseSuppression: true,
                    autoGainControl: true
                },
                video: {
                    width: { ideal: 1280 },
                    height: { ideal: 720 },
                    frameRate: { ideal: 30 }
                }
            });
            
            // Create peer connection and add local stream
            const peerConnection = this.createPeerConnection(targetParticipantId);
            this.localVideoStream.getTracks().forEach(track => {
                peerConnection.addTrack(track, this.localVideoStream);
            });
            
            // Create and send offer
            const offer = await peerConnection.createOffer();
            await peerConnection.setLocalDescription(offer);
            
            this.sendOffer(targetParticipantId, offer, 'video');
            
            return this.localVideoStream;
        } catch (error) {
            const userMessage = this.handleWebRTCError(error, 'Starting video call');
            throw new Error(userMessage);
        }
    }
    
    /**
     * Start screen sharing with enhanced controls and signaling
     */
    async startScreenShare(targetParticipantId) {
        try {
            // Check browser support first
            if (!this.browserSupport.webrtc) {
                throw new Error('WebRTC is not supported in this browser');
            }
            
            if (!this.browserSupport.getDisplayMedia) {
                throw new Error('Screen sharing is not supported in this browser');
            }
            
            // Check if already sharing
            if (this.localScreenStream) {
                throw new Error('Already sharing screen');
            }
            
            // Get display media with enhanced options
            const displayMediaOptions = {
                video: {
                    cursor: 'always'
                }
            };
            
            // Add audio capture if supported
            if (this.browserSupport.browser.name === 'Chrome' && this.browserSupport.browser.version >= 74) {
                displayMediaOptions.audio = {
                    echoCancellation: false,
                    noiseSuppression: false,
                    sampleRate: 44100
                };
            }
            
            this.localScreenStream = await navigator.mediaDevices.getDisplayMedia(displayMediaOptions);
            
            // Handle screen share ending (user clicks browser stop button)
            this.localScreenStream.getVideoTracks()[0].onended = () => {
                console.log('Screen sharing ended by user');
                this.stopScreenShare(targetParticipantId);
                
                // Notify UI that screen sharing ended
                if (this.onScreenShareEnded) {
                    this.onScreenShareEnded();
                }
            };
            
            // Send screen share start notification
            this.sendScreenShareNotification('start');
            
            // If targeting specific participant, create peer connection
            if (targetParticipantId && targetParticipantId !== 'broadcast') {
                const peerConnection = this.createPeerConnection(targetParticipantId);
                this.localScreenStream.getTracks().forEach(track => {
                    peerConnection.addTrack(track, this.localScreenStream);
                });
                
                // Create and send offer
                const offer = await peerConnection.createOffer();
                await peerConnection.setLocalDescription(offer);
                
                this.sendOffer(targetParticipantId, offer, 'screen');
            } else {
                // Broadcast to all participants
                this.peerConnections.forEach(async (peerConnection, participantId) => {
                    try {
                        // Add screen stream to existing connections
                        this.localScreenStream.getTracks().forEach(track => {
                            peerConnection.addTrack(track, this.localScreenStream);
                        });
                        
                        // Create and send offer
                        const offer = await peerConnection.createOffer();
                        await peerConnection.setLocalDescription(offer);
                        
                        this.sendOffer(participantId, offer, 'screen');
                    } catch (error) {
                        console.error(`Error adding screen share to peer ${participantId}:`, error);
                    }
                });
            }
            
            return this.localScreenStream;
        } catch (error) {
            const userMessage = this.handleWebRTCError(error, 'Starting screen share');
            throw new Error(userMessage);
        }
    }
    
    /**
     * Handle incoming WebRTC offer
     */
    async handleOffer(message) {
        try {
            const { sender_id: senderId, webrtc_data: offerData } = message;
            
            if (!offerData || !offerData.sdp) {
                console.error('Invalid offer data received');
                return;
            }
            
            // Check browser support
            if (!this.browserSupport.webrtc) {
                console.error('Cannot handle offer: WebRTC not supported');
                return;
            }
            
            // Create peer connection
            const peerConnection = this.createPeerConnection(senderId);
            
            // Set remote description
            await peerConnection.setRemoteDescription(new RTCSessionDescription({
                type: 'offer',
                sdp: offerData.sdp
            }));
            
            // Get appropriate local media based on offer type
            let localStream = null;
            if (offerData.media_type === 'video' && this.browserSupport.getUserMedia) {
                try {
                    localStream = await navigator.mediaDevices.getUserMedia({
                        audio: {
                            echoCancellation: true,
                            noiseSuppression: true,
                            autoGainControl: true
                        },
                        video: {
                            width: { ideal: 1280 },
                            height: { ideal: 720 },
                            frameRate: { ideal: 30 }
                        }
                    });
                    this.localVideoStream = localStream;
                } catch (mediaError) {
                    console.warn('Could not get video media for answer:', mediaError);
                    // Try audio only
                    try {
                        localStream = await navigator.mediaDevices.getUserMedia({ audio: true });
                        this.localAudioStream = localStream;
                    } catch (audioError) {
                        console.error('Could not get any media for answer:', audioError);
                    }
                }
            } else if (offerData.media_type === 'audio' && this.browserSupport.getUserMedia) {
                try {
                    localStream = await navigator.mediaDevices.getUserMedia({
                        audio: {
                            echoCancellation: true,
                            noiseSuppression: true,
                            autoGainControl: true
                        },
                        video: false
                    });
                    this.localAudioStream = localStream;
                } catch (mediaError) {
                    console.error('Could not get audio media for answer:', mediaError);
                }
            }
            
            // Add local stream to peer connection
            if (localStream) {
                localStream.getTracks().forEach(track => {
                    peerConnection.addTrack(track, localStream);
                });
            }
            
            // Create and send answer
            const answer = await peerConnection.createAnswer();
            await peerConnection.setLocalDescription(answer);
            
            this.sendAnswer(senderId, answer);
            
        } catch (error) {
            this.handleWebRTCError(error, 'Handling WebRTC offer');
        }
    }
    
    /**
     * Handle incoming WebRTC answer
     */
    async handleAnswer(message) {
        try {
            const { sender_id: senderId, webrtc_data: answerData } = message;
            
            if (!answerData || !answerData.sdp) {
                console.error('Invalid answer data received');
                return;
            }
            
            const peerConnection = this.peerConnections.get(senderId);
            if (!peerConnection) {
                console.error('No peer connection found for participant:', senderId);
                return;
            }
            
            // Check if we're in the right state to handle the answer
            if (peerConnection.signalingState !== 'have-local-offer') {
                console.warn(`Received answer in wrong signaling state: ${peerConnection.signalingState}`);
                return;
            }
            
            // Set remote description
            await peerConnection.setRemoteDescription(new RTCSessionDescription({
                type: 'answer',
                sdp: answerData.sdp
            }));
            
        } catch (error) {
            this.handleWebRTCError(error, 'Handling WebRTC answer');
        }
    }
    
    /**
     * Handle incoming ICE candidate
     */
    async handleIceCandidate(message) {
        try {
            const { sender_id: senderId, webrtc_data: candidateData } = message;
            
            if (!candidateData || !candidateData.candidate) {
                console.error('Invalid ICE candidate data received');
                return;
            }
            
            const peerConnection = this.peerConnections.get(senderId);
            if (!peerConnection) {
                console.error('No peer connection found for participant:', senderId);
                return;
            }
            
            // Check if remote description is set before adding ICE candidate
            if (peerConnection.remoteDescription === null) {
                console.warn('Received ICE candidate before remote description is set, ignoring');
                return;
            }
            
            // Add ICE candidate
            await peerConnection.addIceCandidate(new RTCIceCandidate({
                candidate: candidateData.candidate,
                sdpMid: candidateData.sdpMid,
                sdpMLineIndex: candidateData.sdpMLineIndex
            }));
            
        } catch (error) {
            // ICE candidate errors are common and usually not critical
            console.warn('Error handling ICE candidate (non-critical):', error.message);
        }
    }
    
    /**
     * Send WebRTC offer through WebSocket
     */
    sendOffer(targetParticipantId, offer, mediaType) {
        const message = {
            type: 'webrtc_offer',
            webrtc_data: {
                sdp: offer.sdp,
                type: 'offer',
                media_type: mediaType,
                target_id: targetParticipantId
            },
            target_id: targetParticipantId
        };
        
        this.websocket.send(JSON.stringify(message));
    }
    
    /**
     * Send WebRTC answer through WebSocket
     */
    sendAnswer(targetParticipantId, answer) {
        const message = {
            type: 'webrtc_answer',
            webrtc_data: {
                sdp: answer.sdp,
                type: 'answer',
                target_id: targetParticipantId
            },
            target_id: targetParticipantId
        };
        
        this.websocket.send(JSON.stringify(message));
    }
    
    /**
     * Send ICE candidate through WebSocket
     */
    sendIceCandidate(targetParticipantId, candidate) {
        const message = {
            type: 'webrtc_candidate',
            webrtc_data: {
                candidate: candidate.candidate,
                sdpMid: candidate.sdpMid,
                sdpMLineIndex: candidate.sdpMLineIndex,
                target_id: targetParticipantId
            },
            target_id: targetParticipantId
        };
        
        this.websocket.send(JSON.stringify(message));
    }
    
    /**
     * Send screen sharing notification through WebSocket
     */
    sendScreenShareNotification(action) {
        const messageType = action === 'start' ? 'screen_share_start' : 'screen_share_stop';
        const message = {
            type: messageType,
            content: action === 'start' ? 
                `${this.participantName} started sharing their screen` : 
                `${this.participantName} stopped sharing their screen`,
            sender_id: this.participantId,
            sender_name: this.participantName
        };
        
        this.websocket.send(JSON.stringify(message));
    }
    
    /**
     * Handle screen sharing start notification from other participants
     */
    handleScreenShareStart(message) {
        console.log('Screen sharing started by:', message.sender_name);
        
        if (this.onScreenShareStarted) {
            this.onScreenShareStarted(message.sender_id, message.sender_name);
        }
    }
    
    /**
     * Handle screen sharing stop notification from other participants
     */
    handleScreenShareStop(message) {
        console.log('Screen sharing stopped by:', message.sender_name);
        
        if (this.onScreenShareStopped) {
            this.onScreenShareStopped(message.sender_id, message.sender_name);
        }
    }
    
    /**
     * Stop audio call
     */
    stopAudioCall() {
        if (this.localAudioStream) {
            this.localAudioStream.getTracks().forEach(track => track.stop());
            this.localAudioStream = null;
        }
    }
    
    /**
     * Stop video call
     */
    stopVideoCall() {
        if (this.localVideoStream) {
            this.localVideoStream.getTracks().forEach(track => track.stop());
            this.localVideoStream = null;
        }
    }
    
    /**
     * Stop screen sharing with proper cleanup and notifications
     */
    stopScreenShare(targetParticipantId) {
        if (this.localScreenStream) {
            // Stop all tracks
            this.localScreenStream.getTracks().forEach(track => {
                track.stop();
                console.log('Stopped screen sharing track:', track.kind);
            });
            
            // Remove tracks from all peer connections
            this.peerConnections.forEach((peerConnection, participantId) => {
                const senders = peerConnection.getSenders();
                senders.forEach(sender => {
                    if (sender.track && this.localScreenStream.getTracks().includes(sender.track)) {
                        peerConnection.removeTrack(sender);
                    }
                });
            });
            
            this.localScreenStream = null;
            
            // Send screen share stop notification
            this.sendScreenShareNotification('stop');
        }
        
        // Don't close peer connections as they might be used for other media
        // Just remove the screen sharing tracks
    }
    
    /**
     * Close peer connection with a specific participant
     */
    closePeerConnection(participantId) {
        const peerConnection = this.peerConnections.get(participantId);
        if (peerConnection) {
            peerConnection.close();
            this.peerConnections.delete(participantId);
            
            if (this.onRemoteStreamRemoved) {
                this.onRemoteStreamRemoved(participantId);
            }
        }
    }
    
    /**
     * Close all peer connections and clean up
     */
    cleanup() {
        // Stop all local streams
        this.stopAudioCall();
        this.stopVideoCall();
        this.stopScreenShare();
        
        // Close all peer connections
        this.peerConnections.forEach((peerConnection, participantId) => {
            peerConnection.close();
        });
        this.peerConnections.clear();
    }
    
    /**
     * Check comprehensive browser support for WebRTC features
     */
    checkBrowserSupport() {
        const support = {
            webrtc: false,
            getUserMedia: false,
            getDisplayMedia: false,
            audioContext: false,
            videoCodecs: {
                h264: false,
                vp8: false,
                vp9: false
            },
            audioCodecs: {
                opus: false,
                g722: false,
                pcmu: false
            },
            browser: this.detectBrowser(),
            warnings: []
        };
        
        // Check basic WebRTC support
        if (window.RTCPeerConnection) {
            support.webrtc = true;
        } else {
            support.warnings.push('WebRTC not supported in this browser');
        }
        
        // Check getUserMedia support
        if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
            support.getUserMedia = true;
        } else if (navigator.getUserMedia || navigator.webkitGetUserMedia || navigator.mozGetUserMedia) {
            support.getUserMedia = true;
            support.warnings.push('Using legacy getUserMedia API');
        } else {
            support.warnings.push('Camera and microphone access not supported');
        }
        
        // Check getDisplayMedia support
        if (navigator.mediaDevices && navigator.mediaDevices.getDisplayMedia) {
            support.getDisplayMedia = true;
        } else {
            support.warnings.push('Screen sharing not supported in this browser');
        }
        
        // Check AudioContext support
        if (window.AudioContext || window.webkitAudioContext) {
            support.audioContext = true;
        } else {
            support.warnings.push('Advanced audio features may not work');
        }
        
        // Check codec support
        if (support.webrtc) {
            this.checkCodecSupport(support);
        }
        
        // Browser-specific warnings
        this.addBrowserSpecificWarnings(support);
        
        return support;
    }
    
    /**
     * Detect browser type and version
     */
    detectBrowser() {
        const userAgent = navigator.userAgent;
        
        if (userAgent.includes('Chrome') && !userAgent.includes('Edg')) {
            const match = userAgent.match(/Chrome\/(\d+)/);
            return { name: 'Chrome', version: match ? parseInt(match[1]) : 0 };
        } else if (userAgent.includes('Firefox')) {
            const match = userAgent.match(/Firefox\/(\d+)/);
            return { name: 'Firefox', version: match ? parseInt(match[1]) : 0 };
        } else if (userAgent.includes('Safari') && !userAgent.includes('Chrome')) {
            const match = userAgent.match(/Version\/(\d+)/);
            return { name: 'Safari', version: match ? parseInt(match[1]) : 0 };
        } else if (userAgent.includes('Edg')) {
            const match = userAgent.match(/Edg\/(\d+)/);
            return { name: 'Edge', version: match ? parseInt(match[1]) : 0 };
        }
        
        return { name: 'Unknown', version: 0 };
    }
    
    /**
     * Check codec support using RTCRtpSender
     */
    checkCodecSupport(support) {
        if (!RTCRtpSender.getCapabilities) {
            support.warnings.push('Cannot detect codec support');
            return;
        }
        
        try {
            // Check video codecs
            const videoCapabilities = RTCRtpSender.getCapabilities('video');
            if (videoCapabilities && videoCapabilities.codecs) {
                videoCapabilities.codecs.forEach(codec => {
                    const mimeType = codec.mimeType.toLowerCase();
                    if (mimeType.includes('h264')) support.videoCodecs.h264 = true;
                    if (mimeType.includes('vp8')) support.videoCodecs.vp8 = true;
                    if (mimeType.includes('vp9')) support.videoCodecs.vp9 = true;
                });
            }
            
            // Check audio codecs
            const audioCapabilities = RTCRtpSender.getCapabilities('audio');
            if (audioCapabilities && audioCapabilities.codecs) {
                audioCapabilities.codecs.forEach(codec => {
                    const mimeType = codec.mimeType.toLowerCase();
                    if (mimeType.includes('opus')) support.audioCodecs.opus = true;
                    if (mimeType.includes('g722')) support.audioCodecs.g722 = true;
                    if (mimeType.includes('pcmu')) support.audioCodecs.pcmu = true;
                });
            }
        } catch (error) {
            support.warnings.push('Error checking codec support: ' + error.message);
        }
    }
    
    /**
     * Add browser-specific warnings and recommendations
     */
    addBrowserSpecificWarnings(support) {
        const browser = support.browser;
        
        switch (browser.name) {
            case 'Chrome':
                if (browser.version < 88) {
                    support.warnings.push('Chrome version may have WebRTC compatibility issues. Please update to latest version.');
                }
                break;
            case 'Firefox':
                if (browser.version < 85) {
                    support.warnings.push('Firefox version may have WebRTC compatibility issues. Please update to latest version.');
                }
                break;
            case 'Safari':
                if (browser.version < 14) {
                    support.warnings.push('Safari version has limited WebRTC support. Please update to latest version.');
                }
                support.warnings.push('Safari may require user interaction before accessing camera/microphone.');
                break;
            case 'Edge':
                if (browser.version < 88) {
                    support.warnings.push('Edge version may have WebRTC compatibility issues. Please update to latest version.');
                }
                break;
            default:
                support.warnings.push('Browser compatibility unknown. WebRTC features may not work properly.');
        }
        
        // Check for secure context
        if (!window.isSecureContext) {
            support.warnings.push('WebRTC requires HTTPS for full functionality. Some features may not work over HTTP.');
        }
    }
    
    /**
     * Get user-friendly error message for WebRTC errors
     */
    getErrorMessage(error) {
        const errorMessages = {
            'NotAllowedError': 'Permission denied. Please allow camera and microphone access in your browser settings.',
            'NotFoundError': 'No camera or microphone found. Please check your device connections.',
            'NotReadableError': 'Camera or microphone is already in use by another application.',
            'OverconstrainedError': 'Camera or microphone settings are not supported by your device.',
            'SecurityError': 'Access denied due to security restrictions. Please use HTTPS.',
            'AbortError': 'Operation was cancelled by the user.',
            'NotSupportedError': 'This feature is not supported by your browser.',
            'InvalidStateError': 'WebRTC connection is in an invalid state.',
            'OperationError': 'WebRTC operation failed due to system error.',
            'NetworkError': 'Network error occurred during WebRTC operation.',
            'InternalError': 'Internal browser error occurred.'
        };
        
        if (error && error.name && errorMessages[error.name]) {
            return errorMessages[error.name];
        }
        
        if (error && error.message) {
            return `WebRTC Error: ${error.message}`;
        }
        
        return 'An unknown WebRTC error occurred. Please try again.';
    }
    
    /**
     * Handle WebRTC errors with user-friendly messages
     */
    handleWebRTCError(error, context = '') {
        const userMessage = this.getErrorMessage(error);
        const technicalMessage = `${context}: ${error.name || 'Unknown'} - ${error.message || 'No details'}`;
        
        console.error('WebRTC Error:', technicalMessage);
        
        if (this.onError) {
            this.onError({
                userMessage,
                technicalMessage,
                error,
                context,
                browserSupport: this.browserSupport
            });
        }
        
        return userMessage;
    }
    
    /**
     * Show browser compatibility warnings
     */
    showCompatibilityWarnings() {
        if (this.browserSupport.warnings.length > 0 && this.onWarning) {
            this.onWarning({
                type: 'compatibility',
                warnings: this.browserSupport.warnings,
                browserSupport: this.browserSupport
            });
        }
    }
    
    /**
     * Check if WebRTC is supported
     */
    static isSupported() {
        return !!(navigator.mediaDevices && 
                 navigator.mediaDevices.getUserMedia && 
                 window.RTCPeerConnection);
    }
    
    /**
     * Check if currently screen sharing
     */
    isScreenSharing() {
        return this.localScreenStream !== null;
    }
    
    /**
     * Check if screen sharing is supported
     */
    static isScreenShareSupported() {
        return !!(navigator.mediaDevices && 
                 navigator.mediaDevices.getDisplayMedia);
    }
    
    /**
     * Get browser support information
     */
    getBrowserSupport() {
        return this.browserSupport;
    }
}

// Export for use in other modules
window.WebRTCManager = WebRTCManager;