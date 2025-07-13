package transport

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// SSETransport implements MCP communication over Server-Sent Events
type SSETransport struct {
	*BaseTransport

	// HTTP server for SSE endpoint
	server *http.Server
	mux    *http.ServeMux

	// Client connections
	clients map[string]*SSEClient
	mu      sync.RWMutex

	// Configuration
	config SSEConfig

	// Control
	ctx    context.Context
	cancel context.CancelFunc
}

// SSEConfig holds configuration for SSE transport
type SSEConfig struct {
	// Host to bind the SSE server to
	Host string `json:"host"`

	// Port to bind the SSE server to
	Port int `json:"port"`

	// Path for SSE endpoint
	Path string `json:"path"`

	// CORS settings
	AllowOrigin      string `json:"allow_origin"`
	AllowCredentials bool   `json:"allow_credentials"`

	// Connection settings
	KeepAliveInterval time.Duration `json:"keep_alive_interval"`
	ClientTimeout     time.Duration `json:"client_timeout"`

	// Buffer settings
	MessageBufferSize int `json:"message_buffer_size"`
}

// DefaultSSEConfig returns default SSE configuration
func DefaultSSEConfig() SSEConfig {
	return SSEConfig{
		Host:              "localhost",
		Port:              8080,
		Path:              "/mcp/sse",
		AllowOrigin:       "*",
		AllowCredentials:  false,
		KeepAliveInterval: 30 * time.Second,
		ClientTimeout:     5 * time.Minute,
		MessageBufferSize: 100,
	}
}

// SSEClient represents a connected SSE client
type SSEClient struct {
	ID       string
	Writer   http.ResponseWriter
	Flusher  http.Flusher
	Request  *http.Request
	Messages chan *Message
	Done     chan struct{}
	LastSeen time.Time
}

// NewSSEClient creates a new SSE client
func NewSSEClient(id string, w http.ResponseWriter, r *http.Request, bufferSize int) *SSEClient {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil
	}

	return &SSEClient{
		ID:       id,
		Writer:   w,
		Flusher:  flusher,
		Request:  r,
		Messages: make(chan *Message, bufferSize),
		Done:     make(chan struct{}),
		LastSeen: time.Now(),
	}
}

// Send sends a message to the SSE client
func (c *SSEClient) Send(message *Message) error {
	select {
	case c.Messages <- message:
		c.LastSeen = time.Now()
		return nil
	default:
		return fmt.Errorf("client message buffer full")
	}
}

// Close closes the SSE client connection
func (c *SSEClient) Close() {
	close(c.Done)
	close(c.Messages)
}

// NewSSETransport creates a new SSE transport
func NewSSETransport(config SSEConfig) *SSETransport {
	ctx, cancel := context.WithCancel(context.Background())

	transport := &SSETransport{
		BaseTransport: NewBaseTransport(TransportSSE),
		clients:       make(map[string]*SSEClient),
		config:        config,
		ctx:           ctx,
		cancel:        cancel,
	}

	// Setup HTTP server
	transport.mux = http.NewServeMux()
	transport.setupRoutes()

	transport.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%d", config.Host, config.Port),
		Handler: transport.mux,
	}

	return transport
}

// Start begins listening for SSE connections
func (st *SSETransport) Start(ctx context.Context) error {
	if st.IsConnected() {
		return fmt.Errorf("SSE transport already started")
	}

	st.SetConnected(true)

	// Start HTTP server
	go func() {
		if err := st.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("SSE server error: %v\n", err)
		}
	}()

	// Start client cleanup routine
	go st.cleanupClients()

	return nil
}

// Stop gracefully shuts down the SSE transport
func (st *SSETransport) Stop(ctx context.Context) error {
	if !st.IsConnected() {
		return nil
	}

	st.SetConnected(false)
	st.cancel()

	// Close all clients
	st.mu.Lock()
	for _, client := range st.clients {
		client.Close()
	}
	st.clients = make(map[string]*SSEClient)
	st.mu.Unlock()

	// Shutdown HTTP server
	if err := st.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown SSE server: %w", err)
	}

	// Close the message channel
	st.Close()

	return nil
}

// Send sends a message to all connected SSE clients
func (st *SSETransport) Send(ctx context.Context, message *Message) error {
	if !st.IsConnected() {
		return fmt.Errorf("SSE transport not connected")
	}

	st.mu.RLock()
	clients := make([]*SSEClient, 0, len(st.clients))
	for _, client := range st.clients {
		clients = append(clients, client)
	}
	st.mu.RUnlock()

	// Send to all clients
	var lastErr error
	for _, client := range clients {
		if err := client.Send(message); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// SendToClient sends a message to a specific client
func (st *SSETransport) SendToClient(ctx context.Context, clientID string, message *Message) error {
	st.mu.RLock()
	client, exists := st.clients[clientID]
	st.mu.RUnlock()

	if !exists {
		return fmt.Errorf("client %s not found", clientID)
	}

	return client.Send(message)
}

// setupRoutes configures the HTTP routes for SSE
func (st *SSETransport) setupRoutes() {
	st.mux.HandleFunc(st.config.Path, st.handleSSE)
	st.mux.HandleFunc(st.config.Path+"/send", st.handleSend)
}

// handleSSE handles SSE connections
func (st *SSETransport) handleSSE(w http.ResponseWriter, r *http.Request) {
	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Set CORS headers
	if st.config.AllowOrigin != "" {
		w.Header().Set("Access-Control-Allow-Origin", st.config.AllowOrigin)
	}
	if st.config.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	// Generate client ID
	clientID := fmt.Sprintf("client_%d", time.Now().UnixNano())

	// Create SSE client
	client := NewSSEClient(clientID, w, r, st.config.MessageBufferSize)
	if client == nil {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	// Register client
	st.mu.Lock()
	st.clients[clientID] = client
	st.mu.Unlock()

	// Send initial connection message
	fmt.Fprintf(w, "data: {\"type\":\"connection\",\"client_id\":\"%s\"}\n\n", clientID)
	client.Flusher.Flush()

	// Handle client messages
	go st.handleClientMessages(client)

	// Keep connection alive
	ticker := time.NewTicker(st.config.KeepAliveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-client.Done:
			st.removeClient(clientID)
			return
		case <-r.Context().Done():
			st.removeClient(clientID)
			return
		case <-st.ctx.Done():
			st.removeClient(clientID)
			return
		case message := <-client.Messages:
			if err := st.writeSSEMessage(client, message); err != nil {
				st.removeClient(clientID)
				return
			}
		case <-ticker.C:
			// Send keep-alive
			fmt.Fprintf(w, ": keep-alive\n\n")
			client.Flusher.Flush()
		}
	}
}

// handleSend handles incoming messages from clients
func (st *SSETransport) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set CORS headers
	if st.config.AllowOrigin != "" {
		w.Header().Set("Access-Control-Allow-Origin", st.config.AllowOrigin)
	}

	// Decode message
	messageData := r.FormValue("message")
	message, err := NewJSONCodec().Decode([]byte(messageData))
	if err != nil {
		http.Error(w, "Invalid message format", http.StatusBadRequest)
		return
	}

	// Send to message channel
	st.SendMessage(message)

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		// Log error but don't fail the request since headers are already sent
		log.Printf("Failed to write response: %v", err)
	}
}

// handleClientMessages processes messages from a specific client
func (st *SSETransport) handleClientMessages(client *SSEClient) {
	// For SSE, we typically don't receive messages from clients
	// This is mainly for handling client disconnections
	<-client.Request.Context().Done()
	client.Close()
}

// writeSSEMessage writes a message in SSE format
func (st *SSETransport) writeSSEMessage(client *SSEClient, message *Message) error {
	// Encode message as JSON
	data, err := NewJSONCodec().Encode(message)
	if err != nil {
		return err
	}

	// Write SSE format
	if message.ID != "" {
		fmt.Fprintf(client.Writer, "id: %s\n", message.ID)
	}
	fmt.Fprintf(client.Writer, "data: %s\n\n", string(data))

	client.Flusher.Flush()
	return nil
}

// removeClient removes a client from the transport
func (st *SSETransport) removeClient(clientID string) {
	st.mu.Lock()
	defer st.mu.Unlock()

	if client, exists := st.clients[clientID]; exists {
		client.Close()
		delete(st.clients, clientID)
	}
}

// cleanupClients periodically removes inactive clients
func (st *SSETransport) cleanupClients() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-st.ctx.Done():
			return
		case <-ticker.C:
			st.mu.Lock()
			now := time.Now()
			for clientID, client := range st.clients {
				if now.Sub(client.LastSeen) > st.config.ClientTimeout {
					client.Close()
					delete(st.clients, clientID)
				}
			}
			st.mu.Unlock()
		}
	}
}

// GetConnectedClients returns the number of connected clients
func (st *SSETransport) GetConnectedClients() int {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return len(st.clients)
}

// GetClientIDs returns all connected client IDs
func (st *SSETransport) GetClientIDs() []string {
	st.mu.RLock()
	defer st.mu.RUnlock()

	ids := make([]string, 0, len(st.clients))
	for id := range st.clients {
		ids = append(ids, id)
	}
	return ids
}

// SSEServer provides a high-level interface for SSE-based MCP servers
type SSEServer struct {
	transport *SSETransport
	handler   MessageHandler
	config    SSEConfig
}

// NewSSEServer creates a new SSE-based MCP server
func NewSSEServer(handler MessageHandler, config SSEConfig) *SSEServer {
	return &SSEServer{
		transport: NewSSETransport(config),
		handler:   handler,
		config:    config,
	}
}

// Start starts the SSE server
func (ss *SSEServer) Start(ctx context.Context) error {
	// Create transport manager
	manager := NewTransportManager(ss.handler)

	// Register SSE transport
	if err := manager.RegisterTransport(ss.transport); err != nil {
		return fmt.Errorf("failed to register SSE transport: %w", err)
	}

	// Start SSE transport
	if err := manager.StartTransport(TransportSSE); err != nil {
		return fmt.Errorf("failed to start SSE transport: %w", err)
	}

	// Wait for context cancellation
	<-ctx.Done()

	// Stop transport
	return manager.StopTransport(TransportSSE)
}

// Stop stops the SSE server
func (ss *SSEServer) Stop(ctx context.Context) error {
	return ss.transport.Stop(ctx)
}

// BroadcastMessage broadcasts a message to all connected clients
func (ss *SSEServer) BroadcastMessage(ctx context.Context, message *Message) error {
	return ss.transport.Send(ctx, message)
}

// SendToClient sends a message to a specific client
func (ss *SSEServer) SendToClient(ctx context.Context, clientID string, message *Message) error {
	return ss.transport.SendToClient(ctx, clientID, message)
}

// GetConnectedClients returns the number of connected clients
func (ss *SSEServer) GetConnectedClients() int {
	return ss.transport.GetConnectedClients()
}
