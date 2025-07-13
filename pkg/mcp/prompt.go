package mcp

// promptImpl is a concrete implementation of the Prompt interface
type promptImpl struct {
	name        string
	description string
	arguments   []PromptParameter
}

// NewPrompt creates a new Prompt with the given name and options
func NewPrompt(name string, options ...PromptOption) Prompt {
	prompt := &promptImpl{
		name:      name,
		arguments: make([]PromptParameter, 0),
	}
	
	for _, option := range options {
		option(prompt)
	}
	
	return prompt
}

func (p *promptImpl) Name() string {
	return p.name
}

func (p *promptImpl) Description() string {
	return p.description
}

func (p *promptImpl) Arguments() []PromptParameter {
	return p.arguments
}

// PromptOption is a function type for configuring Prompt instances
type PromptOption func(*promptImpl)

// WithPromptDescription sets the prompt description
func WithPromptDescription(description string) PromptOption {
	return func(p *promptImpl) {
		p.description = description
	}
}

// WithArgument adds an argument to the prompt
func WithArgument(name, paramType, description string, required bool, enum ...string) PromptOption {
	return func(p *promptImpl) {
		argument := PromptParameter{
			Name:        name,
			Type:        paramType,
			Description: description,
			Required:    required,
			Enum:        enum,
		}
		p.arguments = append(p.arguments, argument)
	}
}

// WithStringArgument creates a string argument
func WithStringArgument(name, description string, required bool, enum ...string) PromptOption {
	return WithArgument(name, "string", description, required, enum...)
}

// WithNumberArgument creates a number argument
func WithNumberArgument(name, description string, required bool) PromptOption {
	return WithArgument(name, "number", description, required)
}

// WithBooleanArgument creates a boolean argument
func WithBooleanArgument(name, description string, required bool) PromptOption {
	return WithArgument(name, "boolean", description, required)
}

// NewPromptParameter creates a new PromptParameter
func NewPromptParameter(name, paramType, description string, required bool, enum ...string) PromptParameter {
	return PromptParameter{
		Name:        name,
		Type:        paramType,
		Description: description,
		Required:    required,
		Enum:        enum,
	}
}
