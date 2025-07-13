package server

import (
	"time"
	
	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// ServerConfig holds the configuration for an MCP server
type ServerConfig struct {
	Name    string
	Version string
	
	// Capabilities
	ToolCapabilities   bool
	PromptCapabilities bool
	
	// HTTP Configuration
	Host string
	Port int
	
	// Timeouts
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	
	// Resources
	Resources map[string]ResourceConfig
}

// ResourceConfig holds configuration for a resource
type ResourceConfig struct {
	Name   string
	Config map[string]string
}

// ServerOption is a function type for configuring Server instances
type ServerOption func(*ServerConfig)

// WithToolCapabilities enables or disables tool capabilities
func WithToolCapabilities(enabled bool) ServerOption {
	return func(config *ServerConfig) {
		config.ToolCapabilities = enabled
	}
}

// WithPromptCapabilities enables or disables prompt capabilities
func WithPromptCapabilities(enabled bool) ServerOption {
	return func(config *ServerConfig) {
		config.PromptCapabilities = enabled
	}
}

// WithHost sets the server host
func WithHost(host string) ServerOption {
	return func(config *ServerConfig) {
		config.Host = host
	}
}

// WithPort sets the server port
func WithPort(port int) ServerOption {
	return func(config *ServerConfig) {
		config.Port = port
	}
}

// WithTimeouts sets the server timeouts
func WithTimeouts(read, write, idle time.Duration) ServerOption {
	return func(config *ServerConfig) {
		config.ReadTimeout = read
		config.WriteTimeout = write
		config.IdleTimeout = idle
	}
}

// WithResource adds a resource configuration
func WithResource(resource mcp.Resource, config map[string]string) ServerOption {
	return func(serverConfig *ServerConfig) {
		if serverConfig.Resources == nil {
			serverConfig.Resources = make(map[string]ResourceConfig)
		}
		serverConfig.Resources[resource.Name()] = ResourceConfig{
			Name:   resource.Name(),
			Config: config,
		}
	}
}

// DefaultServerConfig returns a default server configuration
func DefaultServerConfig(name, version string) *ServerConfig {
	return &ServerConfig{
		Name:               name,
		Version:            version,
		ToolCapabilities:   true,
		PromptCapabilities: true,
		Host:               "localhost",
		Port:               8080,
		ReadTimeout:        30 * time.Second,
		WriteTimeout:       30 * time.Second,
		IdleTimeout:        60 * time.Second,
		Resources:          make(map[string]ResourceConfig),
	}
}

// Validate validates the server configuration
func (c *ServerConfig) Validate() error {
	if c.Name == "" {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "server name is required")
	}
	if c.Version == "" {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "server version is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "invalid port number")
	}
	return nil
}

// GetCapabilities returns the server capabilities
func (c *ServerConfig) GetCapabilities() mcp.ServerCapability {
	return mcp.ServerCapability{
		Tools:   c.ToolCapabilities,
		Prompts: c.PromptCapabilities,
	}
}
