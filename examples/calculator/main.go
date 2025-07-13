package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// CalculatorTool implements a comprehensive calculator with multiple operations
type CalculatorTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{
		name:        "calculator",
		description: "A comprehensive calculator tool with arithmetic, trigonometric, and advanced operations",
		operations: []mcp.Operation{
			{
				Name:        "arithmetic",
				Description: "Perform basic arithmetic operations",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("operation", true, "Arithmetic operation", "add", "subtract", "multiply", "divide"),
					mcp.WithNumberParameter("x", true, "First number"),
					mcp.WithNumberParameter("y", true, "Second number"),
				},
			},
			{
				Name:        "power",
				Description: "Calculate power (x^y)",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("base", true, "Base number"),
					mcp.WithNumberParameter("exponent", true, "Exponent"),
				},
			},
			{
				Name:        "sqrt",
				Description: "Calculate square root",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("number", true, "Number to calculate square root"),
				},
			},
			{
				Name:        "trigonometry",
				Description: "Perform trigonometric operations",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("function", true, "Trigonometric function", "sin", "cos", "tan", "asin", "acos", "atan"),
					mcp.WithNumberParameter("angle", true, "Angle in radians"),
				},
			},
			{
				Name:        "logarithm",
				Description: "Calculate logarithm",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("number", true, "Number"),
					mcp.WithNumberParameter("base", false, "Base (default: e for natural log)"),
				},
			},
		},
	}
}

func (c *CalculatorTool) Name() string {
	return c.name
}

func (c *CalculatorTool) Description() string {
	return c.description
}

func (c *CalculatorTool) Operations() []mcp.Operation {
	return c.operations
}

// CalculatorHandler implements the handler for calculator operations
type CalculatorHandler struct{}

func NewCalculatorHandler() *CalculatorHandler {
	return &CalculatorHandler{}
}

func (h *CalculatorHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "arithmetic":
		return h.handleArithmetic(args)
	case "power":
		return h.handlePower(args)
	case "sqrt":
		return h.handleSqrt(args)
	case "trigonometry":
		return h.handleTrigonometry(args)
	case "logarithm":
		return h.handleLogarithm(args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *CalculatorHandler) handleArithmetic(args map[string]interface{}) (interface{}, error) {
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "operation must be a string")
	}

	x, err := h.getNumber(args, "x")
	if err != nil {
		return nil, err
	}

	y, err := h.getNumber(args, "y")
	if err != nil {
		return nil, err
	}

	switch operation {
	case "add":
		return x + y, nil
	case "subtract":
		return x - y, nil
	case "multiply":
		return x * y, nil
	case "divide":
		if y == 0 {
			return nil, mcp.NewMCPError("division_by_zero", "cannot divide by zero")
		}
		return x / y, nil
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid arithmetic operation", operation)
	}
}

func (h *CalculatorHandler) handlePower(args map[string]interface{}) (interface{}, error) {
	base, err := h.getNumber(args, "base")
	if err != nil {
		return nil, err
	}

	exponent, err := h.getNumber(args, "exponent")
	if err != nil {
		return nil, err
	}

	result := math.Pow(base, exponent)
	if math.IsInf(result, 0) {
		return nil, mcp.NewMCPError("overflow", "result is infinite")
	}
	if math.IsNaN(result) {
		return nil, mcp.NewMCPError("invalid_operation", "result is not a number")
	}

	return result, nil
}

func (h *CalculatorHandler) handleSqrt(args map[string]interface{}) (interface{}, error) {
	number, err := h.getNumber(args, "number")
	if err != nil {
		return nil, err
	}

	if number < 0 {
		return nil, mcp.NewMCPError("invalid_input", "cannot calculate square root of negative number")
	}

	return math.Sqrt(number), nil
}

func (h *CalculatorHandler) handleTrigonometry(args map[string]interface{}) (interface{}, error) {
	function, ok := args["function"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "function must be a string")
	}

	angle, err := h.getNumber(args, "angle")
	if err != nil {
		return nil, err
	}

	var result float64
	switch function {
	case "sin":
		result = math.Sin(angle)
	case "cos":
		result = math.Cos(angle)
	case "tan":
		result = math.Tan(angle)
	case "asin":
		if angle < -1 || angle > 1 {
			return nil, mcp.NewMCPError("invalid_input", "asin input must be between -1 and 1")
		}
		result = math.Asin(angle)
	case "acos":
		if angle < -1 || angle > 1 {
			return nil, mcp.NewMCPError("invalid_input", "acos input must be between -1 and 1")
		}
		result = math.Acos(angle)
	case "atan":
		result = math.Atan(angle)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid trigonometric function", function)
	}

	return result, nil
}

func (h *CalculatorHandler) handleLogarithm(args map[string]interface{}) (interface{}, error) {
	number, err := h.getNumber(args, "number")
	if err != nil {
		return nil, err
	}

	if number <= 0 {
		return nil, mcp.NewMCPError("invalid_input", "logarithm input must be positive")
	}

	// Check if base is provided
	if _, exists := args["base"]; exists {
		base, err := h.getNumber(args, "base")
		if err != nil {
			return nil, err
		}
		if base <= 0 || base == 1 {
			return nil, mcp.NewMCPError("invalid_input", "logarithm base must be positive and not equal to 1")
		}
		return math.Log(number) / math.Log(base), nil
	}

	// Natural logarithm
	return math.Log(number), nil
}

func (h *CalculatorHandler) getNumber(args map[string]interface{}, key string) (float64, error) {
	value, exists := args[key]
	if !exists {
		return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing parameter", key)
	}

	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid number format", key)
		}
		return f, nil
	default:
		return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a number", key)
	}
}

func main() {
	// Create server
	s := server.NewServer("Calculator Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8080),
	)

	// Create and register calculator tool
	calculatorTool := NewCalculatorTool()
	calculatorHandler := NewCalculatorHandler()

	if err := s.RegisterTool(calculatorTool, calculatorHandler); err != nil {
		log.Fatalf("Failed to register calculator tool: %v", err)
	}

	fmt.Println("Starting Calculator MCP Server on :8080")
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"calculator","operation_name":"arithmetic","arguments":{"operation":"add","x":10,"y":5}}'`)

	if err := s.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
