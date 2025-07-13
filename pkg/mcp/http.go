package mcp

// HTTP Request/Response types for the MCP protocol

// ServerStatus represents the server status response
type ServerStatus struct {
	Name         string           `json:"name"`
	Version      string           `json:"version"`
	Capabilities ServerCapability `json:"capabilities"`
}

// ServerCapability represents server capabilities
type ServerCapability struct {
	Tools   bool `json:"tools"`
	Prompts bool `json:"prompts"`
}

// ToolInvokeRequest represents a tool invocation request
type ToolInvokeRequest struct {
	ToolName      string                 `json:"tool_name"`
	OperationName string                 `json:"operation_name"`
	Arguments     map[string]interface{} `json:"arguments"`
}

// PromptInvokeRequest represents a prompt invocation request
type PromptInvokeRequest struct {
	PromptName string                 `json:"prompt_name"`
	Arguments  map[string]interface{} `json:"arguments"`
}

// SuccessResponse represents a successful response
type SuccessResponse struct {
	Status string      `json:"status"`
	Result interface{} `json:"result"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status    string `json:"status"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message"`
}

// ToolListResponse represents the response for listing tools
type ToolListResponse struct {
	Status string     `json:"status"`
	Tools  []ToolInfo `json:"tools"`
}

// ToolInfo represents tool information for listing
type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Operations  []Operation `json:"operations"`
}

// PromptListResponse represents the response for listing prompts
type PromptListResponse struct {
	Status  string       `json:"status"`
	Prompts []PromptInfo `json:"prompts"`
}

// PromptInfo represents prompt information for listing
type PromptInfo struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Arguments   []PromptParameter `json:"arguments"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(result interface{}) *SuccessResponse {
	return &SuccessResponse{
		Status: "success",
		Result: result,
	}
}

// NewErrorResponse creates a new error response
func NewErrorResponse(message string, errorCode ...string) *ErrorResponse {
	resp := &ErrorResponse{
		Status:  "error",
		Message: message,
	}
	if len(errorCode) > 0 {
		resp.ErrorCode = errorCode[0]
	}
	return resp
}

// NewToolListResponse creates a new tool list response
func NewToolListResponse(tools []ToolInfo) *ToolListResponse {
	return &ToolListResponse{
		Status: "success",
		Tools:  tools,
	}
}

// NewPromptListResponse creates a new prompt list response
func NewPromptListResponse(prompts []PromptInfo) *PromptListResponse {
	return &PromptListResponse{
		Status:  "success",
		Prompts: prompts,
	}
}

// Validate validates a ToolInvokeRequest
func (r *ToolInvokeRequest) Validate() error {
	if r.ToolName == "" {
		return NewMCPError(ErrorCodeMissingParameter, "tool_name is required")
	}
	if r.OperationName == "" {
		return NewMCPError(ErrorCodeMissingParameter, "operation_name is required")
	}
	if r.Arguments == nil {
		r.Arguments = make(map[string]interface{})
	}
	return nil
}

// Validate validates a PromptInvokeRequest
func (r *PromptInvokeRequest) Validate() error {
	if r.PromptName == "" {
		return NewMCPError(ErrorCodeMissingParameter, "prompt_name is required")
	}
	if r.Arguments == nil {
		r.Arguments = make(map[string]interface{})
	}
	return nil
}

// HTTPStatus represents HTTP status information
type HTTPStatus struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// RequestMetadata represents metadata about a request
type RequestMetadata struct {
	RequestID string `json:"request_id,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Version   string `json:"version,omitempty"`
}

// ResponseMetadata represents metadata about a response
type ResponseMetadata struct {
	RequestID  string  `json:"request_id,omitempty"`
	Timestamp  int64   `json:"timestamp,omitempty"`
	Duration   float64 `json:"duration_ms,omitempty"`
	ServerInfo string  `json:"server_info,omitempty"`
}

// EnhancedSuccessResponse represents a success response with metadata
type EnhancedSuccessResponse struct {
	Status   string           `json:"status"`
	Result   interface{}      `json:"result"`
	Metadata ResponseMetadata `json:"metadata,omitempty"`
}

// EnhancedErrorResponse represents an error response with metadata
type EnhancedErrorResponse struct {
	Status    string           `json:"status"`
	ErrorCode string           `json:"error_code,omitempty"`
	Message   string           `json:"message"`
	Details   string           `json:"details,omitempty"`
	Metadata  ResponseMetadata `json:"metadata,omitempty"`
}
