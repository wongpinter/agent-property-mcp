#!/bin/bash

# ProperMCP Standalone Installation Script
# This script installs ProperMCP as a systemd service

set -euo pipefail

# Configuration
PROPERMCP_USER="propermcp"
PROPERMCP_GROUP="propermcp"
PROPERMCP_HOME="/opt/propermcp"
PROPERMCP_VERSION="${PROPERMCP_VERSION:-latest}"
PROPERMCP_BINARY_URL="${PROPERMCP_BINARY_URL:-https://github.com/wongpinter/propermcp/releases/download/v${PROPERMCP_VERSION}/propermcp-linux-amd64}"
SERVICE_FILE="/etc/systemd/system/propermcp.service"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
check_root() {
    if [[ $EUID -ne 0 ]]; then
        log_error "This script must be run as root"
        exit 1
    fi
}

# Check system requirements
check_requirements() {
    log_info "Checking system requirements..."
    
    # Check OS
    if [[ ! -f /etc/os-release ]]; then
        log_error "Cannot determine OS version"
        exit 1
    fi
    
    # Check systemd
    if ! command -v systemctl &> /dev/null; then
        log_error "systemd is required but not found"
        exit 1
    fi
    
    # Check curl or wget
    if ! command -v curl &> /dev/null && ! command -v wget &> /dev/null; then
        log_error "curl or wget is required but not found"
        exit 1
    fi
    
    log_success "System requirements check passed"
}

# Create user and group
create_user() {
    log_info "Creating user and group..."
    
    if ! getent group "$PROPERMCP_GROUP" &> /dev/null; then
        groupadd --system "$PROPERMCP_GROUP"
        log_success "Created group: $PROPERMCP_GROUP"
    else
        log_info "Group $PROPERMCP_GROUP already exists"
    fi
    
    if ! getent passwd "$PROPERMCP_USER" &> /dev/null; then
        useradd --system --gid "$PROPERMCP_GROUP" --home-dir "$PROPERMCP_HOME" \
                --shell /bin/false --comment "ProperMCP Service User" "$PROPERMCP_USER"
        log_success "Created user: $PROPERMCP_USER"
    else
        log_info "User $PROPERMCP_USER already exists"
    fi
}

# Create directory structure
create_directories() {
    log_info "Creating directory structure..."
    
    mkdir -p "$PROPERMCP_HOME"/{bin,config,logs,data,tmp}
    chown -R "$PROPERMCP_USER:$PROPERMCP_GROUP" "$PROPERMCP_HOME"
    chmod 755 "$PROPERMCP_HOME"
    chmod 750 "$PROPERMCP_HOME"/{config,logs,data,tmp}
    
    log_success "Created directory structure"
}

# Download and install binary
install_binary() {
    log_info "Downloading ProperMCP binary..."
    
    local temp_file="/tmp/propermcp-binary"
    
    if command -v curl &> /dev/null; then
        curl -L -o "$temp_file" "$PROPERMCP_BINARY_URL"
    elif command -v wget &> /dev/null; then
        wget -O "$temp_file" "$PROPERMCP_BINARY_URL"
    fi
    
    # Verify download
    if [[ ! -f "$temp_file" ]]; then
        log_error "Failed to download ProperMCP binary"
        exit 1
    fi
    
    # Install binary
    mv "$temp_file" "$PROPERMCP_HOME/bin/propermcp"
    chmod 755 "$PROPERMCP_HOME/bin/propermcp"
    chown "$PROPERMCP_USER:$PROPERMCP_GROUP" "$PROPERMCP_HOME/bin/propermcp"
    
    log_success "Installed ProperMCP binary"
}

# Create configuration files
create_config() {
    log_info "Creating configuration files..."
    
    # Main configuration file
    cat > "$PROPERMCP_HOME/config/config.yaml" << 'EOF'
# ProperMCP Configuration
server:
  name: "ProperMCP Server"
  version: "1.0.0"
  host: "0.0.0.0"
  port: 8080
  
  # Capabilities
  capabilities:
    tools: true
    prompts: true
    resources: true
  
  # Timeouts
  timeouts:
    read: 30s
    write: 30s
    idle: 60s
    shutdown: 30s

# Logging configuration
logging:
  level: "info"
  format: "json"
  output: "file"
  file: "/opt/propermcp/logs/propermcp.log"
  max_size: 100
  max_backups: 5
  max_age: 30
  compress: true

# Security configuration
security:
  cors:
    enabled: true
    origins: ["*"]
    methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
    headers: ["Content-Type", "Authorization"]
  
  rate_limit:
    enabled: true
    requests_per_second: 100
    burst: 200

# Database configuration (optional)
database:
  enabled: false
  driver: "postgres"
  host: "localhost"
  port: 5432
  name: "propermcp"
  user: "propermcp"
  password: "changeme"
  ssl_mode: "disable"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime: "5m"

# Cache configuration (optional)
cache:
  enabled: false
  driver: "redis"
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  max_retries: 3
  pool_size: 10

# Metrics configuration
metrics:
  enabled: true
  port: 9090
  path: "/metrics"
EOF

    # Environment file
    cat > "$PROPERMCP_HOME/config/environment" << 'EOF'
# ProperMCP Environment Variables
# Override configuration values here

# Server settings
# MCP_HOST=0.0.0.0
# MCP_PORT=8080
# MCP_LOG_LEVEL=info

# Database settings (if enabled)
# DATABASE_HOST=localhost
# DATABASE_PORT=5432
# DATABASE_NAME=propermcp
# DATABASE_USER=propermcp
# DATABASE_PASSWORD=changeme

# Cache settings (if enabled)
# REDIS_HOST=localhost
# REDIS_PORT=6379
# REDIS_PASSWORD=

# Security settings
# JWT_SECRET=your-secret-key-change-in-production
# CORS_ORIGINS=*
# RATE_LIMIT_RPS=100
EOF

    # Set permissions
    chown -R "$PROPERMCP_USER:$PROPERMCP_GROUP" "$PROPERMCP_HOME/config"
    chmod 640 "$PROPERMCP_HOME/config/config.yaml"
    chmod 640 "$PROPERMCP_HOME/config/environment"
    
    log_success "Created configuration files"
}

# Install systemd service
install_service() {
    log_info "Installing systemd service..."
    
    cat > "$SERVICE_FILE" << 'EOF'
[Unit]
Description=ProperMCP Server
Documentation=https://github.com/wongpinter/propermcp
After=network.target
Wants=network.target

[Service]
Type=simple
User=propermcp
Group=propermcp
WorkingDirectory=/opt/propermcp
ExecStart=/opt/propermcp/bin/propermcp
ExecReload=/bin/kill -HUP $MAINPID
KillMode=mixed
KillSignal=SIGTERM
TimeoutStopSec=30
Restart=always
RestartSec=5
StartLimitInterval=60
StartLimitBurst=3

# Security settings
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/propermcp/logs /opt/propermcp/data
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectControlGroups=true
RestrictRealtime=true
RestrictNamespaces=true
LockPersonality=true
MemoryDenyWriteExecute=true
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
SystemCallFilter=@system-service
SystemCallErrorNumber=EPERM

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096
MemoryMax=1G
CPUQuota=100%

# Environment
Environment=MCP_CONFIG_FILE=/opt/propermcp/config/config.yaml
Environment=MCP_LOG_LEVEL=info
Environment=MCP_HOST=0.0.0.0
Environment=MCP_PORT=8080
EnvironmentFile=-/opt/propermcp/config/environment

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=propermcp

[Install]
WantedBy=multi-user.target
EOF

    # Reload systemd and enable service
    systemctl daemon-reload
    systemctl enable propermcp.service
    
    log_success "Installed systemd service"
}

# Create logrotate configuration
setup_logrotate() {
    log_info "Setting up log rotation..."
    
    cat > /etc/logrotate.d/propermcp << 'EOF'
/opt/propermcp/logs/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 propermcp propermcp
    postrotate
        systemctl reload propermcp.service > /dev/null 2>&1 || true
    endscript
}
EOF

    log_success "Configured log rotation"
}

# Main installation function
main() {
    log_info "Starting ProperMCP installation..."
    
    check_root
    check_requirements
    create_user
    create_directories
    install_binary
    create_config
    install_service
    setup_logrotate
    
    log_success "ProperMCP installation completed!"
    echo
    log_info "Next steps:"
    echo "  1. Edit configuration: $PROPERMCP_HOME/config/config.yaml"
    echo "  2. Set environment variables: $PROPERMCP_HOME/config/environment"
    echo "  3. Start the service: systemctl start propermcp"
    echo "  4. Check status: systemctl status propermcp"
    echo "  5. View logs: journalctl -u propermcp -f"
    echo
    log_info "Service management commands:"
    echo "  Start:   systemctl start propermcp"
    echo "  Stop:    systemctl stop propermcp"
    echo "  Restart: systemctl restart propermcp"
    echo "  Status:  systemctl status propermcp"
    echo "  Logs:    journalctl -u propermcp -f"
}

# Run main function
main "$@"
