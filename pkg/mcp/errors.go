package mcp

import "errors"

// Common errors used throughout the MCP package
var (
	// Resource errors
	ErrResourceAlreadyInitialized = errors.New("resource is already initialized")
	ErrResourceNotInitialized     = errors.New("resource is not initialized")
	ErrResourceNotFound           = errors.New("resource not found")
	
	// Tool errors
	ErrToolNotFound           = errors.New("tool not found")
	ErrToolAlreadyRegistered  = errors.New("tool is already registered")
	ErrOperationNotFound      = errors.New("operation not found")
	ErrInvalidOperation       = errors.New("invalid operation")
	
	// Prompt errors
	ErrPromptNotFound           = errors.New("prompt not found")
	ErrPromptAlreadyRegistered  = errors.New("prompt is already registered")
	
	// Parameter validation errors
	ErrMissingRequiredParameter = errors.New("missing required parameter")
	ErrInvalidParameterType     = errors.New("invalid parameter type")
	ErrInvalidParameterValue    = errors.New("invalid parameter value")
	ErrParameterOutOfRange      = errors.New("parameter value out of range")
	
	// Server errors
	ErrServerNotStarted       = errors.New("server is not started")
	ErrServerAlreadyStarted   = errors.New("server is already started")
	ErrInvalidConfiguration   = errors.New("invalid configuration")
	
	// Request/Response errors
	ErrInvalidRequest         = errors.New("invalid request")
	ErrInvalidResponse        = errors.New("invalid response")
	ErrRequestTimeout         = errors.New("request timeout")
	ErrInternalServerError    = errors.New("internal server error")
)

// MCPError represents a structured error with additional context
type MCPError struct {
	Code    string `json:"error_code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *MCPError) Error() string {
	if e.Details != "" {
		return e.Message + ": " + e.Details
	}
	return e.Message
}

// NewMCPError creates a new MCPError
func NewMCPError(code, message string, details ...string) *MCPError {
	err := &MCPError{
		Code:    code,
		Message: message,
	}
	if len(details) > 0 {
		err.Details = details[0]
	}
	return err
}

// Common error codes
const (
	ErrorCodeToolNotFound           = "tool_not_found"
	ErrorCodePromptNotFound         = "prompt_not_found"
	ErrorCodeResourceNotFound       = "resource_not_found"
	ErrorCodeMissingParameter       = "missing_parameter"
	ErrorCodeInvalidParameter       = "invalid_parameter"
	ErrorCodeOperationNotFound      = "operation_not_found"
	ErrorCodeInternalError          = "internal_error"
	ErrorCodeValidationError        = "validation_error"
	ErrorCodeTimeout                = "timeout"
	ErrorCodeAlreadyExists          = "already_exists"
)
