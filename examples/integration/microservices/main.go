package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// ServiceDiscovery interface for service discovery implementations
type ServiceDiscovery interface {
	GetService(name string) (string, error)
	RegisterService(name, address string) error
	GetAllServices() (map[string]string, error)
}

// SimpleServiceDiscovery is a basic in-memory service discovery
type SimpleServiceDiscovery struct {
	services map[string]string
}

// NewSimpleServiceDiscovery creates a new simple service discovery
func NewSimpleServiceDiscovery() *SimpleServiceDiscovery {
	return &SimpleServiceDiscovery{
		services: make(map[string]string),
	}
}

func (s *SimpleServiceDiscovery) GetService(name string) (string, error) {
	if address, exists := s.services[name]; exists {
		return address, nil
	}
	return "", fmt.Errorf("service %s not found", name)
}

func (s *SimpleServiceDiscovery) RegisterService(name, address string) error {
	s.services[name] = address
	return nil
}

func (s *SimpleServiceDiscovery) GetAllServices() (map[string]string, error) {
	return s.services, nil
}

// MicroserviceTool represents the microservice communication tool
type MicroserviceTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewMicroserviceTool() *MicroserviceTool {
	return &MicroserviceTool{
		name:        "microservice",
		description: "Microservice communication with service discovery",
		operations: []mcp.Operation{
			{
				Name:        "call_service",
				Description: "Call another microservice",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("service_name", true, "Name of the service to call"),
					mcp.WithStringParameter("endpoint", true, "Service endpoint path"),
					mcp.WithStringParameter("method", false, "HTTP method (default: GET)"),
					mcp.WithStringParameter("payload", false, "Request payload as JSON"),
					mcp.WithStringParameter("headers", false, "Request headers as JSON"),
				},
			},
			{
				Name:        "register_service",
				Description: "Register a service in service discovery",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("service_name", true, "Name of the service"),
					mcp.WithStringParameter("address", true, "Service address (host:port)"),
				},
			},
			{
				Name:        "discover_services",
				Description: "List all registered services",
				Parameters: []mcp.ToolParameter{},
			},
			{
				Name:        "health_check",
				Description: "Check health of a service",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("service_name", true, "Name of the service to check"),
					mcp.WithStringParameter("health_endpoint", false, "Health check endpoint (default: /health)"),
				},
			},
		},
	}
}

func (t *MicroserviceTool) Name() string        { return t.name }
func (t *MicroserviceTool) Description() string { return t.description }
func (t *MicroserviceTool) Operations() []mcp.Operation { return t.operations }

// MicroserviceHandler handles microservice operations
type MicroserviceHandler struct {
	client    *http.Client
	discovery ServiceDiscovery
}

func NewMicroserviceHandler(discovery ServiceDiscovery) *MicroserviceHandler {
	return &MicroserviceHandler{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		discovery: discovery,
	}
}

func (h *MicroserviceHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "call_service":
		return h.callService(ctx, args)
	case "register_service":
		return h.registerService(ctx, args)
	case "discover_services":
		return h.discoverServices(ctx, args)
	case "health_check":
		return h.healthCheck(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

func (h *MicroserviceHandler) callService(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	serviceName, ok := args["service_name"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid service_name parameter")
	}

	endpoint, ok := args["endpoint"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid endpoint parameter")
	}

	method := "GET"
	if methodValue, exists := args["method"]; exists {
		if methodStr, ok := methodValue.(string); ok {
			method = strings.ToUpper(methodStr)
		}
	}

	// Discover service address
	serviceAddress, err := h.discovery.GetService(serviceName)
	if err != nil {
		return nil, mcp.NewMCPError("service_not_found", "Service not found", err.Error())
	}

	// Build full URL
	url := fmt.Sprintf("http://%s%s", serviceAddress, endpoint)

	// Prepare request body
	var body io.Reader
	if payloadValue, exists := args["payload"]; exists {
		if payloadStr, ok := payloadValue.(string); ok {
			body = strings.NewReader(payloadStr)
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, mcp.NewMCPError("request_creation_failed", "Failed to create request", err.Error())
	}

	// Add headers
	if headersValue, exists := args["headers"]; exists {
		if headersStr, ok := headersValue.(string); ok {
			var headers map[string]string
			if err := json.Unmarshal([]byte(headersStr), &headers); err == nil {
				for key, value := range headers {
					req.Header.Set(key, value)
				}
			}
		}
	}

	// Set default content type for POST/PUT
	if (method == "POST" || method == "PUT") && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Execute request with retry logic
	start := time.Now()
	resp, err := h.executeWithRetry(req, 3)
	duration := time.Since(start)

	if err != nil {
		return nil, mcp.NewMCPError("service_call_failed", "Failed to call service", err.Error())
	}
	defer resp.Body.Close()

	// Read response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, mcp.NewMCPError("response_read_failed", "Failed to read response", err.Error())
	}

	// Try to parse JSON response
	var responseData interface{}
	if err := json.Unmarshal(responseBody, &responseData); err != nil {
		// If not JSON, return as string
		responseData = string(responseBody)
	}

	return map[string]interface{}{
		"service":      serviceName,
		"endpoint":     endpoint,
		"method":       method,
		"status_code":  resp.StatusCode,
		"response":     responseData,
		"success":      resp.StatusCode >= 200 && resp.StatusCode < 300,
		"duration_ms":  duration.Milliseconds(),
		"service_addr": serviceAddress,
	}, nil
}

func (h *MicroserviceHandler) executeWithRetry(req *http.Request, maxRetries int) (*http.Response, error) {
	var lastErr error
	
	for attempt := 0; attempt < maxRetries; attempt++ {
		resp, err := h.client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			return resp, nil // Success or client error (don't retry)
		}
		
		if resp != nil {
			resp.Body.Close()
		}
		
		lastErr = err
		
		// Wait before retry (exponential backoff)
		if attempt < maxRetries-1 {
			waitTime := time.Duration(attempt+1) * time.Second
			time.Sleep(waitTime)
		}
	}
	
	return nil, lastErr
}

func (h *MicroserviceHandler) registerService(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	serviceName, ok := args["service_name"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid service_name parameter")
	}

	address, ok := args["address"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid address parameter")
	}

	if err := h.discovery.RegisterService(serviceName, address); err != nil {
		return nil, mcp.NewMCPError("registration_failed", "Failed to register service", err.Error())
	}

	return map[string]interface{}{
		"registered":   true,
		"service_name": serviceName,
		"address":      address,
	}, nil
}

func (h *MicroserviceHandler) discoverServices(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	services, err := h.discovery.GetAllServices()
	if err != nil {
		return nil, mcp.NewMCPError("discovery_failed", "Failed to discover services", err.Error())
	}

	return map[string]interface{}{
		"services": services,
		"count":    len(services),
	}, nil
}

func (h *MicroserviceHandler) healthCheck(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	serviceName, ok := args["service_name"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid service_name parameter")
	}

	healthEndpoint := "/health"
	if endpointValue, exists := args["health_endpoint"]; exists {
		if endpointStr, ok := endpointValue.(string); ok {
			healthEndpoint = endpointStr
		}
	}

	// Discover service address
	serviceAddress, err := h.discovery.GetService(serviceName)
	if err != nil {
		return map[string]interface{}{
			"service_name": serviceName,
			"healthy":      false,
			"error":        "Service not found in discovery",
		}, nil
	}

	// Build health check URL
	url := fmt.Sprintf("http://%s%s", serviceAddress, healthEndpoint)

	// Create health check request with short timeout
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return map[string]interface{}{
			"service_name": serviceName,
			"healthy":      false,
			"error":        "Failed to create health check request",
		}, nil
	}

	start := time.Now()
	resp, err := h.client.Do(req)
	duration := time.Since(start)

	if err != nil {
		return map[string]interface{}{
			"service_name":  serviceName,
			"healthy":       false,
			"error":         err.Error(),
			"response_time": duration.Milliseconds(),
		}, nil
	}
	defer resp.Body.Close()

	healthy := resp.StatusCode >= 200 && resp.StatusCode < 300

	return map[string]interface{}{
		"service_name":  serviceName,
		"healthy":       healthy,
		"status_code":   resp.StatusCode,
		"response_time": duration.Milliseconds(),
		"address":       serviceAddress,
	}, nil
}

func main() {
	// Create service discovery
	discovery := NewSimpleServiceDiscovery()

	// Register some example services
	discovery.RegisterService("user-service", "localhost:8081")
	discovery.RegisterService("order-service", "localhost:8082")
	discovery.RegisterService("payment-service", "localhost:8083")

	// Create MCP server
	s := server.NewServer("Microservice MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8080),
	)

	// Register microservice tool
	microserviceTool := NewMicroserviceTool()
	microserviceHandler := NewMicroserviceHandler(discovery)

	if err := s.RegisterTool(microserviceTool, microserviceHandler); err != nil {
		log.Fatalf("Failed to register microservice tool: %v", err)
	}

	fmt.Println("🔗 Microservice MCP Server starting on :8080")
	fmt.Println()
	fmt.Println("Available operations:")
	fmt.Println("  • call_service      - Call another microservice")
	fmt.Println("  • register_service  - Register service in discovery")
	fmt.Println("  • discover_services - List all registered services")
	fmt.Println("  • health_check      - Check service health")
	fmt.Println()
	fmt.Println("Pre-registered services:")
	fmt.Println("  • user-service    -> localhost:8081")
	fmt.Println("  • order-service   -> localhost:8082")
	fmt.Println("  • payment-service -> localhost:8083")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{
      "tool_name": "microservice",
      "operation_name": "call_service",
      "arguments": {
        "service_name": "user-service",
        "endpoint": "/api/users/123",
        "method": "GET"
      }
    }'`)

	if err := s.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
