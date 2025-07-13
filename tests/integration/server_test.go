package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// Test server initialization
func TestServerInitialization(t *testing.T) {
	// Test basic server creation
	s := server.NewServer("Test Server", "1.0.0")
	if s == nil {
		t.Fatal("Failed to create server")
	}

	// Test server with options
	s2 := server.NewServer("Test Server 2", "2.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(9999),
	)
	if s2 == nil {
		t.Fatal("Failed to create server with options")
	}

	// Test server status
	status := s2.GetStatus()
	if status.Name != "Test Server 2" {
		t.Errorf("Expected server name 'Test Server 2', got '%s'", status.Name)
	}
	if status.Version != "2.0.0" {
		t.Errorf("Expected server version '2.0.0', got '%s'", status.Version)
	}
	if !status.Capabilities.Tools {
		t.Error("Expected tools capability to be enabled")
	}
	if !status.Capabilities.Prompts {
		t.Error("Expected prompts capability to be enabled")
	}
}

// Test tool registration and management
func TestToolRegistration(t *testing.T) {
	s := server.NewServer("Tool Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	// Create test tool
	tool := mcp.NewTool("test_tool",
		mcp.WithDescription("Test tool for integration testing"),
		mcp.WithOperation("echo", "Echo operation",
			mcp.WithStringParameter("message", true, "Message to echo"),
		),
	)

	// Create test handler
	handler := &TestToolHandler{
		responses: map[string]interface{}{
			"echo": func(args map[string]interface{}) interface{} {
				return map[string]interface{}{
					"echoed": args["message"],
				}
			},
		},
	}

	// Test registration
	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register tool: %v", err)
	}

	// Test duplicate registration
	err = s.RegisterTool(tool, handler)
	if err == nil {
		t.Error("Expected error for duplicate tool registration")
	}

	// Test tool retrieval
	retrievedTool, exists := s.GetTool("test_tool")
	if !exists {
		t.Error("Failed to retrieve registered tool")
	}
	if retrievedTool.Name() != "test_tool" {
		t.Errorf("Retrieved tool has wrong name: %s", retrievedTool.Name())
	}

	// Test tools listing
	tools := s.GetTools()
	if len(tools) != 1 {
		t.Errorf("Expected 1 tool, got %d", len(tools))
	}
	if tools[0].Name != "test_tool" {
		t.Errorf("Tool list has wrong tool name: %s", tools[0].Name)
	}

	// Test tool unregistration
	err = s.UnregisterTool("test_tool")
	if err != nil {
		t.Errorf("Failed to unregister tool: %v", err)
	}

	// Verify tool is removed
	_, exists = s.GetTool("test_tool")
	if exists {
		t.Error("Tool still exists after unregistration")
	}
}

// Test prompt registration and management
func TestPromptRegistration(t *testing.T) {
	s := server.NewServer("Prompt Test Server", "1.0.0",
		server.WithPromptCapabilities(true),
	)

	// Create test prompt
	prompt := mcp.NewPrompt("test_prompt",
		mcp.WithPromptDescription("Test prompt for integration testing"),
		mcp.WithStringArgument("input", "Input text", true),
	)

	// Create test handler
	handler := &TestPromptHandler{
		response: "Processed: %s",
	}

	// Test registration
	err := s.RegisterPrompt(prompt, handler)
	if err != nil {
		t.Fatalf("Failed to register prompt: %v", err)
	}

	// Test duplicate registration
	err = s.RegisterPrompt(prompt, handler)
	if err == nil {
		t.Error("Expected error for duplicate prompt registration")
	}

	// Test prompt retrieval
	retrievedPrompt, exists := s.GetPrompt("test_prompt")
	if !exists {
		t.Error("Failed to retrieve registered prompt")
	}
	if retrievedPrompt.Name() != "test_prompt" {
		t.Errorf("Retrieved prompt has wrong name: %s", retrievedPrompt.Name())
	}

	// Test prompts listing
	prompts := s.GetPrompts()
	if len(prompts) != 1 {
		t.Errorf("Expected 1 prompt, got %d", len(prompts))
	}
	if prompts[0].Name != "test_prompt" {
		t.Errorf("Prompt list has wrong prompt name: %s", prompts[0].Name)
	}

	// Test prompt unregistration
	err = s.UnregisterPrompt("test_prompt")
	if err != nil {
		t.Errorf("Failed to unregister prompt: %v", err)
	}

	// Verify prompt is removed
	_, exists = s.GetPrompt("test_prompt")
	if exists {
		t.Error("Prompt still exists after unregistration")
	}
}

// Test resource registration and management
func TestResourceRegistration(t *testing.T) {
	s := server.NewServer("Resource Test Server", "1.0.0")

	// Create test resource
	resource := &TestResource{
		BaseResource: mcp.NewBaseResource("test_resource"),
		data:         make(map[string]string),
	}

	// Test registration
	err := s.RegisterResource(resource)
	if err != nil {
		t.Fatalf("Failed to register resource: %v", err)
	}

	// Test resource retrieval
	retrievedResource, exists := s.GetResource("test_resource")
	if !exists {
		t.Error("Failed to retrieve registered resource")
	}
	if retrievedResource.Name() != "test_resource" {
		t.Errorf("Retrieved resource has wrong name: %s", retrievedResource.Name())
	}

	// Test resource unregistration
	err = s.UnregisterResource("test_resource")
	if err != nil {
		t.Errorf("Failed to unregister resource: %v", err)
	}

	// Verify resource is removed
	_, exists = s.GetResource("test_resource")
	if exists {
		t.Error("Resource still exists after unregistration")
	}
}

// Test server lifecycle
func TestServerLifecycle(t *testing.T) {
	s := server.NewServer("Lifecycle Test Server", "1.0.0",
		server.WithHost("localhost"),
		server.WithPort(9998), // Use specific test port
	)

	// Test server start
	err := s.Start(":9998") // Use specific test port
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Test server stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = s.Stop(ctx)
	if err != nil {
		t.Errorf("Failed to stop server: %v", err)
	}
}

// Test capability enforcement
func TestCapabilityEnforcement(t *testing.T) {
	// Server with tools disabled
	s1 := server.NewServer("No Tools Server", "1.0.0",
		server.WithToolCapabilities(false),
		server.WithPromptCapabilities(true),
	)

	tool := mcp.NewTool("test_tool")
	handler := &TestToolHandler{}

	err := s1.RegisterTool(tool, handler)
	if err == nil {
		t.Error("Expected error when registering tool on server with tools disabled")
	}

	// Server with prompts disabled
	s2 := server.NewServer("No Prompts Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
	)

	prompt := mcp.NewPrompt("test_prompt")
	promptHandler := &TestPromptHandler{}

	err = s2.RegisterPrompt(prompt, promptHandler)
	if err == nil {
		t.Error("Expected error when registering prompt on server with prompts disabled")
	}
}

// Test concurrent operations
func TestConcurrentOperations(t *testing.T) {
	s := server.NewServer("Concurrent Test Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	// Register multiple tools concurrently
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			tool := mcp.NewTool(fmt.Sprintf("tool_%d", id))
			handler := &TestToolHandler{}
			err := s.RegisterTool(tool, handler)
			if err != nil {
				t.Errorf("Failed to register tool %d: %v", id, err)
			}
			done <- true
		}(i)
	}

	// Wait for all registrations to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all tools are registered
	tools := s.GetTools()
	if len(tools) != 10 {
		t.Errorf("Expected 10 tools, got %d", len(tools))
	}
}

// Test helper types
type TestToolHandler struct {
	responses map[string]interface{}
}

func (h *TestToolHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	if h.responses == nil {
		return "default response", nil
	}

	if response, exists := h.responses[operation]; exists {
		if fn, ok := response.(func(map[string]interface{}) interface{}); ok {
			return fn(args), nil
		}
		return response, nil
	}

	return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "operation not found", operation)
}

type TestPromptHandler struct {
	response string
}

func (h *TestPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	if h.response == "" {
		return "default prompt response", nil
	}

	if input, exists := args["input"]; exists {
		return fmt.Sprintf(h.response, input), nil
	}

	return h.response, nil
}

type TestResource struct {
	*mcp.BaseResource
	data map[string]string
}

func (r *TestResource) Initialize(config map[string]string) error {
	if r.IsInitialized() {
		return mcp.ErrResourceAlreadyInitialized
	}

	// Copy config to internal data
	for k, v := range config {
		r.data[k] = v
	}

	return r.BaseResource.Initialize(config)
}

func (r *TestResource) Shutdown() error {
	if !r.IsInitialized() {
		return mcp.ErrResourceNotInitialized
	}

	// Clear data
	r.data = make(map[string]string)

	return r.BaseResource.Shutdown()
}

func (r *TestResource) GetData() map[string]string {
	result := make(map[string]string)
	for k, v := range r.data {
		result[k] = v
	}
	return result
}
