package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
	"repo.nusatek.id/sugeng/propermcp/pkg/transport"
)

// MultiTransportServer demonstrates MCP server with multiple transport protocols
type MultiTransportServer struct {
	mcpServer        *server.Server
	transportManager *transport.TransportManager
	messageHandler   *MCPMessageHandler
}

// MCPMessageHandler adapts MCP server to transport message handler interface
type MCPMessageHandler struct {
	server *server.Server
}

func NewMCPMessageHandler(s *server.Server) *MCPMessageHandler {
	return &MCPMessageHandler{server: s}
}

func (h *MCPMessageHandler) HandleMessage(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	switch message.Method {
	case "tools/list":
		return h.handleToolsList(ctx, message)
	case "tools/invoke":
		return h.handleToolInvoke(ctx, message)
	case "prompts/list":
		return h.handlePromptsList(ctx, message)
	case "prompts/invoke":
		return h.handlePromptInvoke(ctx, message)
	case "server/status":
		return h.handleServerStatus(ctx, message)
	default:
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError("method_not_found", "unknown method", message.Method),
		}, nil
	}
}

func (h *MCPMessageHandler) handleServerStatus(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	status := h.server.GetStatus()
	return &transport.Message{
		ID:     message.ID,
		Result: status,
	}, nil
}

func (h *MCPMessageHandler) handleToolsList(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	tools := h.server.GetTools()
	response := mcp.NewToolListResponse(tools)
	return &transport.Message{
		ID:     message.ID,
		Result: response,
	}, nil
}

func (h *MCPMessageHandler) handleToolInvoke(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	// Extract parameters
	toolName, ok := message.Params["tool_name"].(string)
	if !ok {
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "tool_name is required"),
		}, nil
	}

	operationName, ok := message.Params["operation_name"].(string)
	if !ok {
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "operation_name is required"),
		}, nil
	}

	arguments, ok := message.Params["arguments"].(map[string]interface{})
	if !ok {
		arguments = make(map[string]interface{})
	}

	// Get tool and handler
	tool, exists := h.server.GetTool(toolName)
	if !exists {
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError(mcp.ErrorCodeToolNotFound, "tool not found", toolName),
		}, nil
	}

	// Execute tool (simplified - in real implementation, use executor)
	result := map[string]interface{}{
		"tool":      tool.Name(),
		"operation": operationName,
		"arguments": arguments,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	response := mcp.NewSuccessResponse(result)
	return &transport.Message{
		ID:     message.ID,
		Result: response,
	}, nil
}

func (h *MCPMessageHandler) handlePromptsList(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	prompts := h.server.GetPrompts()
	response := mcp.NewPromptListResponse(prompts)
	return &transport.Message{
		ID:     message.ID,
		Result: response,
	}, nil
}

func (h *MCPMessageHandler) handlePromptInvoke(ctx context.Context, message *transport.Message) (*transport.Message, error) {
	// Extract parameters
	promptName, ok := message.Params["prompt_name"].(string)
	if !ok {
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "prompt_name is required"),
		}, nil
	}

	arguments, ok := message.Params["arguments"].(map[string]interface{})
	if !ok {
		arguments = make(map[string]interface{})
	}

	// Get prompt
	prompt, exists := h.server.GetPrompt(promptName)
	if !exists {
		return &transport.Message{
			ID:    message.ID,
			Error: mcp.NewMCPError(mcp.ErrorCodePromptNotFound, "prompt not found", promptName),
		}, nil
	}

	// Execute prompt (simplified)
	result := fmt.Sprintf("Executed prompt '%s' with arguments: %v", prompt.Name(), arguments)

	response := mcp.NewSuccessResponse(result)
	return &transport.Message{
		ID:     message.ID,
		Result: response,
	}, nil
}

// EchoTool for demonstration
type EchoTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewEchoTool() *EchoTool {
	return &EchoTool{
		name:        "echo",
		description: "Simple echo tool for testing transport protocols",
		operations: []mcp.Operation{
			{
				Name:        "echo",
				Description: "Echo back the input message",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("message", true, "Message to echo"),
					mcp.WithStringParameter("transport", false, "Transport type used"),
				},
			},
		},
	}
}

func (t *EchoTool) Name() string {
	return t.name
}

func (t *EchoTool) Description() string {
	return t.description
}

func (t *EchoTool) Operations() []mcp.Operation {
	return t.operations
}

// EchoHandler handles echo operations
type EchoHandler struct{}

func NewEchoHandler() *EchoHandler {
	return &EchoHandler{}
}

func (h *EchoHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "echo":
		message, ok := args["message"].(string)
		if !ok {
			return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "message must be a string")
		}

		transportType := "unknown"
		if t, exists := args["transport"]; exists {
			if tStr, ok := t.(string); ok {
				transportType = tStr
			}
		}

		return map[string]interface{}{
			"echoed":    message,
			"transport": transportType,
			"timestamp": time.Now().Format(time.RFC3339),
		}, nil
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

// StatusPrompt for demonstration
type StatusPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewStatusPrompt() *StatusPrompt {
	return &StatusPrompt{
		name:        "transport_status",
		description: "Get status of all transport protocols",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("format", "string", "Output format", false, "json", "text"),
		},
	}
}

func (p *StatusPrompt) Name() string {
	return p.name
}

func (p *StatusPrompt) Description() string {
	return p.description
}

func (p *StatusPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// StatusPromptHandler handles status prompts
type StatusPromptHandler struct {
	transportManager *transport.TransportManager
}

func NewStatusPromptHandler(tm *transport.TransportManager) *StatusPromptHandler {
	return &StatusPromptHandler{transportManager: tm}
}

func (h *StatusPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	format := "json"
	if f, exists := args["format"]; exists {
		if fStr, ok := f.(string); ok {
			format = fStr
		}
	}

	connected := h.transportManager.GetConnectedTransports()

	if format == "text" {
		result := "Transport Status:\n"
		for _, transportType := range connected {
			result += fmt.Sprintf("  - %s: connected\n", transportType)
		}
		return result, nil
	}

	// JSON format
	status := map[string]interface{}{
		"connected_transports": connected,
		"total_connected":      len(connected),
		"timestamp":            time.Now().Format(time.RFC3339),
	}

	data := fmt.Sprintf("%+v", status)
	return data, nil
}

func NewMultiTransportServer() *MultiTransportServer {
	// Create MCP server
	mcpServer := server.NewServer("Multi-Transport MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	// Register echo tool
	echoTool := NewEchoTool()
	echoHandler := NewEchoHandler()
	if err := mcpServer.RegisterTool(echoTool, echoHandler); err != nil {
		log.Fatalf("Failed to register echo tool: %v", err)
	}

	// Create message handler
	messageHandler := NewMCPMessageHandler(mcpServer)

	// Create transport manager
	transportManager := transport.NewTransportManager(messageHandler)

	// Register status prompt
	statusPrompt := NewStatusPrompt()
	statusHandler := NewStatusPromptHandler(transportManager)
	if err := mcpServer.RegisterPrompt(statusPrompt, statusHandler); err != nil {
		log.Fatalf("Failed to register status prompt: %v", err)
	}

	return &MultiTransportServer{
		mcpServer:        mcpServer,
		transportManager: transportManager,
		messageHandler:   messageHandler,
	}
}

func (mts *MultiTransportServer) Start(ctx context.Context) error {
	// Configure and register HTTP transport (existing server)
	// Note: This would integrate with the existing HTTP server

	// Configure and register stdio transport
	stdioConfig := transport.DefaultStdioConfig()
	stdioTransport := transport.NewStdioTransport(stdioConfig)
	if err := mts.transportManager.RegisterTransport(stdioTransport); err != nil {
		return fmt.Errorf("failed to register stdio transport: %w", err)
	}

	// Configure and register SSE transport
	sseConfig := transport.DefaultSSEConfig()
	sseConfig.Port = 8089
	sseTransport := transport.NewSSETransport(sseConfig)
	if err := mts.transportManager.RegisterTransport(sseTransport); err != nil {
		return fmt.Errorf("failed to register SSE transport: %w", err)
	}

	// Start all transports
	if err := mts.transportManager.StartAllTransports(); err != nil {
		return fmt.Errorf("failed to start transports: %w", err)
	}

	fmt.Println("Multi-Transport MCP Server started successfully!")
	fmt.Println("Available transports:")
	fmt.Println("  - stdio: Standard input/output")
	fmt.Println("  - SSE: Server-Sent Events on :8089/mcp/sse")
	fmt.Println()
	fmt.Println("Testing commands:")
	fmt.Println("  stdio: echo '{\"method\":\"server/status\",\"id\":\"1\"}' | go run multi_transport_server.go")
	fmt.Println("  SSE: Open http://localhost:8089/mcp/sse in browser")
	fmt.Println()

	// Wait for context cancellation
	<-ctx.Done()

	// Stop all transports
	return mts.transportManager.StopAllTransports()
}

func main() {
	// Check if running in stdio mode
	if len(os.Args) > 1 && os.Args[1] == "stdio" {
		runStdioMode()
		return
	}

	// Create multi-transport server
	server := NewMultiTransportServer()

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- server.Start(ctx)
	}()

	// Wait for shutdown signal or error
	select {
	case sig := <-sigChan:
		fmt.Printf("\nReceived signal %v, shutting down...\n", sig)
		cancel()
	case err := <-errChan:
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}

	fmt.Println("Server stopped.")
}

func runStdioMode() {
	fmt.Println("Running in stdio mode...")

	// Create MCP server
	mcpServer := server.NewServer("Stdio MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	// Register echo tool
	echoTool := NewEchoTool()
	echoHandler := NewEchoHandler()
	if err := mcpServer.RegisterTool(echoTool, echoHandler); err != nil {
		log.Fatalf("Failed to register echo tool: %v", err)
	}

	// Create message handler
	messageHandler := NewMCPMessageHandler(mcpServer)

	// Create stdio server
	stdioConfig := transport.DefaultStdioConfig()
	stdioServer := transport.NewStdioServer(messageHandler, stdioConfig)

	// Create context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	// Start stdio server
	if err := stdioServer.Start(ctx); err != nil {
		log.Fatalf("Stdio server error: %v", err)
	}
}
