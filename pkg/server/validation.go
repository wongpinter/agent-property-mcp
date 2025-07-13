package server

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// Validator handles parameter validation for tools and prompts
type Validator struct{}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateToolParameters validates parameters for a tool operation
func (v *Validator) ValidateToolParameters(operation mcp.Operation, args map[string]interface{}) error {
	for _, param := range operation.Parameters {
		if err := v.validateParameter(param.Name, param.Type, param.Required, param.Enum, args); err != nil {
			return err
		}
	}
	return nil
}

// ValidatePromptParameters validates parameters for a prompt
func (v *Validator) ValidatePromptParameters(prompt mcp.Prompt, args map[string]interface{}) error {
	for _, param := range prompt.Arguments() {
		if err := v.validateParameter(param.Name, param.Type, param.Required, param.Enum, args); err != nil {
			return err
		}
	}
	return nil
}

// validateParameter validates a single parameter
func (v *Validator) validateParameter(name, paramType string, required bool, enum []string, args map[string]interface{}) error {
	value, exists := args[name]

	// Check if required parameter is missing
	if required && !exists {
		return mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing required parameter", name)
	}

	// If parameter is not provided and not required, skip validation
	if !exists {
		return nil
	}

	// Validate type
	if err := v.validateType(name, paramType, value); err != nil {
		return err
	}

	// Validate enum if specified
	if len(enum) > 0 {
		if err := v.validateEnum(name, enum, value); err != nil {
			return err
		}
	}

	return nil
}

// validateType validates the type of a parameter value
func (v *Validator) validateType(name, expectedType string, value interface{}) error {
	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
				fmt.Sprintf("parameter '%s' must be a string", name))
		}
	case "number":
		if err := v.validateNumber(name, value); err != nil {
			return err
		}
	case "integer":
		if err := v.validateInteger(name, value); err != nil {
			return err
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
				fmt.Sprintf("parameter '%s' must be a boolean", name))
		}
	case "array":
		if !v.isArray(value) {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
				fmt.Sprintf("parameter '%s' must be an array", name))
		}
	case "object":
		if !v.isObject(value) {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
				fmt.Sprintf("parameter '%s' must be an object", name))
		}
	default:
		return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("unsupported parameter type '%s' for parameter '%s'", expectedType, name))
	}
	return nil
}

// validateNumber validates that a value is a number (int or float)
func (v *Validator) validateNumber(name string, value interface{}) error {
	switch value := value.(type) {
	case int, int8, int16, int32, int64:
		return nil
	case uint, uint8, uint16, uint32, uint64:
		return nil
	case float32, float64:
		return nil
	case string:
		// Try to parse string as number
		if str := value; str != "" {
			if _, err := strconv.ParseFloat(str, 64); err != nil {
				return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
					fmt.Sprintf("parameter '%s' must be a valid number", name))
			}
		}
		return nil
	default:
		return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("parameter '%s' must be a number", name))
	}
}

// validateInteger validates that a value is an integer
func (v *Validator) validateInteger(name string, value interface{}) error {
	switch value := value.(type) {
	case int, int8, int16, int32, int64:
		return nil
	case uint, uint8, uint16, uint32, uint64:
		return nil
	case float32, float64:
		// Check if float is actually an integer
		if f, ok := value.(float64); ok {
			if f != float64(int64(f)) {
				return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
					fmt.Sprintf("parameter '%s' must be an integer", name))
			}
		}
		return nil
	case string:
		// Try to parse string as integer
		if str := value; str != "" {
			if _, err := strconv.ParseInt(str, 10, 64); err != nil {
				return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
					fmt.Sprintf("parameter '%s' must be a valid integer", name))
			}
		}
		return nil
	default:
		return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("parameter '%s' must be an integer", name))
	}
}

// validateEnum validates that a value is in the allowed enum values
func (v *Validator) validateEnum(name string, enum []string, value interface{}) error {
	strValue := fmt.Sprintf("%v", value)
	for _, allowed := range enum {
		if strValue == allowed {
			return nil
		}
	}
	return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
		fmt.Sprintf("parameter '%s' must be one of: %s", name, strings.Join(enum, ", ")))
}

// isArray checks if a value is an array or slice
func (v *Validator) isArray(value interface{}) bool {
	if value == nil {
		return false
	}
	rv := reflect.ValueOf(value)
	return rv.Kind() == reflect.Array || rv.Kind() == reflect.Slice
}

// isObject checks if a value is an object (map or struct)
func (v *Validator) isObject(value interface{}) bool {
	if value == nil {
		return false
	}
	rv := reflect.ValueOf(value)
	return rv.Kind() == reflect.Map || rv.Kind() == reflect.Struct
}

// ConvertParameter converts a parameter value to the expected type
func (v *Validator) ConvertParameter(name, expectedType string, value interface{}) (interface{}, error) {
	switch expectedType {
	case "string":
		return fmt.Sprintf("%v", value), nil
	case "number", "integer":
		return v.convertToNumber(name, value)
	case "boolean":
		return v.convertToBoolean(name, value)
	default:
		return value, nil
	}
}

// convertToNumber converts a value to a number
func (v *Validator) convertToNumber(name string, value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, nil
		}
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("cannot convert parameter '%s' to number", name))
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return value, nil
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("cannot convert parameter '%s' to number", name))
	}
}

// convertToBoolean converts a value to a boolean
func (v *Validator) convertToBoolean(name string, value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return b, nil
		}
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("cannot convert parameter '%s' to boolean", name))
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter,
			fmt.Sprintf("cannot convert parameter '%s' to boolean", name))
	}
}
