package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// SystemStatusPrompt provides system status information
type SystemStatusPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewSystemStatusPrompt() *SystemStatusPrompt {
	return &SystemStatusPrompt{
		name:        "system_status",
		description: "Get current system status and performance metrics",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("format", "string", "Output format (json, text, detailed)", false, "json", "text", "detailed"),
			mcp.NewPromptParameter("include_memory", "boolean", "Include memory statistics", false),
			mcp.NewPromptParameter("include_goroutines", "boolean", "Include goroutine count", false),
		},
	}
}

func (p *SystemStatusPrompt) Name() string {
	return p.name
}

func (p *SystemStatusPrompt) Description() string {
	return p.description
}

func (p *SystemStatusPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// CurrentTimePrompt provides current time information
type CurrentTimePrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewCurrentTimePrompt() *CurrentTimePrompt {
	return &CurrentTimePrompt{
		name:        "current_time",
		description: "Get current time in various formats",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("format", "string", "Time format", false, "rfc3339", "unix", "human", "iso8601"),
			mcp.NewPromptParameter("timezone", "string", "Timezone (default: UTC)", false),
		},
	}
}

func (p *CurrentTimePrompt) Name() string {
	return p.name
}

func (p *CurrentTimePrompt) Description() string {
	return p.description
}

func (p *CurrentTimePrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// ServerConfigPrompt provides server configuration information
type ServerConfigPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
	serverInfo  map[string]interface{}
}

func NewServerConfigPrompt(serverInfo map[string]interface{}) *ServerConfigPrompt {
	return &ServerConfigPrompt{
		name:        "server_config",
		description: "Get server configuration and runtime information",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("section", "string", "Configuration section", false, "all", "capabilities", "runtime", "environment"),
			mcp.NewPromptParameter("format", "string", "Output format", false, "json", "yaml", "text"),
		},
		serverInfo: serverInfo,
	}
}

func (p *ServerConfigPrompt) Name() string {
	return p.name
}

func (p *ServerConfigPrompt) Description() string {
	return p.description
}

func (p *ServerConfigPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// SystemStatusHandler implements the PromptHandler interface for system status
type SystemStatusHandler struct {
	startTime time.Time
}

func NewSystemStatusHandler() *SystemStatusHandler {
	return &SystemStatusHandler{
		startTime: time.Now(),
	}
}

// CurrentTimeHandler implements the PromptHandler interface for current time
type CurrentTimeHandler struct{}

func NewCurrentTimeHandler() *CurrentTimeHandler {
	return &CurrentTimeHandler{}
}

// ServerConfigHandler implements the PromptHandler interface for server config
type ServerConfigHandler struct {
	serverInfo map[string]interface{}
	startTime  time.Time
}

func NewServerConfigHandler(serverInfo map[string]interface{}) *ServerConfigHandler {
	return &ServerConfigHandler{
		serverInfo: serverInfo,
		startTime:  time.Now(),
	}
}

// Handle implements the PromptHandler interface for SystemStatusHandler
func (h *SystemStatusHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	format := getStringDefault(args, "format", "json")
	includeMemory := getBoolDefault(args, "include_memory", true)
	includeGoroutines := getBoolDefault(args, "include_goroutines", true)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	status := map[string]interface{}{
		"timestamp":  time.Now().Format(time.RFC3339),
		"uptime":     time.Since(h.startTime).String(),
		"go_version": runtime.Version(),
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
		"num_cpu":    runtime.NumCPU(),
	}

	if includeMemory {
		status["memory"] = map[string]interface{}{
			"alloc_mb":       bToMb(m.Alloc),
			"total_alloc_mb": bToMb(m.TotalAlloc),
			"sys_mb":         bToMb(m.Sys),
			"num_gc":         m.NumGC,
		}
	}

	if includeGoroutines {
		status["goroutines"] = runtime.NumGoroutine()
	}

	switch format {
	case "json":
		data, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			return "", mcp.NewMCPError("json_marshal_error", "failed to marshal status to JSON")
		}
		return string(data), nil

	case "text":
		return formatStatusAsText(status), nil

	case "detailed":
		return formatStatusDetailed(status), nil

	default:
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid format", format)
	}
}

// Handle implements the PromptHandler interface for CurrentTimeHandler
func (h *CurrentTimeHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	format := getStringDefault(args, "format", "rfc3339")
	timezone := getStringDefault(args, "timezone", "UTC")

	var loc *time.Location
	var err error

	if timezone == "UTC" {
		loc = time.UTC
	} else {
		loc, err = time.LoadLocation(timezone)
		if err != nil {
			return "", mcp.NewMCPError("invalid_timezone", "invalid timezone", timezone)
		}
	}

	now := time.Now().In(loc)

	switch format {
	case "rfc3339":
		return now.Format(time.RFC3339), nil
	case "unix":
		return fmt.Sprintf("%d", now.Unix()), nil
	case "human":
		return now.Format("Monday, January 2, 2006 at 3:04:05 PM MST"), nil
	case "iso8601":
		return now.Format("2006-01-02T15:04:05Z07:00"), nil
	default:
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid format", format)
	}
}

// Handle implements the PromptHandler interface for ServerConfigHandler
func (h *ServerConfigHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	section := getStringDefault(args, "section", "all")
	format := getStringDefault(args, "format", "json")

	config := make(map[string]interface{})

	switch section {
	case "all":
		config = h.serverInfo
	case "capabilities":
		if caps, exists := h.serverInfo["capabilities"]; exists {
			config["capabilities"] = caps
		}
	case "runtime":
		config["runtime"] = map[string]interface{}{
			"go_version": runtime.Version(),
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
			"num_cpu":    runtime.NumCPU(),
			"uptime":     time.Since(h.startTime).String(),
		}
	case "environment":
		config["environment"] = map[string]interface{}{
			"pid":        fmt.Sprintf("%d", runtime.NumGoroutine()), // Simplified
			"start_time": h.startTime.Format(time.RFC3339),
		}
	default:
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid section", section)
	}

	switch format {
	case "json":
		data, err := json.MarshalIndent(config, "", "  ")
		if err != nil {
			return "", mcp.NewMCPError("json_marshal_error", "failed to marshal config to JSON")
		}
		return string(data), nil
	case "yaml":
		// Simplified YAML-like format
		return formatAsYAML(config), nil
	case "text":
		return formatAsText(config), nil
	default:
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid format", format)
	}
}

// Helper functions
func getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func formatStatusAsText(status map[string]interface{}) string {
	text := "System Status:\n"
	text += fmt.Sprintf("  Timestamp: %v\n", status["timestamp"])
	text += fmt.Sprintf("  Uptime: %v\n", status["uptime"])
	text += fmt.Sprintf("  Go Version: %v\n", status["go_version"])
	text += fmt.Sprintf("  OS: %v\n", status["os"])
	text += fmt.Sprintf("  Architecture: %v\n", status["arch"])
	text += fmt.Sprintf("  CPU Cores: %v\n", status["num_cpu"])

	if memory, exists := status["memory"]; exists {
		text += "  Memory:\n"
		if m, ok := memory.(map[string]interface{}); ok {
			text += fmt.Sprintf("    Allocated: %v MB\n", m["alloc_mb"])
			text += fmt.Sprintf("    Total Allocated: %v MB\n", m["total_alloc_mb"])
			text += fmt.Sprintf("    System: %v MB\n", m["sys_mb"])
			text += fmt.Sprintf("    GC Runs: %v\n", m["num_gc"])
		}
	}

	if goroutines, exists := status["goroutines"]; exists {
		text += fmt.Sprintf("  Goroutines: %v\n", goroutines)
	}

	return text
}

func formatStatusDetailed(status map[string]interface{}) string {
	text := formatStatusAsText(status)
	text += "\nDetailed Information:\n"
	text += "  This server is running the ProperMCP framework\n"
	text += "  Built with Go's high-performance runtime\n"
	text += "  Supports concurrent request processing\n"
	return text
}

func formatAsYAML(data map[string]interface{}) string {
	// Simplified YAML formatting
	result := ""
	for k, v := range data {
		result += fmt.Sprintf("%s: %v\n", k, v)
	}
	return result
}

func formatAsText(data map[string]interface{}) string {
	result := ""
	for k, v := range data {
		result += fmt.Sprintf("%s: %v\n", k, v)
	}
	return result
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}

func main() {
	// Server information
	serverInfo := map[string]interface{}{
		"name":    "Prompts Example Server",
		"version": "1.0.0",
		"capabilities": map[string]bool{
			"tools":   false,
			"prompts": true,
		},
	}

	// Create server
	s := server.NewServer("Prompts Example Server", "1.0.0",
		server.WithToolCapabilities(false),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8082),
	)

	// Create prompts
	systemStatusPrompt := NewSystemStatusPrompt()
	currentTimePrompt := NewCurrentTimePrompt()
	serverConfigPrompt := NewServerConfigPrompt(serverInfo)

	// Create handlers
	systemStatusHandler := NewSystemStatusHandler()
	currentTimeHandler := NewCurrentTimeHandler()
	serverConfigHandler := NewServerConfigHandler(serverInfo)

	// Register prompts with individual handlers
	if err := s.RegisterPrompt(systemStatusPrompt, systemStatusHandler); err != nil {
		log.Fatalf("Failed to register system status prompt: %v", err)
	}

	if err := s.RegisterPrompt(currentTimePrompt, currentTimeHandler); err != nil {
		log.Fatalf("Failed to register current time prompt: %v", err)
	}

	if err := s.RegisterPrompt(serverConfigPrompt, serverConfigHandler); err != nil {
		log.Fatalf("Failed to register server config prompt: %v", err)
	}

	fmt.Println("Starting Prompts MCP Server on :8082")
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/prompts")
	fmt.Println("  POST /mcp/prompts/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8082/mcp/prompts/invoke \
    -H "Content-Type: application/json" \
    -d '{"prompt_name":"system_status","arguments":{"format":"text","include_memory":true}}'`)

	if err := s.Start(":8082"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
