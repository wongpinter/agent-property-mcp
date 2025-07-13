package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationSuite runs comprehensive integration tests
func TestIntegrationSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	// Test Redis Cache Integration
	t.Run("RedisCacheIntegration", testRedisCacheIntegration)
	
	// Test Microservices Integration
	t.Run("MicroservicesIntegration", testMicroservicesIntegration)
	
	// Test Event Sourcing Integration
	t.Run("EventSourcingIntegration", testEventSourcingIntegration)
	
	// Test End-to-End Workflow
	t.Run("EndToEndWorkflow", testEndToEndWorkflow)
}

func testRedisCacheIntegration(t *testing.T) {
	// Test Redis connection
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping Redis integration test")
	}

	// Test cache operations via MCP
	baseURL := "http://localhost:8080"
	
	// Test SET operation
	setPayload := map[string]interface{}{
		"tool_name":      "redis_cache",
		"operation_name": "set",
		"arguments": map[string]interface{}{
			"key":   "test:integration",
			"value": "integration test value",
			"ttl":   300,
		},
	}
	
	resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", setPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var setResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&setResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	assert.True(t, setResult["success"].(bool))
	
	// Test GET operation
	getPayload := map[string]interface{}{
		"tool_name":      "redis_cache",
		"operation_name": "get",
		"arguments": map[string]interface{}{
			"key": "test:integration",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", getPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var getResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&getResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	assert.True(t, getResult["found"].(bool))
	assert.Equal(t, "integration test value", getResult["value"].(string))
	
	// Test PUBLISH operation
	publishPayload := map[string]interface{}{
		"tool_name":      "redis_cache",
		"operation_name": "publish",
		"arguments": map[string]interface{}{
			"channel": "test:channel",
			"message": "test message",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", publishPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
}

func testMicroservicesIntegration(t *testing.T) {
	baseURL := "http://localhost:8080"
	
	// Test service discovery
	discoverPayload := map[string]interface{}{
		"tool_name":      "microservice",
		"operation_name": "discover_services",
		"arguments":      map[string]interface{}{},
	}
	
	resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", discoverPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var discoverResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&discoverResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	services := discoverResult["services"].(map[string]interface{})
	assert.Greater(t, len(services), 0)
	
	// Test service registration
	registerPayload := map[string]interface{}{
		"tool_name":      "microservice",
		"operation_name": "register_service",
		"arguments": map[string]interface{}{
			"service_name": "test-service",
			"address":      "localhost:9999",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", registerPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var registerResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&registerResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	assert.True(t, registerResult["registered"].(bool))
	
	// Test health check
	healthPayload := map[string]interface{}{
		"tool_name":      "microservice",
		"operation_name": "health_check",
		"arguments": map[string]interface{}{
			"service_name": "test-service",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", healthPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var healthResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&healthResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	// Service should be unhealthy since it doesn't exist
	assert.False(t, healthResult["healthy"].(bool))
}

func testEventSourcingIntegration(t *testing.T) {
	baseURL := "http://localhost:8080"
	
	// Test saving an event
	eventData := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
		"age":   30,
	}
	eventDataJSON, _ := json.Marshal(eventData)
	
	saveEventPayload := map[string]interface{}{
		"tool_name":      "event_sourcing",
		"operation_name": "save_event",
		"arguments": map[string]interface{}{
			"event_type":   "user_created",
			"aggregate_id": "user-integration-test",
			"data":         string(eventDataJSON),
		},
	}
	
	resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", saveEventPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var saveResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&saveResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	assert.True(t, saveResult["saved"].(bool))
	assert.Equal(t, "user-integration-test", saveResult["aggregate_id"].(string))
	
	// Test getting events
	getEventsPayload := map[string]interface{}{
		"tool_name":      "event_sourcing",
		"operation_name": "get_events",
		"arguments": map[string]interface{}{
			"aggregate_id": "user-integration-test",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", getEventsPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var getEventsResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&getEventsResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	events := getEventsResult["events"].([]interface{})
	assert.Greater(t, len(events), 0)
	
	// Test getting projection
	getProjectionPayload := map[string]interface{}{
		"tool_name":      "event_sourcing",
		"operation_name": "get_projection",
		"arguments": map[string]interface{}{
			"projection_name": "user_projection",
			"entity_id":       "user-integration-test",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", getProjectionPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var projectionResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&projectionResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	userData := projectionResult["data"].(map[string]interface{})
	assert.Equal(t, "John Doe", userData["name"].(string))
	assert.Equal(t, "john@example.com", userData["email"].(string))
}

func testEndToEndWorkflow(t *testing.T) {
	// This test demonstrates a complete workflow using multiple integrations
	baseURL := "http://localhost:8080"
	
	// Step 1: Create a user event
	userID := fmt.Sprintf("user-%d", time.Now().Unix())
	userData := map[string]interface{}{
		"name":  "Integration User",
		"email": "integration@example.com",
		"role":  "admin",
	}
	userDataJSON, _ := json.Marshal(userData)
	
	// Save user creation event
	saveEventPayload := map[string]interface{}{
		"tool_name":      "event_sourcing",
		"operation_name": "save_event",
		"arguments": map[string]interface{}{
			"event_type":   "user_created",
			"aggregate_id": userID,
			"data":         string(userDataJSON),
		},
	}
	
	resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", saveEventPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
	
	// Step 2: Cache user data in Redis
	cacheKey := fmt.Sprintf("user:%s", userID)
	setCachePayload := map[string]interface{}{
		"tool_name":      "redis_cache",
		"operation_name": "set",
		"arguments": map[string]interface{}{
			"key":   cacheKey,
			"value": string(userDataJSON),
			"ttl":   3600,
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", setCachePayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
	
	// Step 3: Register user service
	registerServicePayload := map[string]interface{}{
		"tool_name":      "microservice",
		"operation_name": "register_service",
		"arguments": map[string]interface{}{
			"service_name": "user-service-integration",
			"address":      "localhost:8888",
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", registerServicePayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
	
	// Step 4: Verify cache retrieval
	getCachePayload := map[string]interface{}{
		"tool_name":      "redis_cache",
		"operation_name": "get",
		"arguments": map[string]interface{}{
			"key": cacheKey,
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", getCachePayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var cacheResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&cacheResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	assert.True(t, cacheResult["found"].(bool))
	
	var cachedUserData map[string]interface{}
	err = json.Unmarshal([]byte(cacheResult["value"].(string)), &cachedUserData)
	require.NoError(t, err)
	
	assert.Equal(t, userData["name"], cachedUserData["name"])
	assert.Equal(t, userData["email"], cachedUserData["email"])
	
	// Step 5: Verify event sourcing projection
	getProjectionPayload := map[string]interface{}{
		"tool_name":      "event_sourcing",
		"operation_name": "get_projection",
		"arguments": map[string]interface{}{
			"projection_name": "user_projection",
			"entity_id":       userID,
		},
	}
	
	resp, err = makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", getProjectionPayload)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var projectionResult map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&projectionResult)
	require.NoError(t, err)
	resp.Body.Close()
	
	projectedUserData := projectionResult["data"].(map[string]interface{})
	assert.Equal(t, userData["name"], projectedUserData["name"])
	assert.Equal(t, userData["email"], projectedUserData["email"])
	
	t.Logf("End-to-end workflow completed successfully for user: %s", userID)
}

// Helper function to make HTTP requests
func makeHTTPRequest(method, url string, payload interface{}) (*http.Response, error) {
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return nil, err
		}
	}
	
	req, err := http.NewRequest(method, url, &body)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 30 * time.Second}
	return client.Do(req)
}

// Benchmark tests for performance validation
func BenchmarkRedisCacheOperations(b *testing.B) {
	baseURL := "http://localhost:8080"
	
	b.Run("SetOperation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			payload := map[string]interface{}{
				"tool_name":      "redis_cache",
				"operation_name": "set",
				"arguments": map[string]interface{}{
					"key":   fmt.Sprintf("bench:key:%d", i),
					"value": fmt.Sprintf("benchmark value %d", i),
					"ttl":   300,
				},
			}
			
			resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", payload)
			if err != nil {
				b.Fatal(err)
			}
			resp.Body.Close()
		}
	})
	
	b.Run("GetOperation", func(b *testing.B) {
		// Pre-populate some keys
		for i := 0; i < 100; i++ {
			payload := map[string]interface{}{
				"tool_name":      "redis_cache",
				"operation_name": "set",
				"arguments": map[string]interface{}{
					"key":   fmt.Sprintf("bench:get:%d", i),
					"value": fmt.Sprintf("benchmark value %d", i),
					"ttl":   300,
				},
			}
			makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", payload)
		}
		
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			payload := map[string]interface{}{
				"tool_name":      "redis_cache",
				"operation_name": "get",
				"arguments": map[string]interface{}{
					"key": fmt.Sprintf("bench:get:%d", i%100),
				},
			}
			
			resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", payload)
			if err != nil {
				b.Fatal(err)
			}
			resp.Body.Close()
		}
	})
}

func BenchmarkEventSourcingOperations(b *testing.B) {
	baseURL := "http://localhost:8080"
	
	b.Run("SaveEvent", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			eventData := map[string]interface{}{
				"name":  fmt.Sprintf("User %d", i),
				"email": fmt.Sprintf("user%d@example.com", i),
			}
			eventDataJSON, _ := json.Marshal(eventData)
			
			payload := map[string]interface{}{
				"tool_name":      "event_sourcing",
				"operation_name": "save_event",
				"arguments": map[string]interface{}{
					"event_type":   "user_created",
					"aggregate_id": fmt.Sprintf("user-bench-%d", i),
					"data":         string(eventDataJSON),
				},
			}
			
			resp, err := makeHTTPRequest("POST", baseURL+"/mcp/tools/invoke", payload)
			if err != nil {
				b.Fatal(err)
			}
			resp.Body.Close()
		}
	})
}
