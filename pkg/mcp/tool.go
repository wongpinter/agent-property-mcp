package mcp

// toolImpl is a concrete implementation of the Tool interface
type toolImpl struct {
	name        string
	description string
	operations  []Operation
}

// NewTool creates a new Tool with the given name and options
func NewTool(name string, options ...ToolOption) Tool {
	tool := &toolImpl{
		name:       name,
		operations: make([]Operation, 0),
	}
	
	for _, option := range options {
		option(tool)
	}
	
	return tool
}

func (t *toolImpl) Name() string {
	return t.name
}

func (t *toolImpl) Description() string {
	return t.description
}

func (t *toolImpl) Operations() []Operation {
	return t.operations
}

// ToolOption is a function type for configuring Tool instances
type ToolOption func(*toolImpl)

// WithDescription sets the tool description
func WithDescription(description string) ToolOption {
	return func(t *toolImpl) {
		t.description = description
	}
}

// WithOperation adds an operation to the tool
func WithOperation(name, description string, parameters ...ToolParameter) ToolOption {
	return func(t *toolImpl) {
		operation := Operation{
			Name:        name,
			Description: description,
			Parameters:  parameters,
		}
		t.operations = append(t.operations, operation)
	}
}

// WithStringParameter creates a string parameter
func WithStringParameter(name string, required bool, description string, enum ...string) ToolParameter {
	return ToolParameter{
		Name:        name,
		Type:        "string",
		Description: description,
		Required:    required,
		Enum:        enum,
	}
}

// WithNumberParameter creates a number parameter
func WithNumberParameter(name string, required bool, description string) ToolParameter {
	return ToolParameter{
		Name:        name,
		Type:        "number",
		Description: description,
		Required:    required,
	}
}

// WithBooleanParameter creates a boolean parameter
func WithBooleanParameter(name string, required bool, description string) ToolParameter {
	return ToolParameter{
		Name:        name,
		Type:        "boolean",
		Description: description,
		Required:    required,
	}
}

// NewOperation creates a new Operation
func NewOperation(name, description string, parameters ...ToolParameter) Operation {
	return Operation{
		Name:        name,
		Description: description,
		Parameters:  parameters,
	}
}
