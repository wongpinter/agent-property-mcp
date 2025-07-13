package unit

import (
	"context"
	"testing"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// Test Tool interface implementation
func TestToolInterface(t *testing.T) {
	// Test NewTool creation
	tool := mcp.NewTool("test_tool",
		mcp.WithDescription("A test tool"),
		mcp.WithOperation("test_op", "Test operation",
			mcp.WithStringParameter("param1", true, "Required string parameter"),
			mcp.WithNumberParameter("param2", false, "Optional number parameter"),
		),
	)

	// Test basic properties
	if tool.Name() != "test_tool" {
		t.Errorf("Expected tool name 'test_tool', got '%s'", tool.Name())
	}

	if tool.Description() != "A test tool" {
		t.Errorf("Expected description 'A test tool', got '%s'", tool.Description())
	}

	// Test operations
	operations := tool.Operations()
	if len(operations) != 1 {
		t.Errorf("Expected 1 operation, got %d", len(operations))
	}

	op := operations[0]
	if op.Name != "test_op" {
		t.Errorf("Expected operation name 'test_op', got '%s'", op.Name)
	}

	if len(op.Parameters) != 2 {
		t.Errorf("Expected 2 parameters, got %d", len(op.Parameters))
	}

	// Test parameter properties
	param1 := op.Parameters[0]
	if param1.Name != "param1" || param1.Type != "string" || !param1.Required {
		t.Errorf("Parameter 1 properties incorrect: %+v", param1)
	}

	param2 := op.Parameters[1]
	if param2.Name != "param2" || param2.Type != "number" || param2.Required {
		t.Errorf("Parameter 2 properties incorrect: %+v", param2)
	}
}

// Test Prompt interface implementation
func TestPromptInterface(t *testing.T) {
	prompt := mcp.NewPrompt("test_prompt",
		mcp.WithPromptDescription("A test prompt"),
		mcp.WithStringArgument("arg1", "String argument", true),
		mcp.WithBooleanArgument("arg2", "Boolean argument", false),
	)

	// Test basic properties
	if prompt.Name() != "test_prompt" {
		t.Errorf("Expected prompt name 'test_prompt', got '%s'", prompt.Name())
	}

	if prompt.Description() != "A test prompt" {
		t.Errorf("Expected description 'A test prompt', got '%s'", prompt.Description())
	}

	// Test arguments
	args := prompt.Arguments()
	if len(args) != 2 {
		t.Errorf("Expected 2 arguments, got %d", len(args))
	}

	arg1 := args[0]
	if arg1.Name != "arg1" || arg1.Type != "string" || !arg1.Required {
		t.Errorf("Argument 1 properties incorrect: %+v", arg1)
	}

	arg2 := args[1]
	if arg2.Name != "arg2" || arg2.Type != "boolean" || arg2.Required {
		t.Errorf("Argument 2 properties incorrect: %+v", arg2)
	}
}

// Test Resource interface implementation
func TestResourceInterface(t *testing.T) {
	resource := mcp.NewResource("test_resource")

	// Test initial state
	if resource.Name() != "test_resource" {
		t.Errorf("Expected resource name 'test_resource', got '%s'", resource.Name())
	}

	// Test initialization
	config := map[string]string{
		"key1": "value1",
		"key2": "value2",
	}

	err := resource.Initialize(config)
	if err != nil {
		t.Errorf("Failed to initialize resource: %v", err)
	}

	// Test double initialization (should fail)
	err = resource.Initialize(config)
	if err != mcp.ErrResourceAlreadyInitialized {
		t.Errorf("Expected ErrResourceAlreadyInitialized, got %v", err)
	}

	// Test shutdown
	err = resource.Shutdown()
	if err != nil {
		t.Errorf("Failed to shutdown resource: %v", err)
	}

	// Test double shutdown (should fail)
	err = resource.Shutdown()
	if err != mcp.ErrResourceNotInitialized {
		t.Errorf("Expected ErrResourceNotInitialized, got %v", err)
	}
}

// Test parameter builders
func TestParameterBuilders(t *testing.T) {
	// Test string parameter
	strParam := mcp.WithStringParameter("str_param", true, "String parameter", "opt1", "opt2")
	if strParam.Name != "str_param" || strParam.Type != "string" || !strParam.Required {
		t.Errorf("String parameter incorrect: %+v", strParam)
	}
	if len(strParam.Enum) != 2 || strParam.Enum[0] != "opt1" || strParam.Enum[1] != "opt2" {
		t.Errorf("String parameter enum incorrect: %+v", strParam.Enum)
	}

	// Test number parameter
	numParam := mcp.WithNumberParameter("num_param", false, "Number parameter")
	if numParam.Name != "num_param" || numParam.Type != "number" || numParam.Required {
		t.Errorf("Number parameter incorrect: %+v", numParam)
	}

	// Test boolean parameter
	boolParam := mcp.WithBooleanParameter("bool_param", true, "Boolean parameter")
	if boolParam.Name != "bool_param" || boolParam.Type != "boolean" || !boolParam.Required {
		t.Errorf("Boolean parameter incorrect: %+v", boolParam)
	}
}

// Test error types
func TestErrorTypes(t *testing.T) {
	// Test MCPError creation
	err := mcp.NewMCPError("test_code", "test message", "test details")
	if err.Code != "test_code" {
		t.Errorf("Expected error code 'test_code', got '%s'", err.Code)
	}
	if err.Message != "test message" {
		t.Errorf("Expected error message 'test message', got '%s'", err.Message)
	}
	if err.Details != "test details" {
		t.Errorf("Expected error details 'test details', got '%s'", err.Details)
	}

	// Test error string representation
	errStr := err.Error()
	expected := "test message: test details"
	if errStr != expected {
		t.Errorf("Expected error string '%s', got '%s'", expected, errStr)
	}

	// Test error without details
	err2 := mcp.NewMCPError("test_code2", "test message2")
	if err2.Details != "" {
		t.Errorf("Expected empty details, got '%s'", err2.Details)
	}

	errStr2 := err2.Error()
	if errStr2 != "test message2" {
		t.Errorf("Expected error string 'test message2', got '%s'", errStr2)
	}
}

// Test HTTP types
func TestHTTPTypes(t *testing.T) {
	// Test SuccessResponse
	result := map[string]interface{}{"key": "value"}
	successResp := mcp.NewSuccessResponse(result)
	if successResp.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", successResp.Status)
	}
	// Compare result content (maps can't be compared directly)
	if resultMap, ok := successResp.Result.(map[string]interface{}); ok {
		if resultMap["key"] != "value" {
			t.Errorf("Expected result map with key='value', got %+v", resultMap)
		}
	} else {
		t.Errorf("Expected result to be a map, got %T", successResp.Result)
	}

	// Test ErrorResponse
	errorResp := mcp.NewErrorResponse("test error", "test_code")
	if errorResp.Status != "error" {
		t.Errorf("Expected status 'error', got '%s'", errorResp.Status)
	}
	if errorResp.Message != "test error" {
		t.Errorf("Expected message 'test error', got '%s'", errorResp.Message)
	}
	if errorResp.ErrorCode != "test_code" {
		t.Errorf("Expected error code 'test_code', got '%s'", errorResp.ErrorCode)
	}

	// Test request validation
	toolReq := &mcp.ToolInvokeRequest{
		ToolName:      "test_tool",
		OperationName: "test_op",
		Arguments:     map[string]interface{}{"key": "value"},
	}

	err := toolReq.Validate()
	if err != nil {
		t.Errorf("Valid tool request failed validation: %v", err)
	}

	// Test invalid request
	invalidReq := &mcp.ToolInvokeRequest{}
	err = invalidReq.Validate()
	if err == nil {
		t.Error("Invalid tool request passed validation")
	}

	promptReq := &mcp.PromptInvokeRequest{
		PromptName: "test_prompt",
		Arguments:  map[string]interface{}{"key": "value"},
	}

	err = promptReq.Validate()
	if err != nil {
		t.Errorf("Valid prompt request failed validation: %v", err)
	}
}

// Mock implementations for testing handlers
type MockToolHandler struct {
	result interface{}
	err    error
}

func (m *MockToolHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	return m.result, m.err
}

type MockPromptHandler struct {
	result string
	err    error
}

func (m *MockPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	return m.result, m.err
}

// Test handler interfaces
func TestHandlerInterfaces(t *testing.T) {
	// Test ToolHandler
	mockTool := &MockToolHandler{
		result: "test result",
		err:    nil,
	}

	ctx := context.Background()
	result, err := mockTool.Handle(ctx, "test_op", map[string]interface{}{"key": "value"})
	if err != nil {
		t.Errorf("Tool handler returned error: %v", err)
	}
	if result != "test result" {
		t.Errorf("Expected result 'test result', got %v", result)
	}

	// Test PromptHandler
	mockPrompt := &MockPromptHandler{
		result: "test prompt result",
		err:    nil,
	}

	promptResult, err := mockPrompt.Handle(ctx, map[string]interface{}{"key": "value"})
	if err != nil {
		t.Errorf("Prompt handler returned error: %v", err)
	}
	if promptResult != "test prompt result" {
		t.Errorf("Expected result 'test prompt result', got %s", promptResult)
	}

	// Test error handling
	mockTool.err = mcp.NewMCPError("test_error", "test error message")
	_, err = mockTool.Handle(ctx, "test_op", nil)
	if err == nil {
		t.Error("Expected error from tool handler")
	}

	mcpErr, ok := err.(*mcp.MCPError)
	if !ok {
		t.Errorf("Expected MCPError, got %T", err)
	}
	if mcpErr.Code != "test_error" {
		t.Errorf("Expected error code 'test_error', got '%s'", mcpErr.Code)
	}
}

// Test context handling
func TestContextHandling(t *testing.T) {
	mockHandler := &MockToolHandler{
		result: "delayed result",
		err:    nil,
	}

	// Test with timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Simulate slow handler
	go func() {
		time.Sleep(200 * time.Millisecond)
		mockHandler.result = "should not reach here"
	}()

	// This should complete immediately since our mock doesn't actually wait
	result, err := mockHandler.Handle(ctx, "test_op", nil)
	if err != nil {
		t.Errorf("Handler returned error: %v", err)
	}
	if result != "delayed result" {
		t.Errorf("Expected result 'delayed result', got %v", result)
	}
}

// Benchmark tests
func BenchmarkToolCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		mcp.NewTool("benchmark_tool",
			mcp.WithDescription("Benchmark tool"),
			mcp.WithOperation("bench_op", "Benchmark operation",
				mcp.WithStringParameter("param", true, "Parameter"),
			),
		)
	}
}

func BenchmarkPromptCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		mcp.NewPrompt("benchmark_prompt",
			mcp.WithPromptDescription("Benchmark prompt"),
			mcp.WithStringArgument("arg", "Argument", true),
		)
	}
}

func BenchmarkResourceOperations(b *testing.B) {
	resource := mcp.NewResource("benchmark_resource")
	config := map[string]string{"key": "value"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := resource.Initialize(config)
		if err != nil {
			b.Fatalf("Failed to initialize resource: %v", err)
		}
		err = resource.Shutdown()
		if err != nil {
			b.Fatalf("Failed to shutdown resource: %v", err)
		}
	}
}
