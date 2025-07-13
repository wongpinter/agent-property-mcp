package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	
	_ "github.com/mattn/go-sqlite3" // SQLite driver
	
	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// DatabaseResource manages database connections
type DatabaseResource struct {
	*mcp.BaseResource
	db     *sql.DB
	config map[string]string
	mu     sync.RWMutex
}

func NewDatabaseResource(name string) *DatabaseResource {
	return &DatabaseResource{
		BaseResource: mcp.NewBaseResource(name),
	}
}

func (r *DatabaseResource) Initialize(config map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.IsInitialized() {
		return mcp.ErrResourceAlreadyInitialized
	}
	
	// Get database configuration
	dbPath := config["db_path"]
	if dbPath == "" {
		dbPath = ":memory:" // Default to in-memory database
	}
	
	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	
	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}
	
	// Set connection pool settings
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)
	
	// Initialize schema
	if err := r.initializeSchema(db); err != nil {
		db.Close()
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	
	r.db = db
	r.config = make(map[string]string)
	for k, v := range config {
		r.config[k] = v
	}
	
	return r.BaseResource.Initialize(config)
}

func (r *DatabaseResource) Shutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.IsInitialized() {
		return mcp.ErrResourceNotInitialized
	}
	
	if r.db != nil {
		if err := r.db.Close(); err != nil {
			return fmt.Errorf("failed to close database: %w", err)
		}
		r.db = nil
	}
	
	return r.BaseResource.Shutdown()
}

func (r *DatabaseResource) GetDB() *sql.DB {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.db
}

func (r *DatabaseResource) initializeSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		level TEXT NOT NULL,
		message TEXT NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	
	_, err := db.Exec(schema)
	return err
}

// HTTPClientResource manages HTTP client connections
type HTTPClientResource struct {
	*mcp.BaseResource
	client *http.Client
	config map[string]string
	mu     sync.RWMutex
}

func NewHTTPClientResource(name string) *HTTPClientResource {
	return &HTTPClientResource{
		BaseResource: mcp.NewBaseResource(name),
	}
}

func (r *HTTPClientResource) Initialize(config map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.IsInitialized() {
		return mcp.ErrResourceAlreadyInitialized
	}
	
	// Parse timeout configuration
	timeout := 30 * time.Second
	if timeoutStr, exists := config["timeout"]; exists {
		if parsedTimeout, err := time.ParseDuration(timeoutStr); err == nil {
			timeout = parsedTimeout
		}
	}
	
	// Create HTTP client with custom configuration
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}
	
	r.client = client
	r.config = make(map[string]string)
	for k, v := range config {
		r.config[k] = v
	}
	
	return r.BaseResource.Initialize(config)
}

func (r *HTTPClientResource) Shutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.IsInitialized() {
		return mcp.ErrResourceNotInitialized
	}
	
	// Close idle connections
	if r.client != nil && r.client.Transport != nil {
		if transport, ok := r.client.Transport.(*http.Transport); ok {
			transport.CloseIdleConnections()
		}
		r.client = nil
	}
	
	return r.BaseResource.Shutdown()
}

func (r *HTTPClientResource) GetClient() *http.Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.client
}

// ConfigurationResource manages application configuration
type ConfigurationResource struct {
	*mcp.BaseResource
	settings map[string]interface{}
	mu       sync.RWMutex
}

func NewConfigurationResource(name string) *ConfigurationResource {
	return &ConfigurationResource{
		BaseResource: mcp.NewBaseResource(name),
		settings:     make(map[string]interface{}),
	}
}

func (r *ConfigurationResource) Initialize(config map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.IsInitialized() {
		return mcp.ErrResourceAlreadyInitialized
	}
	
	// Load default settings
	r.settings = map[string]interface{}{
		"app_name":        "MCP Resource Example",
		"version":         "1.0.0",
		"debug":           false,
		"max_connections": 100,
		"cache_ttl":       "1h",
		"features": map[string]bool{
			"logging":     true,
			"metrics":     true,
			"rate_limit":  false,
		},
	}
	
	// Override with provided configuration
	for key, value := range config {
		r.settings[key] = value
	}
	
	return r.BaseResource.Initialize(config)
}

func (r *ConfigurationResource) Shutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.IsInitialized() {
		return mcp.ErrResourceNotInitialized
	}
	
	r.settings = make(map[string]interface{})
	return r.BaseResource.Shutdown()
}

func (r *ConfigurationResource) Get(key string) (interface{}, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	value, exists := r.settings[key]
	return value, exists
}

func (r *ConfigurationResource) Set(key string, value interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.settings[key] = value
}

func (r *ConfigurationResource) GetAll() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	result := make(map[string]interface{})
	for k, v := range r.settings {
		result[k] = v
	}
	return result
}

// ResourceManagementTool demonstrates using resources in tools
type ResourceManagementTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewResourceManagementTool() *ResourceManagementTool {
	return &ResourceManagementTool{
		name:        "resource_manager",
		description: "Tool for managing and interacting with shared resources",
		operations: []mcp.Operation{
			{
				Name:        "database_query",
				Description: "Execute a database query",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("query", true, "SQL query to execute"),
					mcp.WithStringParameter("operation", true, "Query operation type", "select", "insert", "update", "delete"),
				},
			},
			{
				Name:        "http_request",
				Description: "Make an HTTP request",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("url", true, "URL to request"),
					mcp.WithStringParameter("method", false, "HTTP method", "GET", "POST", "PUT", "DELETE"),
				},
			},
			{
				Name:        "config_get",
				Description: "Get configuration value",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("key", true, "Configuration key"),
				},
			},
			{
				Name:        "config_set",
				Description: "Set configuration value",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("key", true, "Configuration key"),
					mcp.WithStringParameter("value", true, "Configuration value"),
				},
			},
		},
	}
}

func (t *ResourceManagementTool) Name() string {
	return t.name
}

func (t *ResourceManagementTool) Description() string {
	return t.description
}

func (t *ResourceManagementTool) Operations() []mcp.Operation {
	return t.operations
}

// ResourceManagementHandler handles resource management operations
type ResourceManagementHandler struct {
	server *server.Server
}

func NewResourceManagementHandler(s *server.Server) *ResourceManagementHandler {
	return &ResourceManagementHandler{server: s}
}

func (h *ResourceManagementHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "database_query":
		return h.handleDatabaseQuery(ctx, args)
	case "http_request":
		return h.handleHTTPRequest(ctx, args)
	case "config_get":
		return h.handleConfigGet(args)
	case "config_set":
		return h.handleConfigSet(args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *ResourceManagementHandler) handleDatabaseQuery(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	query, ok := args["query"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "query must be a string")
	}
	
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "operation must be a string")
	}
	
	// Get database resource
	resource, exists := h.server.GetResource("database")
	if !exists {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "database resource not found")
	}
	
	dbResource, ok := resource.(*DatabaseResource)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInternalError, "invalid database resource type")
	}
	
	db := dbResource.GetDB()
	if db == nil {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "database connection not available")
	}
	
	switch operation {
	case "select":
		rows, err := db.QueryContext(ctx, query)
		if err != nil {
			return nil, mcp.NewMCPError("database_error", "query failed", err.Error())
		}
		defer rows.Close()
		
		// Simple result processing (in a real implementation, you'd want more sophisticated handling)
		var results []map[string]interface{}
		columns, _ := rows.Columns()
		
		for rows.Next() {
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}
			
			if err := rows.Scan(valuePtrs...); err != nil {
				continue
			}
			
			row := make(map[string]interface{})
			for i, col := range columns {
				row[col] = values[i]
			}
			results = append(results, row)
		}
		
		return map[string]interface{}{
			"operation": "select",
			"rows":      len(results),
			"data":      results,
		}, nil
		
	case "insert", "update", "delete":
		result, err := db.ExecContext(ctx, query)
		if err != nil {
			return nil, mcp.NewMCPError("database_error", "query failed", err.Error())
		}
		
		rowsAffected, _ := result.RowsAffected()
		lastInsertId, _ := result.LastInsertId()
		
		return map[string]interface{}{
			"operation":      operation,
			"rows_affected":  rowsAffected,
			"last_insert_id": lastInsertId,
		}, nil
		
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid operation", operation)
	}
}

func (h *ResourceManagementHandler) handleHTTPRequest(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	url, ok := args["url"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "url must be a string")
	}
	
	method := "GET"
	if m, exists := args["method"]; exists {
		if methodStr, ok := m.(string); ok {
			method = methodStr
		}
	}
	
	// Get HTTP client resource
	resource, exists := h.server.GetResource("http_client")
	if !exists {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "http_client resource not found")
	}
	
	httpResource, ok := resource.(*HTTPClientResource)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInternalError, "invalid http client resource type")
	}
	
	client := httpResource.GetClient()
	if client == nil {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "http client not available")
	}
	
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, mcp.NewMCPError("http_error", "failed to create request", err.Error())
	}
	
	resp, err := client.Do(req)
	if err != nil {
		return nil, mcp.NewMCPError("http_error", "request failed", err.Error())
	}
	defer resp.Body.Close()
	
	return map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"headers":     resp.Header,
		"url":         url,
		"method":      method,
	}, nil
}

func (h *ResourceManagementHandler) handleConfigGet(args map[string]interface{}) (interface{}, error) {
	key, ok := args["key"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "key must be a string")
	}
	
	// Get configuration resource
	resource, exists := h.server.GetResource("config")
	if !exists {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "config resource not found")
	}
	
	configResource, ok := resource.(*ConfigurationResource)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInternalError, "invalid config resource type")
	}
	
	value, exists := configResource.Get(key)
	if !exists {
		return nil, mcp.NewMCPError("config_not_found", "configuration key not found", key)
	}
	
	return map[string]interface{}{
		"key":   key,
		"value": value,
	}, nil
}

func (h *ResourceManagementHandler) handleConfigSet(args map[string]interface{}) (interface{}, error) {
	key, ok := args["key"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "key must be a string")
	}
	
	value, exists := args["value"]
	if !exists {
		return nil, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "value is required")
	}
	
	// Get configuration resource
	resource, exists := h.server.GetResource("config")
	if !exists {
		return nil, mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "config resource not found")
	}
	
	configResource, ok := resource.(*ConfigurationResource)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInternalError, "invalid config resource type")
	}
	
	configResource.Set(key, value)
	
	return map[string]interface{}{
		"key":     key,
		"value":   value,
		"message": "configuration updated successfully",
	}, nil
}

func main() {
	// Create server
	s := server.NewServer("Resource Management Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8084),
	)
	
	// Create and register resources
	dbResource := NewDatabaseResource("database")
	httpResource := NewHTTPClientResource("http_client")
	configResource := NewConfigurationResource("config")
	
	// Register resources with configuration
	dbConfig := map[string]string{
		"db_path": "./example.db",
	}
	
	httpConfig := map[string]string{
		"timeout": "30s",
	}
	
	configConfig := map[string]string{
		"environment": "development",
	}
	
	if err := s.RegisterResource(dbResource); err != nil {
		log.Fatalf("Failed to register database resource: %v", err)
	}
	
	if err := s.RegisterResource(httpResource); err != nil {
		log.Fatalf("Failed to register HTTP client resource: %v", err)
	}
	
	if err := s.RegisterResource(configResource); err != nil {
		log.Fatalf("Failed to register configuration resource: %v", err)
	}
	
	// Initialize resources manually (in a real app, this might be automatic)
	if err := dbResource.Initialize(dbConfig); err != nil {
		log.Fatalf("Failed to initialize database resource: %v", err)
	}
	
	if err := httpResource.Initialize(httpConfig); err != nil {
		log.Fatalf("Failed to initialize HTTP client resource: %v", err)
	}
	
	if err := configResource.Initialize(configConfig); err != nil {
		log.Fatalf("Failed to initialize configuration resource: %v", err)
	}
	
	// Create and register tool
	resourceTool := NewResourceManagementTool()
	resourceHandler := NewResourceManagementHandler(s)
	
	if err := s.RegisterTool(resourceTool, resourceHandler); err != nil {
		log.Fatalf("Failed to register resource management tool: %v", err)
	}
	
	fmt.Println("Starting Resource Management MCP Server on :8084")
	fmt.Println("Available resources:")
	fmt.Println("  - Database (SQLite)")
	fmt.Println("  - HTTP Client")
	fmt.Println("  - Configuration Manager")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8084/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"resource_manager","operation_name":"config_get","arguments":{"key":"app_name"}}'`)
	
	if err := s.Start(":8084"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	
	// Keep the server running
	select {}
}
