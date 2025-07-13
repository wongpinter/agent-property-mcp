package mcp

import "context"

// ToolParameter defines an input parameter for an Operation.
type ToolParameter struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // e.g., "string", "number", "boolean"
	Description string   `json:"description"`
	Required    bool     `json:"required"`
	Enum        []string `json:"enum,omitempty"` // Optional: for restricted value sets
}

// Operation describes a specific function within a Tool.
type Operation struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  []ToolParameter `json:"parameters"`
}

// PromptParameter defines an input parameter for a Prompt.
type PromptParameter struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Required    bool     `json:"required"`
	Enum        []string `json:"enum,omitempty"`
}

// Tool defines the contract for a self-contained functional unit.
type Tool interface {
	// Name returns the unique, machine-readable name of the tool (e.g., "calculator").
	Name() string
	// Description provides a human-readable summary of the tool's purpose.
	Description() string
	// Operations lists all the functions this tool can perform.
	Operations() []Operation
}

// ToolHandler implements the execution logic for a Tool's operations.
type ToolHandler interface {
	// Handle executes a specific operation.
	// - ctx: for managing deadlines and cancellation.
	// - operation: the name of the operation to execute.
	// - args: a map of parameter names to their values.
	// - returns the result of the operation or an error.
	Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error)
}

// Prompt defines the contract for a data retrieval component.
type Prompt interface {
	// Name returns the unique, machine-readable name of the prompt (e.g., "current-time").
	Name() string
	// Description provides a human-readable summary of what the prompt returns.
	Description() string
	// Arguments lists the parameters the prompt accepts.
	Arguments() []PromptParameter
}

// PromptHandler implements the execution logic for a Prompt.
type PromptHandler interface {
	// Handle executes the prompt's logic.
	// - ctx: for managing deadlines and cancellation.
	// - args: a map of argument names to their values.
	// - returns the resulting string or an error.
	Handle(ctx context.Context, args map[string]interface{}) (string, error)
}

// Resource defines the contract for a shared, manageable component.
type Resource interface {
	// Name returns the unique name of the resource (e.g., "main-database").
	Name() string
	// Initialize sets up the resource (e.g., opens a DB connection).
	// It receives a configuration map for setup.
	Initialize(config map[string]string) error
	// Shutdown gracefully terminates the resource (e.g., closes connections).
	Shutdown() error
}
