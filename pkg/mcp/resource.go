package mcp

import "sync"

// resourceImpl is a concrete implementation of the Resource interface
type resourceImpl struct {
	name        string
	initialized bool
	mu          sync.RWMutex
	config      map[string]string
}

// NewResource creates a new Resource with the given name
func NewResource(name string) Resource {
	return &resourceImpl{
		name:   name,
		config: make(map[string]string),
	}
}

func (r *resourceImpl) Name() string {
	return r.name
}

func (r *resourceImpl) Initialize(config map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.initialized {
		return ErrResourceAlreadyInitialized
	}
	
	// Copy configuration
	r.config = make(map[string]string)
	for k, v := range config {
		r.config[k] = v
	}
	
	r.initialized = true
	return nil
}

func (r *resourceImpl) Shutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.initialized {
		return ErrResourceNotInitialized
	}
	
	r.initialized = false
	r.config = make(map[string]string)
	return nil
}

// IsInitialized returns whether the resource is initialized
func (r *resourceImpl) IsInitialized() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.initialized
}

// GetConfig returns a copy of the resource configuration
func (r *resourceImpl) GetConfig() map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	config := make(map[string]string)
	for k, v := range r.config {
		config[k] = v
	}
	return config
}

// BaseResource provides a base implementation that other resources can embed
type BaseResource struct {
	*resourceImpl
}

// NewBaseResource creates a new BaseResource
func NewBaseResource(name string) *BaseResource {
	return &BaseResource{
		resourceImpl: &resourceImpl{
			name:   name,
			config: make(map[string]string),
		},
	}
}
