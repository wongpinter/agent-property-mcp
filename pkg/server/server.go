package server

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// Server represents an MCP server instance
type Server struct {
	config     *ServerConfig
	httpServer *http.Server

	// Component registries
	tools          map[string]mcp.Tool
	toolHandlers   map[string]mcp.ToolHandler
	prompts        map[string]mcp.Prompt
	promptHandlers map[string]mcp.PromptHandler

	// Managers
	resourceManager *ResourceManager
	executor        *Executor

	// State management
	mu      sync.RWMutex
	started bool
}

// NewServer creates a new MCP server with the given configuration
func NewServer(name, version string, options ...ServerOption) *Server {
	config := DefaultServerConfig(name, version)

	// Apply options
	for _, option := range options {
		option(config)
	}

	return &Server{
		config:          config,
		tools:           make(map[string]mcp.Tool),
		toolHandlers:    make(map[string]mcp.ToolHandler),
		prompts:         make(map[string]mcp.Prompt),
		promptHandlers:  make(map[string]mcp.PromptHandler),
		resourceManager: NewResourceManager(),
		executor:        NewExecutor(DefaultExecutorConfig()),
	}
}

// RegisterTool registers a tool and its handler
func (s *Server) RegisterTool(tool mcp.Tool, handler mcp.ToolHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.config.ToolCapabilities {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "tool capabilities are disabled")
	}

	name := tool.Name()
	if _, exists := s.tools[name]; exists {
		return mcp.NewMCPError(mcp.ErrorCodeAlreadyExists, "tool already registered", name)
	}

	s.tools[name] = tool
	s.toolHandlers[name] = handler
	return nil
}

// RegisterPrompt registers a prompt and its handler
func (s *Server) RegisterPrompt(prompt mcp.Prompt, handler mcp.PromptHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.config.PromptCapabilities {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "prompt capabilities are disabled")
	}

	name := prompt.Name()
	if _, exists := s.prompts[name]; exists {
		return mcp.NewMCPError(mcp.ErrorCodeAlreadyExists, "prompt already registered", name)
	}

	s.prompts[name] = prompt
	s.promptHandlers[name] = handler
	return nil
}

// RegisterResource registers a resource
func (s *Server) RegisterResource(resource mcp.Resource) error {
	name := resource.Name()

	// Get configuration if exists
	var config map[string]string
	if resourceConfig, exists := s.config.Resources[name]; exists {
		config = resourceConfig.Config
	}

	// Register with resource manager
	if err := s.resourceManager.RegisterResource(resource, config); err != nil {
		return err
	}

	// Initialize if configuration exists
	if config != nil {
		if err := s.resourceManager.InitializeResource(name); err != nil {
			return fmt.Errorf("failed to initialize resource %s: %w", name, err)
		}
	}

	return nil
}

// Start starts the HTTP server
func (s *Server) Start(addr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return mcp.ErrServerAlreadyStarted
	}

	if err := s.config.Validate(); err != nil {
		return err
	}

	// Create HTTP server
	mux := http.NewServeMux()
	s.setupRoutes(mux)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	s.started = true

	// Start server in a goroutine
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
		}
	}()

	return nil
}

// Stop stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return mcp.ErrServerNotStarted
	}

	// Shutdown resources
	if err := s.resourceManager.ShutdownAllResources(ctx); err != nil {
		fmt.Printf("Error shutting down resources: %v\n", err)
	}

	// Shutdown HTTP server
	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			return err
		}
	}

	s.started = false
	return nil
}

// GetStatus returns the server status
func (s *Server) GetStatus() mcp.ServerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return mcp.ServerStatus{
		Name:         s.config.Name,
		Version:      s.config.Version,
		Capabilities: s.config.GetCapabilities(),
	}
}

// GetTools returns all registered tools
func (s *Server) GetTools() []mcp.ToolInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tools := make([]mcp.ToolInfo, 0, len(s.tools))
	for _, tool := range s.tools {
		tools = append(tools, mcp.ToolInfo{
			Name:        tool.Name(),
			Description: tool.Description(),
			Operations:  tool.Operations(),
		})
	}
	return tools
}

// GetPrompts returns all registered prompts
func (s *Server) GetPrompts() []mcp.PromptInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	prompts := make([]mcp.PromptInfo, 0, len(s.prompts))
	for _, prompt := range s.prompts {
		prompts = append(prompts, mcp.PromptInfo{
			Name:        prompt.Name(),
			Description: prompt.Description(),
			Arguments:   prompt.Arguments(),
		})
	}
	return prompts
}

// UnregisterTool removes a tool from the registry
func (s *Server) UnregisterTool(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tools[name]; !exists {
		return mcp.NewMCPError(mcp.ErrorCodeToolNotFound, "tool not found", name)
	}

	delete(s.tools, name)
	delete(s.toolHandlers, name)
	return nil
}

// UnregisterPrompt removes a prompt from the registry
func (s *Server) UnregisterPrompt(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.prompts[name]; !exists {
		return mcp.NewMCPError(mcp.ErrorCodePromptNotFound, "prompt not found", name)
	}

	delete(s.prompts, name)
	delete(s.promptHandlers, name)
	return nil
}

// UnregisterResource removes a resource from the registry
func (s *Server) UnregisterResource(name string) error {
	return s.resourceManager.UnregisterResource(name)
}

// GetTool returns a specific tool by name
func (s *Server) GetTool(name string) (mcp.Tool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tool, exists := s.tools[name]
	return tool, exists
}

// GetPrompt returns a specific prompt by name
func (s *Server) GetPrompt(name string) (mcp.Prompt, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	prompt, exists := s.prompts[name]
	return prompt, exists
}

// GetResource returns a specific resource by name
func (s *Server) GetResource(name string) (mcp.Resource, bool) {
	return s.resourceManager.GetResource(name)
}
