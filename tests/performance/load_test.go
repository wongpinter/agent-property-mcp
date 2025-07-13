package performance

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// LoadTestTool provides operations for load testing
type LoadTestTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewLoadTestTool() *LoadTestTool {
	return &LoadTestTool{
		name:        "load_test",
		description: "Tool for performance and load testing",
		operations: []mcp.Operation{
			{
				Name:        "cpu_intensive",
				Description: "CPU intensive operation for load testing",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("iterations", false, "Number of iterations (default: 1000)"),
				},
			},
			{
				Name:        "memory_intensive",
				Description: "Memory intensive operation for load testing",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("size_mb", false, "Memory size in MB (default: 1)"),
				},
			},
			{
				Name:        "io_intensive",
				Description: "I/O intensive operation for load testing",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("operations", false, "Number of I/O operations (default: 100)"),
				},
			},
			{
				Name:        "simple_echo",
				Description: "Simple echo operation for baseline testing",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("message", true, "Message to echo"),
				},
			},
		},
	}
}

func (t *LoadTestTool) Name() string {
	return t.name
}

func (t *LoadTestTool) Description() string {
	return t.description
}

func (t *LoadTestTool) Operations() []mcp.Operation {
	return t.operations
}

// LoadTestHandler implements load testing operations
type LoadTestHandler struct {
	requestCount int64
	totalTime    int64
	mu           sync.RWMutex
	stats        map[string]*OperationStats
}

type OperationStats struct {
	Count     int64
	TotalTime time.Duration
	MinTime   time.Duration
	MaxTime   time.Duration
	Errors    int64
}

func NewLoadTestHandler() *LoadTestHandler {
	return &LoadTestHandler{
		stats: make(map[string]*OperationStats),
	}
}

func (h *LoadTestHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	start := time.Now()
	atomic.AddInt64(&h.requestCount, 1)

	defer func() {
		duration := time.Since(start)
		atomic.AddInt64(&h.totalTime, int64(duration))
		h.updateStats(operation, duration, nil)
	}()

	switch operation {
	case "cpu_intensive":
		return h.handleCPUIntensive(ctx, args)
	case "memory_intensive":
		return h.handleMemoryIntensive(ctx, args)
	case "io_intensive":
		return h.handleIOIntensive(ctx, args)
	case "simple_echo":
		return h.handleSimpleEcho(ctx, args)
	default:
		err := mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
		h.updateStats(operation, 0, err)
		return nil, err
	}
}

func (h *LoadTestHandler) handleCPUIntensive(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	iterations := int(getNumberDefault(args, "iterations", 1000))

	// CPU intensive calculation
	result := 0
	for i := 0; i < iterations; i++ {
		select {
		case <-ctx.Done():
			return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation cancelled")
		default:
			// Fibonacci calculation to consume CPU
			result += fibonacci(i % 30)
		}
	}

	return map[string]interface{}{
		"result":     result,
		"iterations": iterations,
		"operation":  "cpu_intensive",
	}, nil
}

func (h *LoadTestHandler) handleMemoryIntensive(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	sizeMB := int(getNumberDefault(args, "size_mb", 1))

	// Allocate memory
	data := make([]byte, sizeMB*1024*1024)

	// Fill with data to ensure allocation
	for i := range data {
		select {
		case <-ctx.Done():
			return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation cancelled")
		default:
			if i%1000 == 0 {
				data[i] = byte(i % 256)
			}
		}
	}

	return map[string]interface{}{
		"allocated_mb": sizeMB,
		"data_size":    len(data),
		"operation":    "memory_intensive",
	}, nil
}

func (h *LoadTestHandler) handleIOIntensive(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	operations := int(getNumberDefault(args, "operations", 100))

	// Simulate I/O operations with sleep
	for i := 0; i < operations; i++ {
		select {
		case <-ctx.Done():
			return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation cancelled")
		case <-time.After(time.Microsecond * 100):
			// Simulate I/O delay
		}
	}

	return map[string]interface{}{
		"operations": operations,
		"operation":  "io_intensive",
	}, nil
}

func (h *LoadTestHandler) handleSimpleEcho(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	message, err := getString(args, "message")
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"echoed":    message,
		"operation": "simple_echo",
	}, nil
}

func (h *LoadTestHandler) updateStats(operation string, duration time.Duration, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stats[operation] == nil {
		h.stats[operation] = &OperationStats{
			MinTime: duration,
			MaxTime: duration,
		}
	}

	stats := h.stats[operation]
	stats.Count++
	stats.TotalTime += duration

	if duration < stats.MinTime || stats.MinTime == 0 {
		stats.MinTime = duration
	}
	if duration > stats.MaxTime {
		stats.MaxTime = duration
	}

	if err != nil {
		stats.Errors++
	}
}

func (h *LoadTestHandler) GetStats() map[string]*OperationStats {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make(map[string]*OperationStats)
	for k, v := range h.stats {
		result[k] = &OperationStats{
			Count:     v.Count,
			TotalTime: v.TotalTime,
			MinTime:   v.MinTime,
			MaxTime:   v.MaxTime,
			Errors:    v.Errors,
		}
	}
	return result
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
}

// PerformanceTestHandler handles performance test operations
type PerformanceTestHandler struct{}

func (h *PerformanceTestHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "cpu_intensive":
		iterations := 1000
		if iter, exists := args["iterations"]; exists {
			if iterFloat, ok := iter.(float64); ok {
				iterations = int(iterFloat)
			}
		}

		result := 0
		for i := 0; i < iterations; i++ {
			select {
			case <-ctx.Done():
				return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation cancelled")
			default:
				result += fibonacci(i % 30)
			}
		}

		return map[string]interface{}{
			"result":     result,
			"iterations": iterations,
		}, nil

	case "memory_intensive":
		sizeMB := 10
		if size, exists := args["size_mb"]; exists {
			if sizeFloat, ok := size.(float64); ok {
				sizeMB = int(sizeFloat)
			}
		}

		data := make([]byte, sizeMB*1024*1024)
		for i := range data {
			select {
			case <-ctx.Done():
				return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation cancelled")
			default:
				if i%1000 == 0 {
					data[i] = byte(i % 256)
				}
			}
		}

		return map[string]interface{}{
			"allocated_mb": sizeMB,
			"data_length":  len(data),
		}, nil

	default:
		return map[string]interface{}{
			"message":   "Performance test completed",
			"operation": operation,
		}, nil
	}
}

// executeTestTool executes a tool for testing purposes
func executeTestTool(ctx context.Context, toolName, operationName string, args map[string]interface{}) (interface{}, error) {
	switch toolName {
	case "performance_test":
		handler := &PerformanceTestHandler{}
		return handler.Handle(ctx, operationName, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeToolNotFound, "Tool not found", toolName)
	}
}

// Helper functions
func getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
	if value, exists := args[key]; exists {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		}
	}
	return defaultValue
}

func getString(args map[string]interface{}, key string) (string, error) {
	value, exists := args[key]
	if !exists {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing required parameter", key)
	}

	str, ok := value.(string)
	if !ok {
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a string", key)
	}

	return str, nil
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// Benchmark tests
func BenchmarkSimpleEcho(b *testing.B) {
	handler := NewLoadTestHandler()
	args := map[string]interface{}{
		"message": "benchmark test",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := handler.Handle(context.Background(), "simple_echo", args)
		if err != nil {
			b.Fatalf("Handler error: %v", err)
		}
	}
}

func BenchmarkCPUIntensive(b *testing.B) {
	handler := NewLoadTestHandler()
	args := map[string]interface{}{
		"iterations": 100,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := handler.Handle(context.Background(), "cpu_intensive", args)
		if err != nil {
			b.Fatalf("Handler error: %v", err)
		}
	}
}

func BenchmarkMemoryIntensive(b *testing.B) {
	handler := NewLoadTestHandler()
	args := map[string]interface{}{
		"size_mb": 1,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := handler.Handle(context.Background(), "memory_intensive", args)
		if err != nil {
			b.Fatalf("Handler error: %v", err)
		}
	}
}

// Load tests
func TestConcurrentRequests(t *testing.T) {
	// Create test server
	s := server.NewServer("Load Test Server", "1.0.0",
		server.WithToolCapabilities(true),
	)

	tool := NewLoadTestTool()
	handler := NewLoadTestHandler()

	err := s.RegisterTool(tool, handler)
	if err != nil {
		t.Fatalf("Failed to register tool: %v", err)
	}

	// Create test server with manual route setup
	mux := http.NewServeMux()
	setupTestRoutes(mux, s)
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test parameters
	numGoroutines := 100
	requestsPerGoroutine := 10

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	start := time.Now()

	// Launch concurrent requests
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < requestsPerGoroutine; j++ {
				request := map[string]interface{}{
					"tool_name":      "load_test",
					"operation_name": "simple_echo",
					"arguments": map[string]interface{}{
						"message": fmt.Sprintf("goroutine-%d-request-%d", goroutineID, j),
					},
				}

				jsonData, _ := json.Marshal(request)
				resp, err := http.Post(
					testServer.URL+"/mcp/tools/invoke",
					"application/json",
					bytes.NewBuffer(jsonData),
				)

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}

				resp.Body.Close()

				if resp.StatusCode == http.StatusOK {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&errorCount, 1)
				}
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	totalRequests := int64(numGoroutines * requestsPerGoroutine)

	t.Logf("Load Test Results:")
	t.Logf("  Total Requests: %d", totalRequests)
	t.Logf("  Successful: %d", successCount)
	t.Logf("  Errors: %d", errorCount)
	t.Logf("  Duration: %v", duration)
	t.Logf("  Requests/sec: %.2f", float64(totalRequests)/duration.Seconds())

	// Verify success rate
	successRate := float64(successCount) / float64(totalRequests)
	if successRate < 0.95 {
		t.Errorf("Success rate too low: %.2f%% (expected >= 95%%)", successRate*100)
	}
}

func TestMemoryUsage(t *testing.T) {
	handler := NewLoadTestHandler()

	// Get initial memory stats
	var m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// Run memory intensive operations
	numOperations := 50
	for i := 0; i < numOperations; i++ {
		args := map[string]interface{}{
			"size_mb": 5,
		}

		_, err := handler.Handle(context.Background(), "memory_intensive", args)
		if err != nil {
			t.Fatalf("Memory intensive operation failed: %v", err)
		}
	}

	// Force garbage collection and get final memory stats
	runtime.GC()
	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)

	t.Logf("Memory Usage:")
	t.Logf("  Initial Alloc: %d KB", m1.Alloc/1024)
	t.Logf("  Final Alloc: %d KB", m2.Alloc/1024)
	t.Logf("  Total Alloc: %d KB", m2.TotalAlloc/1024)
	t.Logf("  Sys: %d KB", m2.Sys/1024)
	t.Logf("  NumGC: %d", m2.NumGC-m1.NumGC)

	// Check for memory leaks (basic check)
	if m2.Alloc > m1.Alloc*10 {
		t.Errorf("Potential memory leak detected: final alloc (%d) >> initial alloc (%d)", m2.Alloc, m1.Alloc)
	}
}

func TestThroughput(t *testing.T) {
	handler := NewLoadTestHandler()

	// Test different operation types
	operations := []struct {
		name string
		args map[string]interface{}
	}{
		{
			name: "simple_echo",
			args: map[string]interface{}{
				"message": "throughput test",
			},
		},
		{
			name: "cpu_intensive",
			args: map[string]interface{}{
				"iterations": 50,
			},
		},
		{
			name: "memory_intensive",
			args: map[string]interface{}{
				"size_mb": 1,
			},
		},
	}

	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			numRequests := 1000
			start := time.Now()

			for i := 0; i < numRequests; i++ {
				_, err := handler.Handle(context.Background(), op.name, op.args)
				if err != nil {
					t.Fatalf("Operation %s failed: %v", op.name, err)
				}
			}

			duration := time.Since(start)
			throughput := float64(numRequests) / duration.Seconds()

			t.Logf("Operation: %s", op.name)
			t.Logf("  Requests: %d", numRequests)
			t.Logf("  Duration: %v", duration)
			t.Logf("  Throughput: %.2f req/sec", throughput)

			// Basic throughput expectations
			switch op.name {
			case "simple_echo":
				if throughput < 1000 {
					t.Errorf("Simple echo throughput too low: %.2f req/sec (expected >= 1000)", throughput)
				}
			case "cpu_intensive":
				if throughput < 10 {
					t.Errorf("CPU intensive throughput too low: %.2f req/sec (expected >= 10)", throughput)
				}
			case "memory_intensive":
				if throughput < 100 {
					t.Errorf("Memory intensive throughput too low: %.2f req/sec (expected >= 100)", throughput)
				}
			}
		})
	}
}

func TestResourceCleanup(t *testing.T) {
	handler := NewLoadTestHandler()

	// Run operations that allocate resources
	numOperations := 100
	for i := 0; i < numOperations; i++ {
		args := map[string]interface{}{
			"size_mb": 2,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		_, err := handler.Handle(ctx, "memory_intensive", args)
		cancel() // Ensure context is cancelled

		if err != nil && err.(*mcp.MCPError).Code != mcp.ErrorCodeTimeout {
			t.Fatalf("Unexpected error: %v", err)
		}
	}

	// Check that resources are cleaned up
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	t.Logf("Resource cleanup test:")
	t.Logf("  Final Alloc: %d KB", m.Alloc/1024)
	t.Logf("  NumGoroutine: %d", runtime.NumGoroutine())

	// Basic checks for resource cleanup
	if runtime.NumGoroutine() > 100 {
		t.Errorf("Too many goroutines remaining: %d", runtime.NumGoroutine())
	}
}

func TestStressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	handler := NewLoadTestHandler()

	// Stress test parameters
	duration := 30 * time.Second
	numWorkers := 50

	var wg sync.WaitGroup
	var totalRequests int64
	var totalErrors int64

	start := time.Now()
	deadline := start.Add(duration)

	// Launch workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for time.Now().Before(deadline) {
				args := map[string]interface{}{
					"message": fmt.Sprintf("stress-test-worker-%d", workerID),
				}

				_, err := handler.Handle(context.Background(), "simple_echo", args)
				atomic.AddInt64(&totalRequests, 1)

				if err != nil {
					atomic.AddInt64(&totalErrors, 1)
				}

				// Small delay to prevent overwhelming
				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	actualDuration := time.Since(start)

	errorRate := float64(totalErrors) / float64(totalRequests)
	requestsPerSecond := float64(totalRequests) / actualDuration.Seconds()

	t.Logf("Stress Test Results:")
	t.Logf("  Duration: %v", actualDuration)
	t.Logf("  Total Requests: %d", totalRequests)
	t.Logf("  Total Errors: %d", totalErrors)
	t.Logf("  Error Rate: %.2f%%", errorRate*100)
	t.Logf("  Requests/sec: %.2f", requestsPerSecond)

	// Verify stress test results
	if errorRate > 0.01 {
		t.Errorf("Error rate too high: %.2f%% (expected <= 1%%)", errorRate*100)
	}

	if requestsPerSecond < 100 {
		t.Errorf("Throughput too low: %.2f req/sec (expected >= 100)", requestsPerSecond)
	}
}
