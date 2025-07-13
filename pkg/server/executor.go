package server

import (
	"context"
	"fmt"
	"time"
	
	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// ExecutorConfig holds configuration for the handler executor
type ExecutorConfig struct {
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration
}

// Executor handles the execution of tool and prompt handlers
type Executor struct {
	config    ExecutorConfig
	validator *Validator
}

// NewExecutor creates a new executor instance
func NewExecutor(config ExecutorConfig) *Executor {
	return &Executor{
		config:    config,
		validator: NewValidator(),
	}
}

// DefaultExecutorConfig returns a default executor configuration
func DefaultExecutorConfig() ExecutorConfig {
	return ExecutorConfig{
		DefaultTimeout: 30 * time.Second,
		MaxTimeout:     5 * time.Minute,
	}
}

// ExecuteToolOperation executes a tool operation with validation and timeout
func (e *Executor) ExecuteToolOperation(ctx context.Context, tool mcp.Tool, handler mcp.ToolHandler, operationName string, args map[string]interface{}) (interface{}, error) {
	// Find the operation
	var operation *mcp.Operation
	for _, op := range tool.Operations() {
		if op.Name == operationName {
			operation = &op
			break
		}
	}
	
	if operation == nil {
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "operation not found", operationName)
	}
	
	// Validate parameters
	if err := e.validator.ValidateToolParameters(*operation, args); err != nil {
		return nil, err
	}
	
	// Create execution context with timeout
	execCtx, cancel := e.createExecutionContext(ctx)
	defer cancel()
	
	// Execute handler with recovery
	return e.executeWithRecovery(execCtx, func() (interface{}, error) {
		return handler.Handle(execCtx, operationName, args)
	})
}

// ExecutePrompt executes a prompt with validation and timeout
func (e *Executor) ExecutePrompt(ctx context.Context, prompt mcp.Prompt, handler mcp.PromptHandler, args map[string]interface{}) (string, error) {
	// Validate parameters
	if err := e.validator.ValidatePromptParameters(prompt, args); err != nil {
		return "", err
	}
	
	// Create execution context with timeout
	execCtx, cancel := e.createExecutionContext(ctx)
	defer cancel()
	
	// Execute handler with recovery
	result, err := e.executeWithRecovery(execCtx, func() (interface{}, error) {
		return handler.Handle(execCtx, args)
	})
	
	if err != nil {
		return "", err
	}
	
	// Convert result to string
	if str, ok := result.(string); ok {
		return str, nil
	}
	
	return fmt.Sprintf("%v", result), nil
}

// createExecutionContext creates a context with timeout for handler execution
func (e *Executor) createExecutionContext(parentCtx context.Context) (context.Context, context.CancelFunc) {
	// Check if parent context already has a deadline
	if deadline, ok := parentCtx.Deadline(); ok {
		// Use the existing deadline if it's sooner than our default timeout
		maxDeadline := time.Now().Add(e.config.DefaultTimeout)
		if deadline.Before(maxDeadline) {
			return context.WithCancel(parentCtx)
		}
	}
	
	// Create new context with default timeout
	return context.WithTimeout(parentCtx, e.config.DefaultTimeout)
}

// executeWithRecovery executes a function with panic recovery
func (e *Executor) executeWithRecovery(ctx context.Context, fn func() (interface{}, error)) (result interface{}, err error) {
	// Channel to receive the result
	resultChan := make(chan struct {
		result interface{}
		err    error
	}, 1)
	
	// Execute in a goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				resultChan <- struct {
					result interface{}
					err    error
				}{
					result: nil,
					err:    mcp.NewMCPError(mcp.ErrorCodeInternalError, "handler panicked", fmt.Sprintf("%v", r)),
				}
			}
		}()
		
		result, err := fn()
		resultChan <- struct {
			result interface{}
			err    error
		}{result: result, err: err}
	}()
	
	// Wait for result or context cancellation
	select {
	case res := <-resultChan:
		return res.result, res.err
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "handler execution timed out")
		}
		return nil, mcp.NewMCPError(mcp.ErrorCodeInternalError, "handler execution cancelled")
	}
}

// ExecutionMetrics holds metrics about handler execution
type ExecutionMetrics struct {
	StartTime    time.Time
	EndTime      time.Time
	Duration     time.Duration
	Success      bool
	ErrorCode    string
	ErrorMessage string
}

// ExecuteWithMetrics executes a handler and returns execution metrics
func (e *Executor) ExecuteWithMetrics(ctx context.Context, fn func() (interface{}, error)) (interface{}, *ExecutionMetrics, error) {
	metrics := &ExecutionMetrics{
		StartTime: time.Now(),
	}
	
	result, err := e.executeWithRecovery(ctx, fn)
	
	metrics.EndTime = time.Now()
	metrics.Duration = metrics.EndTime.Sub(metrics.StartTime)
	metrics.Success = err == nil
	
	if err != nil {
		if mcpErr, ok := err.(*mcp.MCPError); ok {
			metrics.ErrorCode = mcpErr.Code
			metrics.ErrorMessage = mcpErr.Message
		} else {
			metrics.ErrorCode = mcp.ErrorCodeInternalError
			metrics.ErrorMessage = err.Error()
		}
	}
	
	return result, metrics, err
}

// ValidateAndConvertParameters validates and converts parameters for a tool operation
func (e *Executor) ValidateAndConvertParameters(operation mcp.Operation, args map[string]interface{}) (map[string]interface{}, error) {
	// First validate
	if err := e.validator.ValidateToolParameters(operation, args); err != nil {
		return nil, err
	}
	
	// Then convert types if needed
	converted := make(map[string]interface{})
	for key, value := range args {
		// Find parameter definition
		var paramType string
		for _, param := range operation.Parameters {
			if param.Name == key {
				paramType = param.Type
				break
			}
		}
		
		if paramType != "" {
			convertedValue, err := e.validator.ConvertParameter(key, paramType, value)
			if err != nil {
				return nil, err
			}
			converted[key] = convertedValue
		} else {
			converted[key] = value
		}
	}
	
	return converted, nil
}

// SetTimeout sets a custom timeout for the executor
func (e *Executor) SetTimeout(timeout time.Duration) error {
	if timeout > e.config.MaxTimeout {
		return mcp.NewMCPError(mcp.ErrorCodeValidationError, 
			fmt.Sprintf("timeout cannot exceed maximum of %v", e.config.MaxTimeout))
	}
	e.config.DefaultTimeout = timeout
	return nil
}
