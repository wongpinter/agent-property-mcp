package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

// RedisIntegration provides Redis integration capabilities
type RedisIntegration struct {
	client *redis.Client
	config RedisConfig
}

// NewRedisIntegration creates a new Redis integration
func NewRedisIntegration(config RedisConfig) *RedisIntegration {
	rdb := redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
		DB:       config.DB,
		PoolSize: config.PoolSize,
	})

	return &RedisIntegration{
		client: rdb,
		config: config,
	}
}

// CreateCacheTool creates the Redis cache tool
func (r *RedisIntegration) CreateCacheTool() *CacheTool {
	return &CacheTool{
		name:        "redis_cache",
		description: "Redis caching and pub/sub operations",
		operations: []mcp.Operation{
			{
				Name:        "set",
				Description: "Set a key-value pair in Redis",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("key", true, "Cache key"),
					mcp.WithStringParameter("value", true, "Cache value"),
					mcp.WithNumberParameter("ttl", false, "TTL in seconds (0 for no expiration)"),
				},
			},
			{
				Name:        "get",
				Description: "Get a value from Redis",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("key", true, "Cache key"),
				},
			},
			{
				Name:        "delete",
				Description: "Delete a key from Redis",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("key", true, "Cache key to delete"),
				},
			},
			{
				Name:        "publish",
				Description: "Publish a message to a Redis channel",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("channel", true, "Redis channel"),
					mcp.WithStringParameter("message", true, "Message to publish"),
				},
			},
			{
				Name:        "keys",
				Description: "Get keys matching a pattern",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("pattern", false, "Key pattern (default: *)"),
				},
			},
			{
				Name:        "info",
				Description: "Get Redis server information",
				Parameters:  []mcp.ToolParameter{},
			},
		},
	}
}

// CacheTool represents the Redis cache tool
type CacheTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func (t *CacheTool) Name() string                { return t.name }
func (t *CacheTool) Description() string         { return t.description }
func (t *CacheTool) Operations() []mcp.Operation { return t.operations }

// CacheHandler handles Redis cache operations
type CacheHandler struct {
	integration *RedisIntegration
}

// NewCacheHandler creates a new cache handler
func NewCacheHandler(integration *RedisIntegration) *CacheHandler {
	return &CacheHandler{integration: integration}
}

func (h *CacheHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "set":
		return h.setKey(ctx, args)
	case "get":
		return h.getKey(ctx, args)
	case "delete":
		return h.deleteKey(ctx, args)
	case "publish":
		return h.publishMessage(ctx, args)
	case "keys":
		return h.getKeys(ctx, args)
	case "info":
		return h.getInfo(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

func (h *CacheHandler) setKey(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	key, ok := args["key"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
	}

	value, ok := args["value"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid value parameter")
	}

	var ttl time.Duration
	if ttlValue, exists := args["ttl"]; exists {
		if ttlFloat, ok := ttlValue.(float64); ok && ttlFloat > 0 {
			ttl = time.Duration(ttlFloat) * time.Second
		}
	}

	err := h.integration.client.Set(ctx, key, value, ttl).Err()
	if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to set key", err.Error())
	}

	return map[string]interface{}{
		"success": true,
		"key":     key,
		"ttl":     ttl.Seconds(),
	}, nil
}

func (h *CacheHandler) getKey(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	key, ok := args["key"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
	}

	value, err := h.integration.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return map[string]interface{}{
			"found": false,
			"key":   key,
		}, nil
	} else if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to get key", err.Error())
	}

	// Get TTL
	ttl, _ := h.integration.client.TTL(ctx, key).Result()

	return map[string]interface{}{
		"found": true,
		"key":   key,
		"value": value,
		"ttl":   ttl.Seconds(),
	}, nil
}

func (h *CacheHandler) deleteKey(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	key, ok := args["key"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
	}

	deleted, err := h.integration.client.Del(ctx, key).Result()
	if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to delete key", err.Error())
	}

	return map[string]interface{}{
		"deleted": deleted > 0,
		"key":     key,
		"count":   deleted,
	}, nil
}

func (h *CacheHandler) publishMessage(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	channel, ok := args["channel"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid channel parameter")
	}

	message, ok := args["message"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid message parameter")
	}

	subscribers, err := h.integration.client.Publish(ctx, channel, message).Result()
	if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to publish message", err.Error())
	}

	return map[string]interface{}{
		"published":   true,
		"channel":     channel,
		"message":     message,
		"subscribers": subscribers,
	}, nil
}

func (h *CacheHandler) getKeys(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	pattern := "*"
	if patternValue, exists := args["pattern"]; exists {
		if patternStr, ok := patternValue.(string); ok {
			pattern = patternStr
		}
	}

	keys, err := h.integration.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to get keys", err.Error())
	}

	return map[string]interface{}{
		"pattern": pattern,
		"keys":    keys,
		"count":   len(keys),
	}, nil
}

func (h *CacheHandler) getInfo(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	info, err := h.integration.client.Info(ctx).Result()
	if err != nil {
		return nil, mcp.NewMCPError("redis_error", "Failed to get Redis info", err.Error())
	}

	// Parse basic info
	dbSize, _ := h.integration.client.DBSize(ctx).Result()
	memory, _ := h.integration.client.Info(ctx, "memory").Result()

	return map[string]interface{}{
		"connected": true,
		"db_size":   dbSize,
		"info":      info,
		"memory":    memory,
		"config": map[string]interface{}{
			"addr": h.integration.config.Addr,
			"db":   h.integration.config.DB,
		},
	}, nil
}

func main() {
	// Create Redis integration
	redisConfig := RedisConfig{
		Addr:     "localhost:6379",
		Password: "", // No password for local development
		DB:       0,  // Default DB
		PoolSize: 10,
	}

	redisIntegration := NewRedisIntegration(redisConfig)

	// Test Redis connection
	ctx := context.Background()
	if err := redisIntegration.client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Create MCP server
	s := server.NewServer("Redis Cache MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8080),
	)

	// Register Redis cache tool
	cacheTool := redisIntegration.CreateCacheTool()
	cacheHandler := NewCacheHandler(redisIntegration)

	if err := s.RegisterTool(cacheTool, cacheHandler); err != nil {
		log.Fatalf("Failed to register cache tool: %v", err)
	}

	fmt.Println("🔴 Redis Cache MCP Server starting on :8080")
	fmt.Println()
	fmt.Println("Available operations:")
	fmt.Println("  • set     - Set key-value pair with optional TTL")
	fmt.Println("  • get     - Get value by key")
	fmt.Println("  • delete  - Delete key")
	fmt.Println("  • publish - Publish message to channel")
	fmt.Println("  • keys    - Get keys matching pattern")
	fmt.Println("  • info    - Get Redis server information")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{
      "tool_name": "redis_cache",
      "operation_name": "set",
      "arguments": {
        "key": "user:123",
        "value": "{\"name\":\"John\",\"email\":\"john@example.com\"}",
        "ttl": 3600
      }
    }'`)

	if err := s.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
