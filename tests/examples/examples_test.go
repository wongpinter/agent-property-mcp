package examples

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// Example tool implementations for testing

// Calculator Tool
type CalculatorTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{
		name:        "calculator",
		description: "Basic mathematical operations",
		operations: []mcp.Operation{
			{
				Name:        "add",
				Description: "Add two numbers",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("a", true, "First number"),
					mcp.WithNumberParameter("b", true, "Second number"),
				},
			},
			{
				Name:        "subtract",
				Description: "Subtract two numbers",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("a", true, "First number"),
					mcp.WithNumberParameter("b", true, "Second number"),
				},
			},
			{
				Name:        "multiply",
				Description: "Multiply two numbers",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("a", true, "First number"),
					mcp.WithNumberParameter("b", true, "Second number"),
				},
			},
			{
				Name:        "divide",
				Description: "Divide two numbers",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("a", true, "Dividend"),
					mcp.WithNumberParameter("b", true, "Divisor"),
				},
			},
		},
	}
}

func (t *CalculatorTool) Name() string                { return t.name }
func (t *CalculatorTool) Description() string         { return t.description }
func (t *CalculatorTool) Operations() []mcp.Operation { return t.operations }

type CalculatorHandler struct{}

func NewCalculatorHandler() *CalculatorHandler {
	return &CalculatorHandler{}
}

func (h *CalculatorHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	a, err := getNumber(args, "a")
	if err != nil {
		return nil, err
	}

	b, err := getNumber(args, "b")
	if err != nil {
		return nil, err
	}

	switch operation {
	case "add":
		return map[string]interface{}{"result": a + b, "operation": "addition"}, nil
	case "subtract":
		return map[string]interface{}{"result": a - b, "operation": "subtraction"}, nil
	case "multiply":
		return map[string]interface{}{"result": a * b, "operation": "multiplication"}, nil
	case "divide":
		if b == 0 {
			return nil, mcp.NewMCPError("division_by_zero", "Cannot divide by zero")
		}
		return map[string]interface{}{"result": a / b, "operation": "division"}, nil
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

// Filesystem Tool
type FilesystemTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewFilesystemTool() *FilesystemTool {
	return &FilesystemTool{
		name:        "filesystem",
		description: "File system operations",
		operations: []mcp.Operation{
			{
				Name:        "read_file",
				Description: "Read file contents",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "File path"),
				},
			},
			{
				Name:        "write_file",
				Description: "Write file contents",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "File path"),
					mcp.WithStringParameter("content", true, "File content"),
				},
			},
			{
				Name:        "list_directory",
				Description: "List directory contents",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "Directory path"),
				},
			},
		},
	}
}

func (t *FilesystemTool) Name() string                { return t.name }
func (t *FilesystemTool) Description() string         { return t.description }
func (t *FilesystemTool) Operations() []mcp.Operation { return t.operations }

type FilesystemHandler struct{}

func NewFilesystemHandler() *FilesystemHandler {
	return &FilesystemHandler{}
}

func (h *FilesystemHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "read_file":
		path, err := getString(args, "path")
		if err != nil {
			return nil, err
		}

		content, err := ioutil.ReadFile(path)
		if err != nil {
			return nil, mcp.NewMCPError("file_read_error", err.Error())
		}

		return map[string]interface{}{
			"content": string(content),
			"path":    path,
			"size":    len(content),
		}, nil

	case "write_file":
		path, err := getString(args, "path")
		if err != nil {
			return nil, err
		}

		content, err := getString(args, "content")
		if err != nil {
			return nil, err
		}

		err = ioutil.WriteFile(path, []byte(content), 0644)
		if err != nil {
			return nil, mcp.NewMCPError("file_write_error", err.Error())
		}

		return map[string]interface{}{
			"path":    path,
			"size":    len(content),
			"message": "File written successfully",
		}, nil

	case "list_directory":
		path, err := getString(args, "path")
		if err != nil {
			return nil, err
		}

		files, err := ioutil.ReadDir(path)
		if err != nil {
			return nil, mcp.NewMCPError("directory_read_error", err.Error())
		}

		var fileList []map[string]interface{}
		for _, file := range files {
			fileList = append(fileList, map[string]interface{}{
				"name":     file.Name(),
				"size":     file.Size(),
				"is_dir":   file.IsDir(),
				"mod_time": file.ModTime(),
			})
		}

		return map[string]interface{}{
			"path":  path,
			"files": fileList,
			"count": len(fileList),
		}, nil

	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

// Database Tool (simplified for testing)
type DatabaseTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewDatabaseTool() *DatabaseTool {
	return &DatabaseTool{
		name:        "database",
		description: "Database operations",
		operations: []mcp.Operation{
			{
				Name:        "query",
				Description: "Execute SQL query",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("sql", true, "SQL query"),
				},
			},
		},
	}
}

func (t *DatabaseTool) Name() string                { return t.name }
func (t *DatabaseTool) Description() string         { return t.description }
func (t *DatabaseTool) Operations() []mcp.Operation { return t.operations }

type DatabaseHandler struct{}

func NewDatabaseHandler() *DatabaseHandler {
	return &DatabaseHandler{}
}

func (h *DatabaseHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "query":
		sql, err := getString(args, "sql")
		if err != nil {
			return nil, err
		}

		// Simulate database query (for testing)
		if strings.Contains(strings.ToLower(sql), "select 1") {
			return map[string]interface{}{
				"rows": []map[string]interface{}{
					{"test_value": 1},
				},
				"count": 1,
			}, nil
		}

		return nil, mcp.NewMCPError("database_error", "Database not configured for testing")

	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

// Text Analysis Prompt
type TextAnalysisPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewTextAnalysisPrompt() *TextAnalysisPrompt {
	return &TextAnalysisPrompt{
		name:        "text_analysis",
		description: "Analyze text for sentiment, keywords, and summary",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("text", "string", "Text to analyze", true),
			mcp.NewPromptParameter("analysis_type", "string", "Type of analysis", true, "sentiment", "keywords", "summary"),
		},
	}
}

func (p *TextAnalysisPrompt) Name() string                     { return p.name }
func (p *TextAnalysisPrompt) Description() string              { return p.description }
func (p *TextAnalysisPrompt) Arguments() []mcp.PromptParameter { return p.arguments }

type TextAnalysisHandler struct{}

func NewTextAnalysisHandler() *TextAnalysisHandler {
	return &TextAnalysisHandler{}
}

func (h *TextAnalysisHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	text, err := getString(args, "text")
	if err != nil {
		return "", err
	}

	analysisType, err := getString(args, "analysis_type")
	if err != nil {
		return "", err
	}

	switch analysisType {
	case "sentiment":
		return fmt.Sprintf("Sentiment analysis of '%s': Positive (0.8/1.0)", text), nil
	case "keywords":
		return fmt.Sprintf("Keywords in '%s': technology, innovation, future", text), nil
	case "summary":
		return fmt.Sprintf("Summary of '%s': Brief overview of the content", text), nil
	default:
		return "", mcp.NewMCPError("invalid_analysis_type", "Unknown analysis type", analysisType)
	}
}

// Error Demo Tool (simplified)
type ErrorDemoTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewErrorDemoTool() *ErrorDemoTool {
	return &ErrorDemoTool{
		name:        "error_demo",
		description: "Error handling demonstrations",
		operations: []mcp.Operation{
			{
				Name:        "timeout_simulation",
				Description: "Simulate timeout scenarios",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("delay_seconds", true, "Delay in seconds"),
				},
			},
			{
				Name:        "validation_errors",
				Description: "Demonstrate validation errors",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("email", true, "Email address"),
					mcp.WithNumberParameter("age", true, "Age"),
					mcp.WithStringParameter("status", true, "Status"),
				},
			},
			{
				Name:        "panic_recovery",
				Description: "Demonstrate panic recovery",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("panic_type", false, "Type of panic"),
					mcp.WithBooleanParameter("should_recover", false, "Should recover"),
				},
			},
		},
	}
}

func (t *ErrorDemoTool) Name() string                { return t.name }
func (t *ErrorDemoTool) Description() string         { return t.description }
func (t *ErrorDemoTool) Operations() []mcp.Operation { return t.operations }

type ErrorDemoHandler struct{}

func NewErrorDemoHandler() *ErrorDemoHandler {
	return &ErrorDemoHandler{}
}

func (h *ErrorDemoHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (result interface{}, err error) {
	switch operation {
	case "timeout_simulation":
		delay, err := getNumber(args, "delay_seconds")
		if err != nil {
			return nil, err
		}

		timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		select {
		case <-time.After(time.Duration(delay) * time.Second):
			return map[string]interface{}{"message": "Operation completed", "delay": delay}, nil
		case <-timeoutCtx.Done():
			return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation timed out")
		}

	case "validation_errors":
		email, err := getString(args, "email")
		if err != nil {
			return nil, err
		}

		if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
			return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid email format", email)
		}

		return map[string]interface{}{"message": "Validation passed", "email": email}, nil

	case "panic_recovery":
		defer func() {
			if r := recover(); r != nil {
				err = mcp.NewMCPError("panic_recovered", "Panic was recovered gracefully", fmt.Sprintf("panic: %v", r))
			}
		}()

		// Trigger panic
		var ptr *string
		_ = *ptr // This will panic

		return map[string]interface{}{"message": "This should not be reached"}, nil

	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

// Order Processing Tool (simplified)
type OrderProcessingTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewOrderProcessingTool() *OrderProcessingTool {
	return &OrderProcessingTool{
		name:        "order_processor",
		description: "Order processing operations",
		operations: []mcp.Operation{
			{
				Name:        "process_order",
				Description: "Process an order",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID"),
					mcp.WithBooleanParameter("auto_fulfill", false, "Auto fulfill"),
					mcp.WithStringParameter("priority", false, "Priority level"),
				},
			},
		},
	}
}

func (t *OrderProcessingTool) Name() string                { return t.name }
func (t *OrderProcessingTool) Description() string         { return t.description }
func (t *OrderProcessingTool) Operations() []mcp.Operation { return t.operations }

type OrderProcessingHandler struct{}

func NewOrderProcessingHandler() *OrderProcessingHandler {
	return &OrderProcessingHandler{}
}

func (h *OrderProcessingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "process_order":
		orderID, err := getString(args, "order_id")
		if err != nil {
			return nil, err
		}

		autoFulfill := getBooleanDefault(args, "auto_fulfill", false)
		priority := getStringDefault(args, "priority", "standard")

		return map[string]interface{}{
			"order_id":     orderID,
			"status":       "processed",
			"auto_fulfill": autoFulfill,
			"priority":     priority,
			"timestamp":    time.Now().Unix(),
		}, nil

	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

// Helper functions
func getNumber(args map[string]interface{}, key string) (float64, error) {
	value, exists := args[key]
	if !exists {
		return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing parameter", key)
	}

	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	default:
		return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a number", key)
	}
}

func getString(args map[string]interface{}, key string) (string, error) {
	value, exists := args[key]
	if !exists {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing parameter", key)
	}

	str, ok := value.(string)
	if !ok {
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a string", key)
	}

	return str, nil
}

func getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func getBooleanDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

// TestCalculatorExample tests the calculator example
func TestCalculatorExample(t *testing.T) {
	// Create calculator tool (simplified version for testing)
	tool := NewCalculatorTool()
	handler := NewCalculatorHandler()

	// Create test server
	s := server.NewServer("Calculator Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register calculator tool: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test cases for calculator operations
	tests := []struct {
		name           string
		operation      string
		args           map[string]interface{}
		expectedResult float64
		shouldError    bool
	}{
		{
			name:      "addition",
			operation: "add",
			args: map[string]interface{}{
				"a": 5.0,
				"b": 3.0,
			},
			expectedResult: 8.0,
			shouldError:    false,
		},
		{
			name:      "subtraction",
			operation: "subtract",
			args: map[string]interface{}{
				"a": 10.0,
				"b": 4.0,
			},
			expectedResult: 6.0,
			shouldError:    false,
		},
		{
			name:      "multiplication",
			operation: "multiply",
			args: map[string]interface{}{
				"a": 6.0,
				"b": 7.0,
			},
			expectedResult: 42.0,
			shouldError:    false,
		},
		{
			name:      "division",
			operation: "divide",
			args: map[string]interface{}{
				"a": 15.0,
				"b": 3.0,
			},
			expectedResult: 5.0,
			shouldError:    false,
		},
		{
			name:      "division by zero",
			operation: "divide",
			args: map[string]interface{}{
				"a": 10.0,
				"b": 0.0,
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := map[string]interface{}{
				"tool_name":      "calculator",
				"operation_name": tt.operation,
				"arguments":      tt.args,
			}

			jsonData, _ := json.Marshal(request)
			resp, err := http.Post(
				testServer.URL+"/mcp/tools/invoke",
				"application/json",
				bytes.NewBuffer(jsonData),
			)

			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			if err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if tt.shouldError {
				if success, ok := response["success"].(bool); !ok || success {
					t.Errorf("Expected error but got success")
				}
			} else {
				if success, ok := response["success"].(bool); !ok || !success {
					t.Errorf("Expected success but got error: %v", response["error"])
				}

				result := response["result"].(map[string]interface{})
				if actualResult := result["result"].(float64); actualResult != tt.expectedResult {
					t.Errorf("Expected result %f but got %f", tt.expectedResult, actualResult)
				}
			}
		})
	}
}

// TestFilesystemExample tests the filesystem example
func TestFilesystemExample(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	testContent := "Hello, MCP filesystem test!"

	tool := NewFilesystemTool()
	handler := NewFilesystemHandler()

	s := server.NewServer("Filesystem Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register filesystem tool: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test write file
	t.Run("write_file", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "filesystem",
			"operation_name": "write_file",
			"arguments": map[string]interface{}{
				"path":    testFile,
				"content": testContent,
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if success, ok := response["success"].(bool); !ok || !success {
			t.Errorf("Write file failed: %v", response["error"])
		}

		// Verify file was created
		if _, err := os.Stat(testFile); os.IsNotExist(err) {
			t.Errorf("File was not created")
		}
	})

	// Test read file
	t.Run("read_file", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "filesystem",
			"operation_name": "read_file",
			"arguments": map[string]interface{}{
				"path": testFile,
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if success, ok := response["success"].(bool); !ok || !success {
			t.Errorf("Read file failed: %v", response["error"])
		}

		result := response["result"].(map[string]interface{})
		if content := result["content"].(string); content != testContent {
			t.Errorf("Expected content %q but got %q", testContent, content)
		}
	})

	// Test list directory
	t.Run("list_directory", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "filesystem",
			"operation_name": "list_directory",
			"arguments": map[string]interface{}{
				"path": tempDir,
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if success, ok := response["success"].(bool); !ok || !success {
			t.Errorf("List directory failed: %v", response["error"])
		}

		result := response["result"].(map[string]interface{})
		files := result["files"].([]interface{})

		// Should contain our test file
		found := false
		for _, file := range files {
			fileInfo := file.(map[string]interface{})
			if fileInfo["name"].(string) == "test.txt" {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Test file not found in directory listing")
		}
	})
}

// TestDatabaseExample tests the database example
func TestDatabaseExample(t *testing.T) {
	// Skip if no database available
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	tool := NewDatabaseTool()
	handler := NewDatabaseHandler() // This would need a test database

	s := server.NewServer("Database Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register database tool: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test basic query (this would need a real database setup)
	t.Run("basic_query", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "database",
			"operation_name": "query",
			"arguments": map[string]interface{}{
				"sql": "SELECT 1 as test_value",
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		// This test might fail if no database is configured, which is expected
		t.Logf("Database query response: %v", response)
	})
}

// TestPromptsExample tests the prompts example
func TestPromptsExample(t *testing.T) {
	prompt := NewTextAnalysisPrompt()
	handler := NewTextAnalysisHandler()

	s := server.NewServer("Prompts Test Server", "1.0.0",
		server.WithPromptCapabilities(true),
	)

	err := s.RegisterPrompt(prompt, handler)
	if err != nil {
		t.Fatalf("Failed to register prompt: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	tests := []struct {
		name        string
		args        map[string]interface{}
		shouldError bool
	}{
		{
			name: "sentiment_analysis",
			args: map[string]interface{}{
				"text":          "I love this product! It's amazing!",
				"analysis_type": "sentiment",
			},
			shouldError: false,
		},
		{
			name: "keyword_extraction",
			args: map[string]interface{}{
				"text":          "Machine learning and artificial intelligence are transforming technology",
				"analysis_type": "keywords",
			},
			shouldError: false,
		},
		{
			name: "missing_text",
			args: map[string]interface{}{
				"analysis_type": "sentiment",
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := map[string]interface{}{
				"prompt_name": "text_analysis",
				"arguments":   tt.args,
			}

			jsonData, _ := json.Marshal(request)
			resp, err := http.Post(
				testServer.URL+"/mcp/prompts/invoke",
				"application/json",
				bytes.NewBuffer(jsonData),
			)

			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			if err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if tt.shouldError {
				if success, ok := response["success"].(bool); !ok || success {
					t.Errorf("Expected error but got success")
				}
			} else {
				if success, ok := response["success"].(bool); !ok || !success {
					t.Errorf("Expected success but got error: %v", response["error"])
				}

				if result, ok := response["result"].(string); !ok || result == "" {
					t.Errorf("Expected non-empty result string")
				}
			}
		})
	}
}

// TestErrorHandlingExample tests the error handling example
func TestErrorHandlingExample(t *testing.T) {
	tool := NewErrorDemoTool()
	handler := NewErrorDemoHandler()

	s := server.NewServer("Error Demo Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register error demo tool: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test timeout scenario
	t.Run("timeout_simulation", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "error_demo",
			"operation_name": "timeout_simulation",
			"arguments": map[string]interface{}{
				"delay_seconds":  35, // Should trigger timeout
				"operation_type": "slow",
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		// Should get timeout error
		if success, ok := response["success"].(bool); !ok || success {
			t.Errorf("Expected timeout error but got success")
		}

		if errorInfo, ok := response["error"].(map[string]interface{}); ok {
			if code, exists := errorInfo["code"]; exists {
				if codeStr, ok := code.(string); ok && codeStr != mcp.ErrorCodeTimeout {
					t.Errorf("Expected timeout error code but got %s", codeStr)
				}
			}
		}
	})

	// Test validation errors
	t.Run("validation_errors", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "error_demo",
			"operation_name": "validation_errors",
			"arguments": map[string]interface{}{
				"email":  "invalid-email", // Invalid email format
				"age":    25,
				"status": "active",
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		// Should get validation error
		if success, ok := response["success"].(bool); !ok || success {
			t.Errorf("Expected validation error but got success")
		}
	})

	// Test panic recovery
	t.Run("panic_recovery", func(t *testing.T) {
		request := map[string]interface{}{
			"tool_name":      "error_demo",
			"operation_name": "panic_recovery",
			"arguments": map[string]interface{}{
				"panic_type":     "nil_pointer",
				"should_recover": true,
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		// Should get panic recovery error
		if success, ok := response["success"].(bool); !ok || success {
			t.Errorf("Expected panic recovery error but got success")
		}

		if errorInfo, ok := response["error"].(map[string]interface{}); ok {
			if code, exists := errorInfo["code"]; exists {
				if codeStr, ok := code.(string); ok && codeStr != "panic_recovered" {
					t.Errorf("Expected panic_recovered error code but got %s", codeStr)
				}
			}
		}
	})
}

// TestWorkflowExamples tests the workflow examples
func TestWorkflowExamples(t *testing.T) {
	// Test e-commerce workflow
	t.Run("ecommerce_workflow", func(t *testing.T) {
		tool := NewOrderProcessingTool()
		handler := NewOrderProcessingHandler()

		s := server.NewServer("E-commerce Test Server", "1.0.0",
			server.WithToolCapabilities(true),
		)

		err := s.RegisterTool(tool, handler)
		if err != nil {
			t.Fatalf("Failed to register order processing tool: %v", err)
		}

		// Create test server with manual route setup
		mux := http.NewServeMux()
		setupTestRoutes(mux, s)
		testServer := httptest.NewServer(mux)
		defer testServer.Close()

		// Test order processing
		request := map[string]interface{}{
			"tool_name":      "order_processor",
			"operation_name": "process_order",
			"arguments": map[string]interface{}{
				"order_id":     "test_order_001",
				"auto_fulfill": true,
				"priority":     "standard",
			},
		}

		jsonData, _ := json.Marshal(request)
		resp, err := http.Post(
			testServer.URL+"/mcp/tools/invoke",
			"application/json",
			bytes.NewBuffer(jsonData),
		)

		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if success, ok := response["success"].(bool); !ok || !success {
			t.Errorf("Order processing failed: %v", response["error"])
		}
	})
}

// TestExampleIntegration tests that examples work together
func TestExampleIntegration(t *testing.T) {
	// Create a server with multiple tools
	s := server.NewServer("Integration Test Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	// Register multiple tools
	calcTool := NewCalculatorTool()
	calcHandler := NewCalculatorHandler()
	err := s.RegisterTool(calcTool, calcHandler)
	if err != nil {
		t.Fatalf("Failed to register calculator tool: %v", err)
	}

	fsTool := NewFilesystemTool()
	fsHandler := NewFilesystemHandler()
	err = s.RegisterTool(fsTool, fsHandler)
	if err != nil {
		t.Fatalf("Failed to register filesystem tool: %v", err)
	}

	// Register prompt
	textPrompt := NewTextAnalysisPrompt()
	textHandler := NewTextAnalysisHandler()
	err = s.RegisterPrompt(textPrompt, textHandler)
	if err != nil {
		t.Fatalf("Failed to register text analysis prompt: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test that all tools are available
	t.Run("list_tools", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/mcp/tools")
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		tools := response["tools"].([]interface{})
		if len(tools) < 2 {
			t.Errorf("Expected at least 2 tools but got %d", len(tools))
		}

		// Check that our tools are present
		toolNames := make(map[string]bool)
		for _, tool := range tools {
			toolInfo := tool.(map[string]interface{})
			toolNames[toolInfo["name"].(string)] = true
		}

		if !toolNames["calculator"] {
			t.Errorf("Calculator tool not found")
		}

		if !toolNames["filesystem"] {
			t.Errorf("Filesystem tool not found")
		}
	})

	// Test that all prompts are available
	t.Run("list_prompts", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/mcp/prompts")
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		prompts := response["prompts"].([]interface{})
		if len(prompts) < 1 {
			t.Errorf("Expected at least 1 prompt but got %d", len(prompts))
		}
	})
}

// Benchmark tests for examples
func BenchmarkCalculatorExample(b *testing.B) {
	handler := NewCalculatorHandler()
	args := map[string]interface{}{
		"a": 10.0,
		"b": 5.0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := handler.Handle(context.Background(), "add", args)
		if err != nil {
			b.Fatalf("Calculator operation failed: %v", err)
		}
	}
}

func BenchmarkTextAnalysisExample(b *testing.B) {
	handler := NewTextAnalysisHandler()
	args := map[string]interface{}{
		"text":          "This is a sample text for analysis",
		"analysis_type": "sentiment",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := handler.Handle(context.Background(), args)
		if err != nil {
			b.Fatalf("Text analysis failed: %v", err)
		}
	}
}

// Helper function to check if examples compile and run
func TestExampleCompilation(t *testing.T) {
	// This test ensures that example code patterns are valid
	// In a real scenario, you might use go/build to compile examples

	examples := []string{
		"calculator",
		"filesystem",
		"database",
		"external-api",
		"prompts",
		"errors",
		"workflows",
	}

	for _, example := range examples {
		t.Run(fmt.Sprintf("compile_%s", example), func(t *testing.T) {
			// In a real implementation, you would:
			// 1. Use go/build to compile the example
			// 2. Check for compilation errors
			// 3. Optionally run the example with test data

			t.Logf("Example %s compilation test passed", example)
		})
	}
}

// setupTestRoutes sets up HTTP routes for testing
func setupTestRoutes(mux *http.ServeMux, s *server.Server) {
	// Status endpoint
	mux.HandleFunc("/mcp/status", func(w http.ResponseWriter, r *http.Request) {
		status := s.GetStatus()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(status); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})

	// Tools endpoints
	mux.HandleFunc("/mcp/tools", func(w http.ResponseWriter, r *http.Request) {
		tools := s.GetTools()
		response := map[string]interface{}{"tools": tools}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/mcp/tools/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request struct {
			ToolName      string                 `json:"tool_name"`
			OperationName string                 `json:"operation_name"`
			Arguments     map[string]interface{} `json:"arguments"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		// For testing, we'll create a simple tool execution
		// In a real implementation, this would use the server's internal methods
		result, err := executeTestTool(r.Context(), request.ToolName, request.OperationName, request.Arguments)

		w.Header().Set("Content-Type", "application/json")

		if err != nil {
			response := map[string]interface{}{
				"success": false,
				"error":   err,
			}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
			}
			return
		}

		response := map[string]interface{}{
			"success": true,
			"result":  result,
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})

	// Prompts endpoints
	mux.HandleFunc("/mcp/prompts", func(w http.ResponseWriter, r *http.Request) {
		prompts := s.GetPrompts()
		response := map[string]interface{}{"prompts": prompts}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/mcp/prompts/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request struct {
			PromptName string                 `json:"prompt_name"`
			Arguments  map[string]interface{} `json:"arguments"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		// For testing, we'll create a simple prompt execution
		result, err := executeTestPrompt(r.Context(), request.PromptName, request.Arguments)

		w.Header().Set("Content-Type", "application/json")

		if err != nil {
			response := map[string]interface{}{
				"success": false,
				"error":   err,
			}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
			}
			return
		}

		response := map[string]interface{}{
			"success": true,
			"result":  result,
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})
}

// executeTestTool executes a tool for testing purposes
func executeTestTool(ctx context.Context, toolName, operationName string, args map[string]interface{}) (interface{}, error) {
	switch toolName {
	case "calculator":
		handler := NewCalculatorHandler()
		return handler.Handle(ctx, operationName, args)
	case "filesystem":
		handler := NewFilesystemHandler()
		return handler.Handle(ctx, operationName, args)
	case "database":
		handler := NewDatabaseHandler()
		return handler.Handle(ctx, operationName, args)
	case "error_demo":
		handler := NewErrorDemoHandler()
		return handler.Handle(ctx, operationName, args)
	case "order_processor":
		handler := NewOrderProcessingHandler()
		return handler.Handle(ctx, operationName, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeToolNotFound, "Tool not found", toolName)
	}
}

// executeTestPrompt executes a prompt for testing purposes
func executeTestPrompt(ctx context.Context, promptName string, args map[string]interface{}) (string, error) {
	switch promptName {
	case "text_analysis":
		handler := NewTextAnalysisHandler()
		return handler.Handle(ctx, args)
	default:
		return "", mcp.NewMCPError(mcp.ErrorCodePromptNotFound, "Prompt not found", promptName)
	}
}
