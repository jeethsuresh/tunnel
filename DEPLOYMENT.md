# Deployment Guide

## Quick Start

1. **Build the project**:
   ```bash
   ./build.sh
   ```

2. **Run the server**:
   ```bash
   ./tunnel
   ```

3. **Access the web interface**:
   Open http://localhost:8080 in your browser

## Production Deployment

### 1. Domain Setup

For production use, you'll need a domain name and DNS configuration:

```bash
# Set your domain
export TUNNEL_DOMAIN="yourdomain.com"
export TUNNEL_PORT="80"  # or 443 for HTTPS
```

### 2. DNS Configuration

Configure wildcard DNS records:

```
*.yourdomain.com    A    YOUR_SERVER_IP
yourdomain.com      A    YOUR_SERVER_IP
```

### 3. SSL/HTTPS Setup

For HTTPS support, you'll need SSL certificates. You can use Let's Encrypt:

```bash
# Install certbot
sudo apt-get install certbot

# Get certificate for your domain
sudo certbot certonly --standalone -d yourdomain.com -d *.yourdomain.com
```

### 4. Reverse Proxy (Optional)

You can use nginx as a reverse proxy:

```nginx
server {
    listen 80;
    server_name yourdomain.com *.yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com *.yourdomain.com;
    
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;
    
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}
```

### 5. Systemd Service

Create a systemd service for automatic startup:

```bash
sudo nano /etc/systemd/system/tunnel.service
```

```ini
[Unit]
Description=Tunnel Server
After=network.target

[Service]
Type=simple
User=tunnel
WorkingDirectory=/opt/tunnel
ExecStart=/opt/tunnel/tunnel
Restart=always
RestartSec=5
Environment=TUNNEL_DOMAIN=yourdomain.com
Environment=TUNNEL_PORT=8080

[Install]
WantedBy=multi-user.target
```

Enable and start the service:

```bash
sudo systemctl enable tunnel
sudo systemctl start tunnel
```

## Security Considerations

### 1. Firewall Configuration

```bash
# Allow HTTP and HTTPS
sudo ufw allow 80
sudo ufw allow 443

# Allow SSH (if needed)
sudo ufw allow 22

# Enable firewall
sudo ufw enable
```

### 2. Authentication (Future Enhancement)

The current implementation doesn't include authentication. For production use, consider adding:

- User authentication
- API key management
- Rate limiting
- Access control lists

### 3. Monitoring

Set up monitoring for:

- Server uptime
- Tunnel usage
- Resource consumption
- Error logs

## Testing

### Local Testing

1. **Start the tunnel server**:
   ```bash
   ./tunnel
   ```

2. **Start a test service**:
   ```bash
   ./test-server 3000
   ```

3. **Create a tunnel**:
   Visit http://localhost:8080 and create a tunnel for subdomain "test" and port 3000

4. **Test the tunnel**:
   Add to `/etc/hosts`:
   ```
   127.0.0.1 test.localhost
   ```
   
   Then visit: http://test.localhost:8080

### Production Testing

1. Deploy with proper DNS configuration
2. Create tunnels through the web interface
3. Test access from external devices
4. Verify WebSocket connections work properly

## Troubleshooting

### Common Issues

1. **Tunnel not accessible**:
   - Check DNS configuration
   - Verify firewall settings
   - Check server logs

2. **WebSocket connection fails**:
   - Ensure reverse proxy supports WebSocket upgrades
   - Check CORS settings
   - Verify WebSocket endpoint is accessible

3. **WASM not loading**:
   - Check static file serving
   - Verify wasm_exec.js is present
   - Check browser console for errors

### Logs

Check systemd logs:
```bash
sudo journalctl -u tunnel -f
```

Or run directly for debugging:
```bash
./tunnel
```

## Performance Tuning

### 1. Connection Limits

The server handles multiple concurrent tunnels. Monitor:

- Memory usage per tunnel
- WebSocket connection count
- Network bandwidth usage

### 2. Resource Management

Consider implementing:

- Tunnel timeout policies
- Connection pooling
- Memory limits per tunnel
- Automatic cleanup of inactive tunnels

## Backup and Recovery

### 1. Configuration Backup

```bash
# Backup configuration
cp go.mod go.sum /backup/
```

### 2. Database Backup (if added)

If you add persistent storage:

```bash
# Backup tunnel data
cp tunnel.db /backup/
```

### 3. Recovery

1. Restore configuration files
2. Restart the service
3. Verify tunnel functionality
