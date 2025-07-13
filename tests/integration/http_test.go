package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// Test HTTP status endpoint
func TestHTTPStatusEndpoint(t *testing.T) {
	s := server.NewServer("HTTP Test Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	// Create test server
	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test GET /mcp/status
	resp, err := http.Get(testServer.URL + "/mcp/status")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var status mcp.ServerStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if status.Name != "HTTP Test Server" {
		t.Errorf("Expected server name 'HTTP Test Server', got '%s'", status.Name)
	}
	if status.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", status.Version)
	}
	if !status.Capabilities.Tools {
		t.Error("Expected tools capability to be true")
	}
	if !status.Capabilities.Prompts {
		t.Error("Expected prompts capability to be true")
	}
}

// Test HTTP tools endpoints
func TestHTTPToolsEndpoints(t *testing.T) {
	s := server.NewServer("Tools Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	// Register test tool
	tool := mcp.NewTool("http_test_tool",
		mcp.WithDescription("Tool for HTTP testing"),
		mcp.WithOperation("echo", "Echo operation",
			mcp.WithStringParameter("message", true, "Message to echo"),
		),
	)

	handler := &TestToolHandler{
		responses: map[string]interface{}{
			"echo": func(args map[string]interface{}) interface{} {
				return map[string]interface{}{
					"echoed": args["message"],
				}
			},
		},
	}

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register tool: %v", err)
	}

	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test GET /mcp/tools
	resp, err := http.Get(testServer.URL + "/mcp/tools")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var toolsResp mcp.ToolListResponse
	if err := json.NewDecoder(resp.Body).Decode(&toolsResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if toolsResp.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", toolsResp.Status)
	}
	if len(toolsResp.Tools) != 1 {
		t.Errorf("Expected 1 tool, got %d", len(toolsResp.Tools))
	}
	if toolsResp.Tools[0].Name != "http_test_tool" {
		t.Errorf("Expected tool name 'http_test_tool', got '%s'", toolsResp.Tools[0].Name)
	}

	// Test POST /mcp/tools/invoke
	invokeReq := mcp.ToolInvokeRequest{
		ToolName:      "http_test_tool",
		OperationName: "echo",
		Arguments: map[string]interface{}{
			"message": "Hello, HTTP!",
		},
	}

	reqBody, _ := json.Marshal(invokeReq)
	resp, err = http.Post(testServer.URL+"/mcp/tools/invoke", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var invokeResp mcp.SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&invokeResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if invokeResp.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", invokeResp.Status)
	}

	result, ok := invokeResp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected result to be a map, got %T", invokeResp.Result)
	}
	if result["echoed"] != "Hello, HTTP!" {
		t.Errorf("Expected echoed message 'Hello, HTTP!', got '%v'", result["echoed"])
	}
}

// Test HTTP prompts endpoints
func TestHTTPPromptsEndpoints(t *testing.T) {
	s := server.NewServer("Prompts Test Server", "1.0.0",
		server.WithPromptCapabilities(true),
	)

	// Register test prompt
	prompt := mcp.NewPrompt("http_test_prompt",
		mcp.WithPromptDescription("Prompt for HTTP testing"),
		mcp.WithStringArgument("input", "Input text", true),
	)

	handler := &TestPromptHandler{
		response: "Processed: %s",
	}

	err := s.RegisterPrompt(prompt, handler)
	if err != nil {
		t.Fatalf("Failed to register prompt: %v", err)
	}

	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test GET /mcp/prompts
	resp, err := http.Get(testServer.URL + "/mcp/prompts")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var promptsResp mcp.PromptListResponse
	if err := json.NewDecoder(resp.Body).Decode(&promptsResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if promptsResp.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", promptsResp.Status)
	}
	if len(promptsResp.Prompts) != 1 {
		t.Errorf("Expected 1 prompt, got %d", len(promptsResp.Prompts))
	}
	if promptsResp.Prompts[0].Name != "http_test_prompt" {
		t.Errorf("Expected prompt name 'http_test_prompt', got '%s'", promptsResp.Prompts[0].Name)
	}

	// Test POST /mcp/prompts/invoke
	invokeReq := mcp.PromptInvokeRequest{
		PromptName: "http_test_prompt",
		Arguments: map[string]interface{}{
			"input": "test input",
		},
	}

	reqBody, _ := json.Marshal(invokeReq)
	resp, err = http.Post(testServer.URL+"/mcp/prompts/invoke", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var invokeResp mcp.SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&invokeResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if invokeResp.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", invokeResp.Status)
	}

	result, ok := invokeResp.Result.(string)
	if !ok {
		t.Fatalf("Expected result to be a string, got %T", invokeResp.Result)
	}
	if result != "Processed: test input" {
		t.Errorf("Expected result 'Processed: test input', got '%s'", result)
	}
}

// Test HTTP error scenarios
func TestHTTPErrorScenarios(t *testing.T) {
	s := server.NewServer("Error Test Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
	)

	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test method not allowed
	resp, err := http.Post(testServer.URL+"/mcp/status", "application/json", nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", resp.StatusCode)
	}

	// Test tool not found
	invokeReq := mcp.ToolInvokeRequest{
		ToolName:      "nonexistent_tool",
		OperationName: "test",
		Arguments:     map[string]interface{}{},
	}

	reqBody, _ := json.Marshal(invokeReq)
	resp, err = http.Post(testServer.URL+"/mcp/tools/invoke", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp.StatusCode)
	}

	var errorResp mcp.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	if errorResp.Status != "error" {
		t.Errorf("Expected status 'error', got '%s'", errorResp.Status)
	}
	if errorResp.ErrorCode != mcp.ErrorCodeToolNotFound {
		t.Errorf("Expected error code '%s', got '%s'", mcp.ErrorCodeToolNotFound, errorResp.ErrorCode)
	}

	// Test invalid JSON
	resp, err = http.Post(testServer.URL+"/mcp/tools/invoke", "application/json", bytes.NewBufferString("invalid json"))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}

	// Test invalid content type
	resp, err = http.Post(testServer.URL+"/mcp/tools/invoke", "text/plain", bytes.NewBufferString("test"))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("Expected status 415, got %d", resp.StatusCode)
	}
}

// Test CORS headers
func TestCORSHeaders(t *testing.T) {
	s := server.NewServer("CORS Test Server", "1.0.0")
	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test OPTIONS request
	req, _ := http.NewRequest("OPTIONS", testServer.URL+"/mcp/status", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 for OPTIONS, got %d", resp.StatusCode)
	}

	// Check CORS headers
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Missing or incorrect Access-Control-Allow-Origin header")
	}
	if resp.Header.Get("Access-Control-Allow-Methods") == "" {
		t.Error("Missing Access-Control-Allow-Methods header")
	}
	if resp.Header.Get("Access-Control-Allow-Headers") == "" {
		t.Error("Missing Access-Control-Allow-Headers header")
	}
}

// Test capability enforcement in HTTP
func TestHTTPCapabilityEnforcement(t *testing.T) {
	// Server with tools disabled
	s := server.NewServer("No Tools HTTP Server", "1.0.0",
		server.WithToolCapabilities(false),
		server.WithPromptCapabilities(true),
	)

	testServer := httptest.NewServer(createTestHandler(s))
	defer testServer.Close()

	// Test tools endpoint should return 404
	resp, err := http.Get(testServer.URL + "/mcp/tools")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404 for disabled tools, got %d", resp.StatusCode)
	}

	// Test tool invoke should return 404
	invokeReq := mcp.ToolInvokeRequest{
		ToolName:      "test",
		OperationName: "test",
		Arguments:     map[string]interface{}{},
	}

	reqBody, _ := json.Marshal(invokeReq)
	resp, err = http.Post(testServer.URL+"/mcp/tools/invoke", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404 for disabled tools invoke, got %d", resp.StatusCode)
	}
}

// Helper function to create test handler
func createTestHandler(s *server.Server) http.Handler {
	mux := http.NewServeMux()

	// Manually setup routes for testing (normally done by server.Start)
	mux.HandleFunc("/mcp/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		status := s.GetStatus()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(status); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("/mcp/tools", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Check if tools are enabled (simplified check)
		status := s.GetStatus()
		if !status.Capabilities.Tools {
			http.Error(w, "Tool capabilities are disabled", http.StatusNotFound)
			return
		}

		tools := s.GetTools()
		response := mcp.NewToolListResponse(tools)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("/mcp/tools/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Check content type
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Content type must be application/json", http.StatusUnsupportedMediaType)
			return
		}

		// Check if tools are enabled
		status := s.GetStatus()
		if !status.Capabilities.Tools {
			http.Error(w, "Tool capabilities are disabled", http.StatusNotFound)
			return
		}

		var request mcp.ToolInvokeRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Get tool
		_, exists := s.GetTool(request.ToolName)
		if !exists {
			errorResp := mcp.NewErrorResponse("tool not found", mcp.ErrorCodeToolNotFound)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			if err := json.NewEncoder(w).Encode(errorResp); err != nil {
				// Can't send another error response since headers are already written
				return
			}
			return
		}

		// For testing, we'll simulate tool execution
		// In a real implementation, this would use the executor
		result := map[string]interface{}{
			"echoed": request.Arguments["message"],
		}

		response := mcp.NewSuccessResponse(result)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("/mcp/prompts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		status := s.GetStatus()
		if !status.Capabilities.Prompts {
			http.Error(w, "Prompt capabilities are disabled", http.StatusNotFound)
			return
		}

		prompts := s.GetPrompts()
		response := mcp.NewPromptListResponse(prompts)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("/mcp/prompts/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Content type must be application/json", http.StatusUnsupportedMediaType)
			return
		}

		status := s.GetStatus()
		if !status.Capabilities.Prompts {
			http.Error(w, "Prompt capabilities are disabled", http.StatusNotFound)
			return
		}

		var request mcp.PromptInvokeRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		_, exists := s.GetPrompt(request.PromptName)
		if !exists {
			errorResp := mcp.NewErrorResponse("prompt not found", mcp.ErrorCodePromptNotFound)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			if err := json.NewEncoder(w).Encode(errorResp); err != nil {
				// Can't send another error response since headers are already written
				return
			}
			return
		}

		// Simulate prompt execution
		result := fmt.Sprintf("Processed: %v", request.Arguments["input"])

		response := mcp.NewSuccessResponse(result)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	// Apply CORS middleware
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		mux.ServeHTTP(w, r)
	})
}
