package transport

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

// StdioTransport implements MCP communication over standard input/output
type StdioTransport struct {
	*BaseTransport
	
	// I/O streams
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	
	// Stream utilities
	reader *StreamReader
	writer *StreamWriter
	
	// Control
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	
	// Configuration
	config StdioConfig
}

// StdioConfig holds configuration for stdio transport
type StdioConfig struct {
	// UseStderr determines if errors should be written to stderr
	UseStderr bool `json:"use_stderr"`
	
	// BufferSize sets the buffer size for reading
	BufferSize int `json:"buffer_size"`
	
	// LineDelimited indicates if messages are line-delimited JSON
	LineDelimited bool `json:"line_delimited"`
}

// DefaultStdioConfig returns default stdio configuration
func DefaultStdioConfig() StdioConfig {
	return StdioConfig{
		UseStderr:     true,
		BufferSize:    4096,
		LineDelimited: true,
	}
}

// NewStdioTransport creates a new stdio transport
func NewStdioTransport(config StdioConfig) *StdioTransport {
	if config.BufferSize == 0 {
		config.BufferSize = 4096
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	transport := &StdioTransport{
		BaseTransport: NewBaseTransport(TransportStdio),
		stdin:         os.Stdin,
		stdout:        os.Stdout,
		stderr:        os.Stderr,
		ctx:           ctx,
		cancel:        cancel,
		config:        config,
	}
	
	// Initialize stream utilities
	codec := NewJSONCodec()
	transport.reader = NewStreamReader(transport.stdin, codec)
	transport.writer = NewStreamWriter(transport.stdout, codec)
	
	return transport
}

// NewStdioTransportWithStreams creates a stdio transport with custom streams
func NewStdioTransportWithStreams(stdin io.Reader, stdout, stderr io.Writer, config StdioConfig) *StdioTransport {
	if config.BufferSize == 0 {
		config.BufferSize = 4096
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	transport := &StdioTransport{
		BaseTransport: NewBaseTransport(TransportStdio),
		stdin:         stdin,
		stdout:        stdout,
		stderr:        stderr,
		ctx:           ctx,
		cancel:        cancel,
		config:        config,
	}
	
	// Initialize stream utilities
	codec := NewJSONCodec()
	transport.reader = NewStreamReader(transport.stdin, codec)
	transport.writer = NewStreamWriter(transport.stdout, codec)
	
	return transport
}

// Start begins listening for messages on stdin
func (st *StdioTransport) Start(ctx context.Context) error {
	if st.IsConnected() {
		return fmt.Errorf("stdio transport already started")
	}
	
	st.SetConnected(true)
	
	// Start reading from stdin
	st.wg.Add(1)
	go st.readLoop()
	
	return nil
}

// Stop gracefully shuts down the stdio transport
func (st *StdioTransport) Stop(ctx context.Context) error {
	if !st.IsConnected() {
		return nil
	}
	
	st.SetConnected(false)
	st.cancel()
	
	// Wait for read loop to finish
	st.wg.Wait()
	
	// Close the message channel
	st.Close()
	
	return nil
}

// Send sends a message through stdout
func (st *StdioTransport) Send(ctx context.Context, message *Message) error {
	if !st.IsConnected() {
		return fmt.Errorf("stdio transport not connected")
	}
	
	// Write to stdout for normal messages
	if message.Error == nil {
		return st.writer.WriteMessage(message)
	}
	
	// Write errors to stderr if configured
	if st.config.UseStderr {
		errorWriter := NewStreamWriter(st.stderr, NewJSONCodec())
		return errorWriter.WriteMessage(message)
	}
	
	return st.writer.WriteMessage(message)
}

// readLoop continuously reads messages from stdin
func (st *StdioTransport) readLoop() {
	defer st.wg.Done()
	
	if st.config.LineDelimited {
		st.readLineDelimited()
	} else {
		st.readStream()
	}
}

// readLineDelimited reads line-delimited JSON messages
func (st *StdioTransport) readLineDelimited() {
	scanner := bufio.NewScanner(st.stdin)
	scanner.Buffer(make([]byte, st.config.BufferSize), st.config.BufferSize*2)
	
	for {
		select {
		case <-st.ctx.Done():
			return
		default:
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					st.handleError(fmt.Errorf("stdin scan error: %w", err))
				}
				return
			}
			
			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}
			
			message, err := st.reader.codec.Decode(line)
			if err != nil {
				st.handleError(fmt.Errorf("message decode error: %w", err))
				continue
			}
			
			st.SendMessage(message)
		}
	}
}

// readStream reads from a continuous stream
func (st *StdioTransport) readStream() {
	buffer := make([]byte, st.config.BufferSize)
	
	for {
		select {
		case <-st.ctx.Done():
			return
		default:
			n, err := st.stdin.Read(buffer)
			if err != nil {
				if err == io.EOF {
					return
				}
				st.handleError(fmt.Errorf("stdin read error: %w", err))
				continue
			}
			
			if n == 0 {
				continue
			}
			
			message, err := st.reader.codec.Decode(buffer[:n])
			if err != nil {
				st.handleError(fmt.Errorf("message decode error: %w", err))
				continue
			}
			
			st.SendMessage(message)
		}
	}
}

// handleError handles errors during message processing
func (st *StdioTransport) handleError(err error) {
	if st.config.UseStderr {
		fmt.Fprintf(st.stderr, "stdio transport error: %v\n", err)
	}
}

// StdioServer provides a high-level interface for stdio-based MCP servers
type StdioServer struct {
	transport *StdioTransport
	handler   MessageHandler
	config    StdioConfig
}

// NewStdioServer creates a new stdio-based MCP server
func NewStdioServer(handler MessageHandler, config StdioConfig) *StdioServer {
	return &StdioServer{
		transport: NewStdioTransport(config),
		handler:   handler,
		config:    config,
	}
}

// Start starts the stdio server
func (ss *StdioServer) Start(ctx context.Context) error {
	// Create transport manager
	manager := NewTransportManager(ss.handler)
	
	// Register stdio transport
	if err := manager.RegisterTransport(ss.transport); err != nil {
		return fmt.Errorf("failed to register stdio transport: %w", err)
	}
	
	// Start stdio transport
	if err := manager.StartTransport(TransportStdio); err != nil {
		return fmt.Errorf("failed to start stdio transport: %w", err)
	}
	
	// Wait for context cancellation
	<-ctx.Done()
	
	// Stop transport
	return manager.StopTransport(TransportStdio)
}

// Stop stops the stdio server
func (ss *StdioServer) Stop(ctx context.Context) error {
	return ss.transport.Stop(ctx)
}

// SendMessage sends a message through the stdio transport
func (ss *StdioServer) SendMessage(ctx context.Context, message *Message) error {
	return ss.transport.Send(ctx, message)
}

// StdioClient provides a client interface for stdio communication
type StdioClient struct {
	transport *StdioTransport
	responses map[string]chan *Message
	mu        sync.RWMutex
	nextID    int
}

// NewStdioClient creates a new stdio client
func NewStdioClient(config StdioConfig) *StdioClient {
	return &StdioClient{
		transport: NewStdioTransport(config),
		responses: make(map[string]chan *Message),
	}
}

// Start starts the stdio client
func (sc *StdioClient) Start(ctx context.Context) error {
	if err := sc.transport.Start(ctx); err != nil {
		return err
	}
	
	// Start response handling
	go sc.handleResponses()
	
	return nil
}

// Stop stops the stdio client
func (sc *StdioClient) Stop(ctx context.Context) error {
	return sc.transport.Stop(ctx)
}

// SendRequest sends a request and waits for a response
func (sc *StdioClient) SendRequest(ctx context.Context, method string, params map[string]interface{}) (*Message, error) {
	// Generate request ID
	sc.mu.Lock()
	sc.nextID++
	id := fmt.Sprintf("req_%d", sc.nextID)
	sc.mu.Unlock()
	
	// Create response channel
	responseChan := make(chan *Message, 1)
	sc.mu.Lock()
	sc.responses[id] = responseChan
	sc.mu.Unlock()
	
	// Clean up response channel when done
	defer func() {
		sc.mu.Lock()
		delete(sc.responses, id)
		close(responseChan)
		sc.mu.Unlock()
	}()
	
	// Send request
	request := &Message{
		ID:     id,
		Method: method,
		Params: params,
	}
	
	if err := sc.transport.Send(ctx, request); err != nil {
		return nil, err
	}
	
	// Wait for response
	select {
	case response := <-responseChan:
		return response, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// SendNotification sends a notification (no response expected)
func (sc *StdioClient) SendNotification(ctx context.Context, method string, params map[string]interface{}) error {
	notification := &Message{
		Method: method,
		Params: params,
	}
	
	return sc.transport.Send(ctx, notification)
}

// handleResponses handles incoming responses
func (sc *StdioClient) handleResponses() {
	for message := range sc.transport.Receive() {
		if message.ID == "" {
			// Notification or error without ID
			continue
		}
		
		sc.mu.RLock()
		responseChan, exists := sc.responses[message.ID]
		sc.mu.RUnlock()
		
		if exists {
			select {
			case responseChan <- message:
			default:
				// Channel full or closed
			}
		}
	}
}
