package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// ResourceManager manages the lifecycle of resources
type ResourceManager struct {
	resources map[string]mcp.Resource
	configs   map[string]map[string]string
	states    map[string]ResourceState
	mu        sync.RWMutex

	// Lifecycle hooks
	onInitialize func(name string, resource mcp.Resource) error
	onShutdown   func(name string, resource mcp.Resource) error
}

// ResourceState represents the state of a resource
type ResourceState struct {
	Name         string
	Initialized  bool
	InitTime     time.Time
	ShutdownTime time.Time
	ErrorCount   int
	LastError    error
}

// NewResourceManager creates a new resource manager
func NewResourceManager() *ResourceManager {
	return &ResourceManager{
		resources: make(map[string]mcp.Resource),
		configs:   make(map[string]map[string]string),
		states:    make(map[string]ResourceState),
	}
}

// RegisterResource registers a resource with its configuration
func (rm *ResourceManager) RegisterResource(resource mcp.Resource, config map[string]string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	name := resource.Name()
	if _, exists := rm.resources[name]; exists {
		return mcp.NewMCPError(mcp.ErrorCodeAlreadyExists, "resource already registered", name)
	}

	rm.resources[name] = resource
	rm.configs[name] = copyConfig(config)
	rm.states[name] = ResourceState{
		Name:        name,
		Initialized: false,
	}

	return nil
}

// InitializeResource initializes a specific resource
func (rm *ResourceManager) InitializeResource(name string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	resource, exists := rm.resources[name]
	if !exists {
		return mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "resource not found", name)
	}

	state := rm.states[name]
	if state.Initialized {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, "resource already initialized", name)
	}

	config := rm.configs[name]

	// Call pre-initialization hook
	if rm.onInitialize != nil {
		if err := rm.onInitialize(name, resource); err != nil {
			return fmt.Errorf("pre-initialization hook failed: %w", err)
		}
	}

	// Initialize the resource
	if err := resource.Initialize(config); err != nil {
		state.ErrorCount++
		state.LastError = err
		rm.states[name] = state
		return fmt.Errorf("failed to initialize resource %s: %w", name, err)
	}

	// Update state
	state.Initialized = true
	state.InitTime = time.Now()
	state.LastError = nil
	rm.states[name] = state

	return nil
}

// InitializeAllResources initializes all registered resources
func (rm *ResourceManager) InitializeAllResources() error {
	rm.mu.RLock()
	names := make([]string, 0, len(rm.resources))
	for name := range rm.resources {
		names = append(names, name)
	}
	rm.mu.RUnlock()

	var errors []error
	for _, name := range names {
		if err := rm.InitializeResource(name); err != nil {
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to initialize %d resources: %v", len(errors), errors)
	}

	return nil
}

// ShutdownResource shuts down a specific resource
func (rm *ResourceManager) ShutdownResource(name string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	resource, exists := rm.resources[name]
	if !exists {
		return mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "resource not found", name)
	}

	state := rm.states[name]
	if !state.Initialized {
		return nil // Already shut down
	}

	// Call pre-shutdown hook
	if rm.onShutdown != nil {
		if err := rm.onShutdown(name, resource); err != nil {
			return fmt.Errorf("pre-shutdown hook failed: %w", err)
		}
	}

	// Shutdown the resource
	if err := resource.Shutdown(); err != nil {
		state.ErrorCount++
		state.LastError = err
		rm.states[name] = state
		return fmt.Errorf("failed to shutdown resource %s: %w", name, err)
	}

	// Update state
	state.Initialized = false
	state.ShutdownTime = time.Now()
	state.LastError = nil
	rm.states[name] = state

	return nil
}

// ShutdownAllResources shuts down all initialized resources
func (rm *ResourceManager) ShutdownAllResources(ctx context.Context) error {
	rm.mu.RLock()
	names := make([]string, 0, len(rm.resources))
	for name := range rm.resources {
		if state := rm.states[name]; state.Initialized {
			names = append(names, name)
		}
	}
	rm.mu.RUnlock()

	// Shutdown resources in reverse order of initialization
	var errors []error
	for i := len(names) - 1; i >= 0; i-- {
		select {
		case <-ctx.Done():
			return fmt.Errorf("shutdown cancelled: %w", ctx.Err())
		default:
			if err := rm.ShutdownResource(names[i]); err != nil {
				errors = append(errors, err)
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to shutdown %d resources: %v", len(errors), errors)
	}

	return nil
}

// GetResource returns a resource by name
func (rm *ResourceManager) GetResource(name string) (mcp.Resource, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	resource, exists := rm.resources[name]
	return resource, exists
}

// GetResourceState returns the state of a resource
func (rm *ResourceManager) GetResourceState(name string) (ResourceState, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	state, exists := rm.states[name]
	return state, exists
}

// ListResources returns all registered resource names
func (rm *ResourceManager) ListResources() []string {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	names := make([]string, 0, len(rm.resources))
	for name := range rm.resources {
		names = append(names, name)
	}
	return names
}

// GetResourceStates returns the states of all resources
func (rm *ResourceManager) GetResourceStates() map[string]ResourceState {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	states := make(map[string]ResourceState)
	for name, state := range rm.states {
		states[name] = state
	}
	return states
}

// SetInitializationHook sets a hook to be called before resource initialization
func (rm *ResourceManager) SetInitializationHook(hook func(name string, resource mcp.Resource) error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.onInitialize = hook
}

// SetShutdownHook sets a hook to be called before resource shutdown
func (rm *ResourceManager) SetShutdownHook(hook func(name string, resource mcp.Resource) error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.onShutdown = hook
}

// UnregisterResource removes a resource from the manager
func (rm *ResourceManager) UnregisterResource(name string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	resource, exists := rm.resources[name]
	if !exists {
		return mcp.NewMCPError(mcp.ErrorCodeResourceNotFound, "resource not found", name)
	}

	// Shutdown if initialized
	state := rm.states[name]
	if state.Initialized {
		if err := resource.Shutdown(); err != nil {
			return fmt.Errorf("failed to shutdown resource before unregistering: %w", err)
		}
	}

	delete(rm.resources, name)
	delete(rm.configs, name)
	delete(rm.states, name)

	return nil
}

// HealthCheck performs a health check on all resources
func (rm *ResourceManager) HealthCheck() map[string]bool {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	health := make(map[string]bool)
	for name, state := range rm.states {
		health[name] = state.Initialized && state.LastError == nil
	}
	return health
}

// copyConfig creates a deep copy of a configuration map
func copyConfig(config map[string]string) map[string]string {
	if config == nil {
		return nil
	}

	copy := make(map[string]string)
	for k, v := range config {
		copy[k] = v
	}
	return copy
}
