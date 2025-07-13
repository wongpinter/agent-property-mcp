package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// TransportType represents the type of transport protocol
type TransportType string

const (
	TransportHTTP  TransportType = "http"
	TransportStdio TransportType = "stdio"
	TransportSSE   TransportType = "sse"
)

// Message represents a generic MCP message
type Message struct {
	ID     string                 `json:"id,omitempty"`
	Method string                 `json:"method"`
	Params map[string]interface{} `json:"params,omitempty"`
	Result interface{}            `json:"result,omitempty"`
	Error  *mcp.MCPError          `json:"error,omitempty"`
}

// Transport defines the interface for MCP transport protocols
type Transport interface {
	// Start begins listening for messages on this transport
	Start(ctx context.Context) error

	// Stop gracefully shuts down the transport
	Stop(ctx context.Context) error

	// Send sends a message through this transport
	Send(ctx context.Context, message *Message) error

	// Receive returns a channel for receiving messages
	Receive() <-chan *Message

	// Type returns the transport type
	Type() TransportType

	// IsConnected returns whether the transport is currently connected
	IsConnected() bool
}

// MessageHandler handles incoming MCP messages
type MessageHandler interface {
	HandleMessage(ctx context.Context, message *Message) (*Message, error)
}

// TransportManager manages multiple transport protocols
type TransportManager struct {
	transports map[TransportType]Transport
	handler    MessageHandler
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewTransportManager creates a new transport manager
func NewTransportManager(handler MessageHandler) *TransportManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &TransportManager{
		transports: make(map[TransportType]Transport),
		handler:    handler,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// RegisterTransport registers a transport with the manager
func (tm *TransportManager) RegisterTransport(transport Transport) error {
	transportType := transport.Type()
	if _, exists := tm.transports[transportType]; exists {
		return fmt.Errorf("transport %s already registered", transportType)
	}

	tm.transports[transportType] = transport
	return nil
}

// StartTransport starts a specific transport
func (tm *TransportManager) StartTransport(transportType TransportType) error {
	transport, exists := tm.transports[transportType]
	if !exists {
		return fmt.Errorf("transport %s not registered", transportType)
	}

	// Start the transport
	if err := transport.Start(tm.ctx); err != nil {
		return fmt.Errorf("failed to start transport %s: %w", transportType, err)
	}

	// Start message handling for this transport
	go tm.handleTransportMessages(transport)

	return nil
}

// StartAllTransports starts all registered transports
func (tm *TransportManager) StartAllTransports() error {
	for transportType := range tm.transports {
		if err := tm.StartTransport(transportType); err != nil {
			return err
		}
	}
	return nil
}

// StopTransport stops a specific transport
func (tm *TransportManager) StopTransport(transportType TransportType) error {
	transport, exists := tm.transports[transportType]
	if !exists {
		return fmt.Errorf("transport %s not registered", transportType)
	}

	return transport.Stop(tm.ctx)
}

// StopAllTransports stops all transports
func (tm *TransportManager) StopAllTransports() error {
	var lastErr error
	for transportType, transport := range tm.transports {
		if err := transport.Stop(tm.ctx); err != nil {
			lastErr = fmt.Errorf("failed to stop transport %s: %w", transportType, err)
		}
	}

	tm.cancel()
	return lastErr
}

// SendMessage sends a message through a specific transport
func (tm *TransportManager) SendMessage(transportType TransportType, message *Message) error {
	transport, exists := tm.transports[transportType]
	if !exists {
		return fmt.Errorf("transport %s not registered", transportType)
	}

	if !transport.IsConnected() {
		return fmt.Errorf("transport %s is not connected", transportType)
	}

	return transport.Send(tm.ctx, message)
}

// BroadcastMessage sends a message through all connected transports
func (tm *TransportManager) BroadcastMessage(message *Message) error {
	var lastErr error
	for transportType, transport := range tm.transports {
		if transport.IsConnected() {
			if err := transport.Send(tm.ctx, message); err != nil {
				lastErr = fmt.Errorf("failed to send via transport %s: %w", transportType, err)
			}
		}
	}
	return lastErr
}

// GetTransport returns a specific transport
func (tm *TransportManager) GetTransport(transportType TransportType) (Transport, bool) {
	transport, exists := tm.transports[transportType]
	return transport, exists
}

// GetConnectedTransports returns all currently connected transports
func (tm *TransportManager) GetConnectedTransports() []TransportType {
	var connected []TransportType
	for transportType, transport := range tm.transports {
		if transport.IsConnected() {
			connected = append(connected, transportType)
		}
	}
	return connected
}

// handleTransportMessages handles incoming messages from a transport
func (tm *TransportManager) handleTransportMessages(transport Transport) {
	for {
		select {
		case <-tm.ctx.Done():
			return
		case message := <-transport.Receive():
			if message == nil {
				continue
			}

			// Handle the message
			response, err := tm.handler.HandleMessage(tm.ctx, message)
			if err != nil {
				// Create error response
				response = &Message{
					ID:    message.ID,
					Error: mcp.NewMCPError("handler_error", err.Error()),
				}
			}

			// Send response if we have one
			if response != nil && response.ID != "" {
				if err := transport.Send(tm.ctx, response); err != nil {
					// Log error but don't fail
					fmt.Printf("Failed to send response: %v\n", err)
				}
			}
		}
	}
}

// BaseTransport provides common functionality for transport implementations
type BaseTransport struct {
	transportType TransportType
	connected     bool
	messageChan   chan *Message
}

// NewBaseTransport creates a new base transport
func NewBaseTransport(transportType TransportType) *BaseTransport {
	return &BaseTransport{
		transportType: transportType,
		connected:     false,
		messageChan:   make(chan *Message, 100), // Buffered channel
	}
}

// Type returns the transport type
func (bt *BaseTransport) Type() TransportType {
	return bt.transportType
}

// IsConnected returns whether the transport is connected
func (bt *BaseTransport) IsConnected() bool {
	return bt.connected
}

// Receive returns the message channel
func (bt *BaseTransport) Receive() <-chan *Message {
	return bt.messageChan
}

// SetConnected sets the connection status
func (bt *BaseTransport) SetConnected(connected bool) {
	bt.connected = connected
}

// SendMessage sends a message to the message channel
func (bt *BaseTransport) SendMessage(message *Message) {
	select {
	case bt.messageChan <- message:
	default:
		// Channel is full, drop message or handle overflow
		fmt.Printf("Message channel full, dropping message: %+v\n", message)
	}
}

// Close closes the message channel
func (bt *BaseTransport) Close() {
	close(bt.messageChan)
}

// MessageCodec handles encoding/decoding of messages
type MessageCodec interface {
	Encode(message *Message) ([]byte, error)
	Decode(data []byte) (*Message, error)
}

// JSONCodec implements JSON encoding/decoding
type JSONCodec struct{}

// NewJSONCodec creates a new JSON codec
func NewJSONCodec() *JSONCodec {
	return &JSONCodec{}
}

// Encode encodes a message to JSON
func (c *JSONCodec) Encode(message *Message) ([]byte, error) {
	return json.Marshal(message)
}

// Decode decodes JSON data to a message
func (c *JSONCodec) Decode(data []byte) (*Message, error) {
	var message Message
	err := json.Unmarshal(data, &message)
	return &message, err
}

// StreamReader provides utilities for reading from streams
type StreamReader struct {
	reader io.Reader
	codec  MessageCodec
}

// NewStreamReader creates a new stream reader
func NewStreamReader(reader io.Reader, codec MessageCodec) *StreamReader {
	return &StreamReader{
		reader: reader,
		codec:  codec,
	}
}

// ReadMessage reads a single message from the stream
func (sr *StreamReader) ReadMessage() (*Message, error) {
	// For stdio, we expect line-delimited JSON
	buffer := make([]byte, 4096)
	n, err := sr.reader.Read(buffer)
	if err != nil {
		return nil, err
	}

	return sr.codec.Decode(buffer[:n])
}

// StreamWriter provides utilities for writing to streams
type StreamWriter struct {
	writer io.Writer
	codec  MessageCodec
}

// NewStreamWriter creates a new stream writer
func NewStreamWriter(writer io.Writer, codec MessageCodec) *StreamWriter {
	return &StreamWriter{
		writer: writer,
		codec:  codec,
	}
}

// WriteMessage writes a message to the stream
func (sw *StreamWriter) WriteMessage(message *Message) error {
	data, err := sw.codec.Encode(message)
	if err != nil {
		return err
	}

	// Add newline for stdio transport
	data = append(data, '\n')

	_, err = sw.writer.Write(data)
	return err
}

// TransportConfig holds configuration for transports
type TransportConfig struct {
	Type   TransportType          `json:"type"`
	Config map[string]interface{} `json:"config"`
}

// Validate validates the transport configuration
func (tc *TransportConfig) Validate() error {
	if tc.Type == "" {
		return fmt.Errorf("transport type is required")
	}

	switch tc.Type {
	case TransportHTTP, TransportStdio, TransportSSE:
		// Valid types
	default:
		return fmt.Errorf("unsupported transport type: %s", tc.Type)
	}

	return nil
}
