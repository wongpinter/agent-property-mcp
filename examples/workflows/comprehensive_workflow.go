package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// ComprehensiveWorkflowTool demonstrates integration of all MCP patterns
type ComprehensiveWorkflowTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewComprehensiveWorkflowTool() *ComprehensiveWorkflowTool {
	return &ComprehensiveWorkflowTool{
		name:        "comprehensive_workflow",
		description: "Comprehensive business workflow integrating all MCP patterns and capabilities",
		operations: []mcp.Operation{
			{
				Name:        "execute_business_process",
				Description: "Execute a complete business process with orchestration, analytics, and reporting",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("process_type", true, "Type of business process", "order_fulfillment", "customer_onboarding", "inventory_management", "financial_reporting"),
					mcp.WithStringParameter("entity_id", true, "ID of the entity to process (order, customer, etc.)"),
					mcp.WithBooleanParameter("include_analytics", false, "Include analytics and insights"),
					mcp.WithBooleanParameter("generate_report", false, "Generate comprehensive report"),
					mcp.WithStringParameter("notification_channels", false, "Notification channels", "email", "sms", "push", "all"),
				},
			},
			{
				Name:        "orchestrate_multi_service",
				Description: "Orchestrate multiple services in a complex workflow",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("workflow_definition", true, "JSON workflow definition"),
					mcp.WithBooleanParameter("parallel_execution", false, "Enable parallel execution where possible"),
					mcp.WithStringParameter("error_handling", false, "Error handling strategy", "fail_fast", "continue_on_error", "retry"),
				},
			},
			{
				Name:        "real_time_monitoring",
				Description: "Monitor business processes in real-time with alerts",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("monitor_type", true, "Type of monitoring", "performance", "business_kpi", "system_health", "all"),
					mcp.WithNumberParameter("alert_threshold", false, "Alert threshold percentage"),
					mcp.WithStringParameter("time_window", false, "Monitoring time window", "1h", "24h", "7d", "30d"),
				},
			},
		},
	}
}

func (t *ComprehensiveWorkflowTool) Name() string {
	return t.name
}

func (t *ComprehensiveWorkflowTool) Description() string {
	return t.description
}

func (t *ComprehensiveWorkflowTool) Operations() []mcp.Operation {
	return t.operations
}

// WorkflowOrchestrationPrompt provides intelligent workflow planning
type WorkflowOrchestrationPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewWorkflowOrchestrationPrompt() *WorkflowOrchestrationPrompt {
	return &WorkflowOrchestrationPrompt{
		name:        "workflow_orchestration",
		description: "Generate optimized execution plans for complex business workflows",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("process_type", "string", "Type of business process to orchestrate", true),
			mcp.NewPromptParameter("context_data", "string", "JSON context data for the workflow", true),
			mcp.NewPromptParameter("constraints", "string", "Business constraints and requirements", false),
			mcp.NewPromptParameter("optimization_goals", "string", "Optimization goals (speed, cost, quality)", false),
		},
	}
}

func (p *WorkflowOrchestrationPrompt) Name() string {
	return p.name
}

func (p *WorkflowOrchestrationPrompt) Description() string {
	return p.description
}

func (p *WorkflowOrchestrationPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// ComprehensiveWorkflowHandler implements the complete workflow orchestration
type ComprehensiveWorkflowHandler struct {
	// Simulated service dependencies
	orderService        *MockOrderService
	customerService     *MockCustomerService
	inventoryService    *MockInventoryService
	analyticsService    *MockAnalyticsService
	notificationService *MockNotificationService
}

// Mock services for demonstration
type MockOrderService struct{}
type MockCustomerService struct{}
type MockInventoryService struct{}
type MockAnalyticsService struct{}
type MockNotificationService struct{}

func NewComprehensiveWorkflowHandler() *ComprehensiveWorkflowHandler {
	return &ComprehensiveWorkflowHandler{
		orderService:        &MockOrderService{},
		customerService:     &MockCustomerService{},
		inventoryService:    &MockInventoryService{},
		analyticsService:    &MockAnalyticsService{},
		notificationService: &MockNotificationService{},
	}
}

func (h *ComprehensiveWorkflowHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "execute_business_process":
		return h.executeBusinessProcess(ctx, args)
	case "orchestrate_multi_service":
		return h.orchestrateMultiService(ctx, args)
	case "real_time_monitoring":
		return h.realTimeMonitoring(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *ComprehensiveWorkflowHandler) executeBusinessProcess(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	processType, err := h.getString(args, "process_type")
	if err != nil {
		return nil, err
	}

	entityID, err := h.getString(args, "entity_id")
	if err != nil {
		return nil, err
	}

	includeAnalytics := h.getBoolDefault(args, "include_analytics", false)
	generateReport := h.getBoolDefault(args, "generate_report", false)
	notificationChannels := h.getStringDefault(args, "notification_channels", "email")

	// Execute workflow based on process type
	var workflowResult map[string]interface{}

	switch processType {
	case "order_fulfillment":
		workflowResult = h.executeOrderFulfillmentWorkflow(ctx, entityID)
	case "customer_onboarding":
		workflowResult = h.executeCustomerOnboardingWorkflow(ctx, entityID)
	case "inventory_management":
		workflowResult = h.executeInventoryManagementWorkflow(ctx, entityID)
	case "financial_reporting":
		workflowResult = h.executeFinancialReportingWorkflow(ctx, entityID)
	default:
		return nil, mcp.NewMCPError("invalid_process_type", "unsupported process type", processType)
	}

	// Add analytics if requested
	if includeAnalytics {
		analytics := h.generateProcessAnalytics(processType, entityID, workflowResult)
		workflowResult["analytics"] = analytics
	}

	// Generate comprehensive report if requested
	if generateReport {
		report := h.generateComprehensiveReport(processType, entityID, workflowResult)
		workflowResult["report"] = report
	}

	// Send notifications
	if notificationChannels != "" {
		notifications := h.sendProcessNotifications(processType, entityID, notificationChannels, workflowResult)
		workflowResult["notifications"] = notifications
	}

	return map[string]interface{}{
		"process_type":    processType,
		"entity_id":       entityID,
		"status":          "completed",
		"execution_time":  time.Now().Format(time.RFC3339),
		"workflow_result": workflowResult,
	}, nil
}

func (h *ComprehensiveWorkflowHandler) orchestrateMultiService(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workflowDefinition, err := h.getString(args, "workflow_definition")
	if err != nil {
		return nil, err
	}

	parallelExecution := h.getBoolDefault(args, "parallel_execution", false)
	errorHandling := h.getStringDefault(args, "error_handling", "fail_fast")

	// Simulate workflow orchestration
	steps := []map[string]interface{}{
		{"step": "validate_input", "status": "completed", "duration": "50ms"},
		{"step": "call_service_a", "status": "completed", "duration": "200ms"},
		{"step": "call_service_b", "status": "completed", "duration": "150ms"},
		{"step": "aggregate_results", "status": "completed", "duration": "30ms"},
		{"step": "finalize_process", "status": "completed", "duration": "100ms"},
	}

	totalDuration := "530ms"
	if parallelExecution {
		totalDuration = "280ms" // Parallel execution is faster
	}

	return map[string]interface{}{
		"workflow_definition": workflowDefinition,
		"execution_mode": map[string]interface{}{
			"parallel_execution": parallelExecution,
			"error_handling":     errorHandling,
		},
		"execution_steps": steps,
		"total_duration":  totalDuration,
		"status":          "success",
		"orchestrated_at": time.Now().Format(time.RFC3339),
	}, nil
}

func (h *ComprehensiveWorkflowHandler) realTimeMonitoring(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	monitorType, err := h.getString(args, "monitor_type")
	if err != nil {
		return nil, err
	}

	alertThreshold := h.getNumberDefault(args, "alert_threshold", 95.0)
	timeWindow := h.getStringDefault(args, "time_window", "1h")

	// Generate monitoring data based on type
	var metrics map[string]interface{}

	switch monitorType {
	case "performance":
		metrics = map[string]interface{}{
			"response_time_avg": "120ms",
			"response_time_p95": "250ms",
			"throughput":        "1500 req/min",
			"error_rate":        "0.2%",
			"cpu_usage":         "65%",
			"memory_usage":      "78%",
		}
	case "business_kpi":
		metrics = map[string]interface{}{
			"orders_per_hour":       145,
			"conversion_rate":       "3.2%",
			"avg_order_value":       "$89.50",
			"customer_satisfaction": 4.7,
			"revenue_per_hour":      "$12,977",
		}
	case "system_health":
		metrics = map[string]interface{}{
			"service_availability": "99.9%",
			"database_connections": "45/100",
			"queue_depth":          12,
			"disk_usage":           "67%",
			"network_latency":      "15ms",
		}
	case "all":
		metrics = map[string]interface{}{
			"performance": map[string]interface{}{
				"response_time": "120ms",
				"throughput":    "1500 req/min",
			},
			"business": map[string]interface{}{
				"orders_per_hour":  145,
				"revenue_per_hour": "$12,977",
			},
			"system": map[string]interface{}{
				"availability": "99.9%",
				"health_score": "95%",
			},
		}
	}

	// Check for alerts
	alerts := h.checkAlerts(metrics, alertThreshold)

	return map[string]interface{}{
		"monitor_type":      monitorType,
		"time_window":       timeWindow,
		"alert_threshold":   alertThreshold,
		"current_metrics":   metrics,
		"alerts":            alerts,
		"monitoring_status": "active",
		"last_updated":      time.Now().Format(time.RFC3339),
	}, nil
}

// Workflow execution methods
func (h *ComprehensiveWorkflowHandler) executeOrderFulfillmentWorkflow(ctx context.Context, orderID string) map[string]interface{} {
	return map[string]interface{}{
		"workflow_type": "order_fulfillment",
		"order_id":      orderID,
		"steps": []map[string]interface{}{
			{"step": "validate_order", "status": "completed", "result": "valid"},
			{"step": "check_inventory", "status": "completed", "result": "available"},
			{"step": "process_payment", "status": "completed", "result": "success"},
			{"step": "create_shipment", "status": "completed", "result": "tracking_123456"},
			{"step": "update_status", "status": "completed", "result": "fulfilled"},
		},
		"total_time": "2.3 seconds",
		"status":     "success",
	}
}

func (h *ComprehensiveWorkflowHandler) executeCustomerOnboardingWorkflow(ctx context.Context, customerID string) map[string]interface{} {
	return map[string]interface{}{
		"workflow_type": "customer_onboarding",
		"customer_id":   customerID,
		"steps": []map[string]interface{}{
			{"step": "verify_identity", "status": "completed", "result": "verified"},
			{"step": "create_account", "status": "completed", "result": "account_created"},
			{"step": "setup_preferences", "status": "completed", "result": "preferences_set"},
			{"step": "send_welcome_email", "status": "completed", "result": "email_sent"},
			{"step": "assign_customer_success", "status": "completed", "result": "assigned"},
		},
		"total_time": "1.8 seconds",
		"status":     "success",
	}
}

func (h *ComprehensiveWorkflowHandler) executeInventoryManagementWorkflow(ctx context.Context, productID string) map[string]interface{} {
	return map[string]interface{}{
		"workflow_type": "inventory_management",
		"product_id":    productID,
		"steps": []map[string]interface{}{
			{"step": "check_current_stock", "status": "completed", "result": "25 units"},
			{"step": "calculate_reorder_point", "status": "completed", "result": "15 units"},
			{"step": "generate_purchase_order", "status": "completed", "result": "PO_789123"},
			{"step": "update_forecasting", "status": "completed", "result": "forecast_updated"},
			{"step": "notify_procurement", "status": "completed", "result": "notification_sent"},
		},
		"total_time": "1.2 seconds",
		"status":     "success",
	}
}

func (h *ComprehensiveWorkflowHandler) executeFinancialReportingWorkflow(ctx context.Context, reportID string) map[string]interface{} {
	return map[string]interface{}{
		"workflow_type": "financial_reporting",
		"report_id":     reportID,
		"steps": []map[string]interface{}{
			{"step": "collect_financial_data", "status": "completed", "result": "data_collected"},
			{"step": "calculate_metrics", "status": "completed", "result": "metrics_calculated"},
			{"step": "generate_charts", "status": "completed", "result": "charts_generated"},
			{"step": "create_pdf_report", "status": "completed", "result": "report_created"},
			{"step": "distribute_report", "status": "completed", "result": "distributed"},
		},
		"total_time": "3.5 seconds",
		"status":     "success",
	}
}

func (h *ComprehensiveWorkflowHandler) generateProcessAnalytics(processType, entityID string, workflowResult map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"process_efficiency": "92%",
		"completion_time":    workflowResult["total_time"],
		"success_rate":       "98.5%",
		"cost_analysis": map[string]interface{}{
			"processing_cost":    "$0.15",
			"resource_usage":     "low",
			"optimization_score": "high",
		},
		"recommendations": []string{
			"Consider parallel processing for steps 2-3",
			"Cache validation results for 5 minutes",
			"Implement predictive inventory management",
		},
	}
}

func (h *ComprehensiveWorkflowHandler) generateComprehensiveReport(processType, entityID string, workflowResult map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"report_type":       "comprehensive_workflow_report",
		"generated_at":      time.Now().Format(time.RFC3339),
		"executive_summary": fmt.Sprintf("Successfully executed %s workflow for entity %s", processType, entityID),
		"key_metrics": map[string]interface{}{
			"total_execution_time": workflowResult["total_time"],
			"steps_completed":      len(workflowResult["steps"].([]map[string]interface{})),
			"success_rate":         "100%",
		},
		"detailed_analysis": "All workflow steps completed successfully with optimal performance",
		"next_actions": []string{
			"Monitor process performance",
			"Review analytics insights",
			"Schedule follow-up activities",
		},
	}
}

func (h *ComprehensiveWorkflowHandler) sendProcessNotifications(processType, entityID, channels string, workflowResult map[string]interface{}) map[string]interface{} {
	notifications := []map[string]interface{}{}

	if channels == "email" || channels == "all" {
		notifications = append(notifications, map[string]interface{}{
			"channel":   "email",
			"status":    "sent",
			"recipient": "stakeholder@company.com",
			"subject":   fmt.Sprintf("%s completed for %s", processType, entityID),
		})
	}

	if channels == "sms" || channels == "all" {
		notifications = append(notifications, map[string]interface{}{
			"channel":   "sms",
			"status":    "sent",
			"recipient": "+1234567890",
			"message":   fmt.Sprintf("Process %s completed", processType),
		})
	}

	return map[string]interface{}{
		"notifications_sent": len(notifications),
		"channels_used":      channels,
		"details":            notifications,
	}
}

func (h *ComprehensiveWorkflowHandler) checkAlerts(metrics map[string]interface{}, threshold float64) []map[string]interface{} {
	alerts := []map[string]interface{}{}

	// Simulate alert checking logic
	if threshold < 90 {
		alerts = append(alerts, map[string]interface{}{
			"type":         "warning",
			"metric":       "cpu_usage",
			"current":      "89%",
			"threshold":    fmt.Sprintf("%.1f%%", threshold),
			"severity":     "medium",
			"triggered_at": time.Now().Format(time.RFC3339),
		})
	}

	return alerts
}

// Helper methods
func (h *ComprehensiveWorkflowHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *ComprehensiveWorkflowHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *ComprehensiveWorkflowHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *ComprehensiveWorkflowHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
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

// Workflow Orchestration Prompt Handler
type WorkflowOrchestrationPromptHandler struct{}

func NewWorkflowOrchestrationPromptHandler() *WorkflowOrchestrationPromptHandler {
	return &WorkflowOrchestrationPromptHandler{}
}

func (h *WorkflowOrchestrationPromptHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	processType := getStringDefaultComprehensive(args, "process_type", "")
	contextData := getStringDefaultComprehensive(args, "context_data", "{}")
	constraints := getStringDefaultComprehensive(args, "constraints", "")
	optimizationGoals := getStringDefaultComprehensive(args, "optimization_goals", "balanced")

	plan := fmt.Sprintf(`Workflow Orchestration Plan for: %s

Context Data: %s
Constraints: %s
Optimization Goals: %s

Recommended Execution Strategy:
1. Pre-validation phase with parallel checks
2. Core processing with optimized resource allocation
3. Post-processing with async notifications
4. Monitoring and alerting throughout

Estimated Performance:
- Execution Time: 2-5 seconds
- Resource Usage: Medium
- Success Rate: 98.5%%
- Cost Efficiency: High

Risk Mitigation:
- Implement circuit breakers for external services
- Use retry logic with exponential backoff
- Maintain audit trail for compliance
- Enable real-time monitoring and alerting`, processType, contextData, constraints, optimizationGoals)

	return plan, nil
}

// getStringDefault helper function for comprehensive workflow
func getStringDefaultComprehensive(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

// StartComprehensiveWorkflowServer starts the Comprehensive Workflow MCP server
func StartComprehensiveWorkflowServer() {
	// Create server
	s := server.NewServer("Comprehensive Workflow MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8092),
	)

	// Register comprehensive workflow tool
	workflowTool := NewComprehensiveWorkflowTool()
	workflowHandler := NewComprehensiveWorkflowHandler()

	if err := s.RegisterTool(workflowTool, workflowHandler); err != nil {
		log.Fatalf("Failed to register comprehensive workflow tool: %v", err)
	}

	// Register workflow orchestration prompt
	orchestrationPrompt := NewWorkflowOrchestrationPrompt()
	orchestrationHandler := NewWorkflowOrchestrationPromptHandler()

	if err := s.RegisterPrompt(orchestrationPrompt, orchestrationHandler); err != nil {
		log.Fatalf("Failed to register workflow orchestration prompt: %v", err)
	}

	fmt.Println("Starting Comprehensive Workflow MCP Server on :8092")
	fmt.Println("Advanced Workflow Features:")
	fmt.Println("  - Multi-service orchestration")
	fmt.Println("  - Real-time monitoring and alerting")
	fmt.Println("  - Comprehensive business process automation")
	fmt.Println("  - Analytics and reporting integration")
	fmt.Println("  - Multi-channel notifications")
	fmt.Println("  - Intelligent workflow optimization")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println("  GET  /mcp/prompts")
	fmt.Println("  POST /mcp/prompts/invoke")
	fmt.Println()
	fmt.Println("Example comprehensive workflow:")
	fmt.Println(`  curl -X POST http://localhost:8092/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"comprehensive_workflow","operation_name":"execute_business_process","arguments":{"process_type":"order_fulfillment","entity_id":"order_12345","include_analytics":true,"generate_report":true,"notification_channels":"all"}}'`)

	if err := s.Start(":8092"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
