package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// SmartOrchestrationTool demonstrates intelligent tool orchestration
type SmartOrchestrationTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewSmartOrchestrationTool() *SmartOrchestrationTool {
	return &SmartOrchestrationTool{
		name:        "smart_orchestrator",
		description: "Intelligent tool orchestration that automatically gathers prerequisite data",
		operations: []mcp.Operation{
			{
				Name:        "create_user_report",
				Description: "Create a comprehensive user report by orchestrating multiple data sources",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("user_id", true, "User ID to generate report for"),
					mcp.WithStringParameter("report_type", false, "Type of report", "basic", "detailed", "comprehensive"),
					mcp.WithBooleanParameter("include_analytics", false, "Include user analytics data"),
				},
			},
			{
				Name:        "process_order",
				Description: "Process an order by checking inventory, user status, and payment",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to process"),
					mcp.WithBooleanParameter("force_process", false, "Force processing even if checks fail"),
				},
			},
			{
				Name:        "smart_recommendation",
				Description: "Generate smart recommendations based on user behavior and preferences",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("user_id", true, "User ID for recommendations"),
					mcp.WithStringParameter("category", false, "Product category filter"),
					mcp.WithNumberParameter("limit", false, "Maximum number of recommendations"),
				},
			},
		},
	}
}

func (t *SmartOrchestrationTool) Name() string {
	return t.name
}

func (t *SmartOrchestrationTool) Description() string {
	return t.description
}

func (t *SmartOrchestrationTool) Operations() []mcp.Operation {
	return t.operations
}

// DataCheckPrompt helps determine what data is needed for operations
type DataCheckPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewDataCheckPrompt() *DataCheckPrompt {
	return &DataCheckPrompt{
		name:        "data_requirements_check",
		description: "Analyze operation requirements and determine what prerequisite data needs to be gathered",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("operation", "string", "Operation to analyze", true),
			mcp.NewPromptParameter("parameters", "string", "JSON string of operation parameters", true),
			mcp.NewPromptParameter("context", "string", "Additional context information", false),
		},
	}
}

func (p *DataCheckPrompt) Name() string {
	return p.name
}

func (p *DataCheckPrompt) Description() string {
	return p.description
}

func (p *DataCheckPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// OrchestrationPlanPrompt generates execution plans
type OrchestrationPlanPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewOrchestrationPlanPrompt() *OrchestrationPlanPrompt {
	return &OrchestrationPlanPrompt{
		name:        "orchestration_plan",
		description: "Generate a step-by-step execution plan for complex operations",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("operation", "string", "Main operation to execute", true),
			mcp.NewPromptParameter("available_data", "string", "JSON string of currently available data", true),
			mcp.NewPromptParameter("required_data", "string", "JSON string of required data", true),
		},
	}
}

func (p *OrchestrationPlanPrompt) Name() string {
	return p.name
}

func (p *OrchestrationPlanPrompt) Description() string {
	return p.description
}

func (p *OrchestrationPlanPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// SmartOrchestrationHandler implements intelligent orchestration logic
type SmartOrchestrationHandler struct {
	server    *server.Server
	dataCache map[string]interface{}
	toolCalls []string // Track tool calls for demonstration
}

func NewSmartOrchestrationHandler(s *server.Server) *SmartOrchestrationHandler {
	return &SmartOrchestrationHandler{
		server:    s,
		dataCache: make(map[string]interface{}),
		toolCalls: make([]string, 0),
	}
}

func (h *SmartOrchestrationHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "create_user_report":
		return h.createUserReport(ctx, args)
	case "process_order":
		return h.processOrder(ctx, args)
	case "smart_recommendation":
		return h.smartRecommendation(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *SmartOrchestrationHandler) createUserReport(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getString(args, "user_id")
	if err != nil {
		return nil, err
	}

	reportType := h.getStringDefault(args, "report_type", "basic")
	includeAnalytics := h.getBoolDefault(args, "include_analytics", false)

	// Step 1: Use prompt to determine what data we need
	requiredData, err := h.checkDataRequirements(ctx, "create_user_report", args)
	if err != nil {
		return nil, err
	}

	// Step 2: Gather required data by calling appropriate tools
	userData, err := h.gatherUserData(ctx, userID, requiredData)
	if err != nil {
		return nil, err
	}

	// Step 3: Generate orchestration plan
	plan, err := h.generateOrchestrationPlan(ctx, "create_user_report", userData, requiredData)
	if err != nil {
		return nil, err
	}

	// Step 4: Execute the plan and compile report
	report := h.compileUserReport(userData, reportType, includeAnalytics)

	return map[string]interface{}{
		"user_id":            userID,
		"report_type":        reportType,
		"report":             report,
		"data_sources":       h.toolCalls,
		"orchestration_plan": plan,
		"generated_at":       time.Now().Format(time.RFC3339),
	}, nil
}

func (h *SmartOrchestrationHandler) processOrder(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	forceProcess := h.getBoolDefault(args, "force_process", false)

	// Step 1: Check what data we need for order processing
	requiredData, err := h.checkDataRequirements(ctx, "process_order", args)
	if err != nil {
		return nil, err
	}

	// Step 2: Gather order-related data
	orderData, err := h.gatherOrderData(ctx, orderID, requiredData)
	if err != nil {
		return nil, err
	}

	// Step 3: Perform validation checks
	validationResults := h.performOrderValidation(orderData)

	// Step 4: Decide whether to proceed
	canProcess := validationResults["all_checks_passed"].(bool) || forceProcess

	result := map[string]interface{}{
		"order_id":           orderID,
		"can_process":        canProcess,
		"validation_results": validationResults,
		"data_sources":       h.toolCalls,
		"processed_at":       time.Now().Format(time.RFC3339),
	}

	if canProcess {
		result["status"] = "processed"
		result["message"] = "Order processed successfully"
	} else {
		result["status"] = "failed"
		result["message"] = "Order validation failed"
	}

	return result, nil
}

func (h *SmartOrchestrationHandler) smartRecommendation(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getString(args, "user_id")
	if err != nil {
		return nil, err
	}

	category := h.getStringDefault(args, "category", "")
	limit := int(h.getNumberDefault(args, "limit", 5))

	// Step 1: Determine what user data we need for recommendations
	requiredData, err := h.checkDataRequirements(ctx, "smart_recommendation", args)
	if err != nil {
		return nil, err
	}

	// Step 2: Gather user behavior and preference data
	userData, err := h.gatherUserData(ctx, userID, requiredData)
	if err != nil {
		return nil, err
	}

	// Step 3: Generate recommendations based on gathered data
	recommendations := h.generateRecommendations(userData, category, limit)

	return map[string]interface{}{
		"user_id":         userID,
		"category":        category,
		"recommendations": recommendations,
		"data_sources":    h.toolCalls,
		"generated_at":    time.Now().Format(time.RFC3339),
	}, nil
}

// Helper methods for orchestration

func (h *SmartOrchestrationHandler) checkDataRequirements(ctx context.Context, operation string, args map[string]interface{}) (map[string]interface{}, error) {
	// Simulate calling the data requirements check prompt
	h.toolCalls = append(h.toolCalls, "data_requirements_check_prompt")

	// Mock response based on operation type
	requirements := map[string]interface{}{
		"create_user_report": map[string]interface{}{
			"user_profile":     true,
			"user_activity":    true,
			"user_analytics":   true,
			"user_preferences": true,
		},
		"process_order": map[string]interface{}{
			"order_details":   true,
			"inventory_check": true,
			"user_status":     true,
			"payment_info":    true,
		},
		"smart_recommendation": map[string]interface{}{
			"user_profile":     true,
			"purchase_history": true,
			"browsing_history": true,
			"user_preferences": true,
		},
	}

	return requirements[operation].(map[string]interface{}), nil
}

func (h *SmartOrchestrationHandler) generateOrchestrationPlan(ctx context.Context, operation string, availableData, requiredData map[string]interface{}) ([]string, error) {
	// Simulate calling the orchestration plan prompt
	h.toolCalls = append(h.toolCalls, "orchestration_plan_prompt")

	// Generate a mock execution plan
	plan := []string{
		"1. Validate input parameters",
		"2. Check data cache for existing information",
		"3. Identify missing data requirements",
		"4. Execute prerequisite tool calls",
		"5. Aggregate and validate collected data",
		"6. Execute main operation logic",
		"7. Format and return results",
	}

	return plan, nil
}

func (h *SmartOrchestrationHandler) gatherUserData(ctx context.Context, userID string, requirements map[string]interface{}) (map[string]interface{}, error) {
	userData := make(map[string]interface{})

	// Simulate calling various tools to gather data
	if requirements["user_profile"].(bool) {
		h.toolCalls = append(h.toolCalls, "user_service.get_profile")
		userData["profile"] = map[string]interface{}{
			"id":    userID,
			"name":  "John Doe",
			"email": "john@example.com",
			"tier":  "premium",
		}
	}

	if requirements["user_activity"].(bool) {
		h.toolCalls = append(h.toolCalls, "analytics_service.get_activity")
		userData["activity"] = map[string]interface{}{
			"last_login":    "2024-01-15T10:30:00Z",
			"session_count": 45,
			"avg_session":   "15m",
		}
	}

	if requirements["user_analytics"].(bool) {
		h.toolCalls = append(h.toolCalls, "analytics_service.get_metrics")
		userData["analytics"] = map[string]interface{}{
			"engagement_score": 8.5,
			"conversion_rate":  0.12,
			"lifetime_value":   1250.00,
		}
	}

	if requirements["purchase_history"].(bool) {
		h.toolCalls = append(h.toolCalls, "order_service.get_history")
		userData["purchases"] = []map[string]interface{}{
			{"product": "Widget A", "date": "2024-01-10", "amount": 99.99},
			{"product": "Widget B", "date": "2024-01-05", "amount": 149.99},
		}
	}

	return userData, nil
}

func (h *SmartOrchestrationHandler) gatherOrderData(ctx context.Context, orderID string, requirements map[string]interface{}) (map[string]interface{}, error) {
	orderData := make(map[string]interface{})

	if requirements["order_details"].(bool) {
		h.toolCalls = append(h.toolCalls, "order_service.get_details")
		orderData["details"] = map[string]interface{}{
			"id":      orderID,
			"user_id": "user123",
			"items":   []string{"item1", "item2"},
			"total":   299.99,
			"status":  "pending",
		}
	}

	if requirements["inventory_check"].(bool) {
		h.toolCalls = append(h.toolCalls, "inventory_service.check_availability")
		orderData["inventory"] = map[string]interface{}{
			"item1": map[string]interface{}{"available": true, "quantity": 10},
			"item2": map[string]interface{}{"available": true, "quantity": 5},
		}
	}

	if requirements["user_status"].(bool) {
		h.toolCalls = append(h.toolCalls, "user_service.get_status")
		orderData["user_status"] = map[string]interface{}{
			"active":        true,
			"payment_valid": true,
			"credit_limit":  1000.00,
		}
	}

	return orderData, nil
}

func (h *SmartOrchestrationHandler) performOrderValidation(orderData map[string]interface{}) map[string]interface{} {
	results := map[string]interface{}{
		"inventory_available": true,
		"user_active":         true,
		"payment_valid":       true,
		"all_checks_passed":   true,
	}

	// Simulate validation logic
	if inventory, exists := orderData["inventory"]; exists {
		inventoryMap := inventory.(map[string]interface{})
		for _, item := range inventoryMap {
			itemData := item.(map[string]interface{})
			if !itemData["available"].(bool) {
				results["inventory_available"] = false
				results["all_checks_passed"] = false
			}
		}
	}

	return results
}

func (h *SmartOrchestrationHandler) compileUserReport(userData map[string]interface{}, reportType string, includeAnalytics bool) map[string]interface{} {
	report := map[string]interface{}{
		"type": reportType,
	}

	if profile, exists := userData["profile"]; exists {
		report["user_info"] = profile
	}

	if activity, exists := userData["activity"]; exists {
		report["activity_summary"] = activity
	}

	if includeAnalytics {
		if analytics, exists := userData["analytics"]; exists {
			report["analytics"] = analytics
		}
	}

	return report
}

func (h *SmartOrchestrationHandler) generateRecommendations(userData map[string]interface{}, category string, limit int) []map[string]interface{} {
	// Mock recommendation generation based on user data
	recommendations := []map[string]interface{}{
		{"product": "Premium Widget", "score": 0.95, "reason": "Based on purchase history"},
		{"product": "Advanced Tool", "score": 0.87, "reason": "Popular with similar users"},
		{"product": "Starter Kit", "score": 0.82, "reason": "Complements recent purchases"},
	}

	if limit < len(recommendations) {
		recommendations = recommendations[:limit]
	}

	return recommendations
}

// Prompt handlers
type DataCheckPromptHandler struct{}

func NewDataCheckPromptHandler() *DataCheckPromptHandler {
	return &DataCheckPromptHandler{}
}

func (h *DataCheckPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	operation := getStringDefault(args, "operation", "")
	parameters := getStringDefault(args, "parameters", "{}")
	context := getStringDefault(args, "context", "")

	// Generate analysis of data requirements
	analysis := fmt.Sprintf(`Data Requirements Analysis for Operation: %s

Parameters: %s
Context: %s

Required Data Sources:
1. User profile information
2. Historical activity data
3. Real-time status information
4. Related entity data

Recommended Tool Calls:
- user_service.get_profile
- analytics_service.get_metrics
- status_service.check_current

Priority: High
Estimated Execution Time: 2-3 seconds`, operation, parameters, context)

	return analysis, nil
}

type OrchestrationPlanPromptHandler struct{}

func NewOrchestrationPlanPromptHandler() *OrchestrationPlanPromptHandler {
	return &OrchestrationPlanPromptHandler{}
}

func (h *OrchestrationPlanPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	operation := getStringDefault(args, "operation", "")
	availableData := getStringDefault(args, "available_data", "{}")
	requiredData := getStringDefault(args, "required_data", "{}")

	plan := fmt.Sprintf(`Orchestration Plan for: %s

Available Data: %s
Required Data: %s

Execution Steps:
1. Validate prerequisites
2. Execute data gathering tools in parallel where possible
3. Aggregate and validate collected data
4. Execute main operation
5. Post-process and format results

Optimization Notes:
- Cache frequently accessed data
- Use parallel execution for independent operations
- Implement fallback strategies for failed tool calls`, operation, availableData, requiredData)

	return plan, nil
}

// Helper functions
func (h *SmartOrchestrationHandler) getString(args map[string]interface{}, key string) (string, error) {
	value, exists := args[key]
	if !exists {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing parameter", key)
	}

	str, ok := value.(string)
	if !ok {
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a string", key)
	}

	return str, nil
}

func (h *SmartOrchestrationHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *SmartOrchestrationHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *SmartOrchestrationHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
	if value, exists := args[key]; exists {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		}
	}
	return defaultValue
}

func getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

// StartSmartOrchestrationServer starts the Smart Orchestration MCP server
func StartSmartOrchestrationServer() {
	// Create server
	s := server.NewServer("Smart Orchestration MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8087),
	)

	// Create and register orchestration tool
	orchestrationTool := NewSmartOrchestrationTool()
	orchestrationHandler := NewSmartOrchestrationHandler(s)

	if err := s.RegisterTool(orchestrationTool, orchestrationHandler); err != nil {
		log.Fatalf("Failed to register orchestration tool: %v", err)
	}

	// Create and register prompts
	dataCheckPrompt := NewDataCheckPrompt()
	dataCheckHandler := NewDataCheckPromptHandler()

	orchestrationPlanPrompt := NewOrchestrationPlanPrompt()
	orchestrationPlanHandler := NewOrchestrationPlanPromptHandler()

	if err := s.RegisterPrompt(dataCheckPrompt, dataCheckHandler); err != nil {
		log.Fatalf("Failed to register data check prompt: %v", err)
	}

	if err := s.RegisterPrompt(orchestrationPlanPrompt, orchestrationPlanHandler); err != nil {
		log.Fatalf("Failed to register orchestration plan prompt: %v", err)
	}

	fmt.Println("Starting Smart Orchestration MCP Server on :8087")
	fmt.Println("Features:")
	fmt.Println("  - Intelligent data requirement analysis")
	fmt.Println("  - Automatic prerequisite tool orchestration")
	fmt.Println("  - Dynamic execution planning")
	fmt.Println("  - Context-aware decision making")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println("  GET  /mcp/prompts")
	fmt.Println("  POST /mcp/prompts/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8087/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"smart_orchestrator","operation_name":"create_user_report","arguments":{"user_id":"user123","report_type":"comprehensive","include_analytics":true}}'`)

	if err := s.Start(":8087"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
