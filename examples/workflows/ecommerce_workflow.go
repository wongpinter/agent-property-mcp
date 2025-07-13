package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// EcommerceWorkflow demonstrates a complex e-commerce order processing workflow
// that combines multiple tools, prompts, and resources in a realistic business scenario
type EcommerceWorkflow struct {
	server *server.Server
}

// OrderProcessingTool orchestrates the complete order processing workflow
type OrderProcessingTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewOrderProcessingTool() *OrderProcessingTool {
	return &OrderProcessingTool{
		name:        "order_processor",
		description: "Complete e-commerce order processing workflow with validation, inventory, payment, and fulfillment",
		operations: []mcp.Operation{
			{
				Name:        "process_order",
				Description: "Process a complete order from validation to fulfillment",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to process"),
					mcp.WithBooleanParameter("auto_fulfill", false, "Automatically fulfill if all checks pass"),
					mcp.WithStringParameter("priority", false, "Order priority", "standard", "express", "urgent"),
				},
			},
			{
				Name:        "validate_order",
				Description: "Validate order details and customer information",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to validate"),
				},
			},
			{
				Name:        "check_inventory",
				Description: "Check inventory availability for order items",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to check inventory for"),
					mcp.WithBooleanParameter("reserve_items", false, "Reserve items if available"),
				},
			},
			{
				Name:        "process_payment",
				Description: "Process payment for the order",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to process payment for"),
					mcp.WithStringParameter("payment_method", false, "Payment method", "credit_card", "paypal", "bank_transfer"),
				},
			},
			{
				Name:        "fulfill_order",
				Description: "Fulfill the order by creating shipment and updating status",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID to fulfill"),
					mcp.WithStringParameter("shipping_method", false, "Shipping method", "standard", "express", "overnight"),
				},
			},
		},
	}
}

func (t *OrderProcessingTool) Name() string {
	return t.name
}

func (t *OrderProcessingTool) Description() string {
	return t.description
}

func (t *OrderProcessingTool) Operations() []mcp.Operation {
	return t.operations
}

// CustomerAnalyticsTool provides customer insights and recommendations
type CustomerAnalyticsTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewCustomerAnalyticsTool() *CustomerAnalyticsTool {
	return &CustomerAnalyticsTool{
		name:        "customer_analytics",
		description: "Customer analytics and recommendation engine for personalized experiences",
		operations: []mcp.Operation{
			{
				Name:        "analyze_customer",
				Description: "Analyze customer behavior and generate insights",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("customer_id", true, "Customer ID to analyze"),
					mcp.WithBooleanParameter("include_recommendations", false, "Include product recommendations"),
				},
			},
			{
				Name:        "get_recommendations",
				Description: "Get personalized product recommendations",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("customer_id", true, "Customer ID"),
					mcp.WithStringParameter("category", false, "Product category filter"),
					mcp.WithNumberParameter("limit", false, "Maximum number of recommendations"),
				},
			},
			{
				Name:        "calculate_lifetime_value",
				Description: "Calculate customer lifetime value",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("customer_id", true, "Customer ID"),
					mcp.WithNumberParameter("projection_months", false, "Months to project forward"),
				},
			},
		},
	}
}

func (t *CustomerAnalyticsTool) Name() string {
	return t.name
}

func (t *CustomerAnalyticsTool) Description() string {
	return t.description
}

func (t *CustomerAnalyticsTool) Operations() []mcp.Operation {
	return t.operations
}

// NotificationTool handles various notification types
type NotificationTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewNotificationTool() *NotificationTool {
	return &NotificationTool{
		name:        "notification_service",
		description: "Multi-channel notification service for customer communications",
		operations: []mcp.Operation{
			{
				Name:        "send_order_confirmation",
				Description: "Send order confirmation to customer",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID"),
					mcp.WithStringParameter("customer_email", true, "Customer email"),
					mcp.WithStringParameter("template", false, "Email template", "standard", "premium", "express"),
				},
			},
			{
				Name:        "send_shipping_notification",
				Description: "Send shipping notification with tracking info",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID"),
					mcp.WithStringParameter("tracking_number", true, "Tracking number"),
					mcp.WithStringParameter("carrier", true, "Shipping carrier"),
				},
			},
			{
				Name:        "send_promotional_offer",
				Description: "Send personalized promotional offers",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("customer_id", true, "Customer ID"),
					mcp.WithStringParameter("offer_type", true, "Type of offer", "discount", "free_shipping", "bundle"),
					mcp.WithNumberParameter("discount_percent", false, "Discount percentage"),
				},
			},
		},
	}
}

func (t *NotificationTool) Name() string {
	return t.name
}

func (t *NotificationTool) Description() string {
	return t.description
}

func (t *NotificationTool) Operations() []mcp.Operation {
	return t.operations
}

// Note: WorkflowOrchestrationPrompt is defined in comprehensive_workflow.go to avoid duplication

// BusinessInsightsPrompt provides business intelligence and insights
type BusinessInsightsPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewBusinessInsightsPrompt() *BusinessInsightsPrompt {
	return &BusinessInsightsPrompt{
		name:        "business_insights",
		description: "Generate business insights and recommendations from operational data",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("data_type", "string", "Type of data to analyze", true, "orders", "customers", "inventory", "revenue"),
			mcp.NewPromptParameter("time_period", "string", "Time period for analysis", true),
			mcp.NewPromptParameter("metrics", "string", "Specific metrics to focus on", false),
		},
	}
}

func (p *BusinessInsightsPrompt) Name() string {
	return p.name
}

func (p *BusinessInsightsPrompt) Description() string {
	return p.description
}

func (p *BusinessInsightsPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// Mock data structures for the workflow
type EcommerceOrder struct {
	ID         string               `json:"id"`
	CustomerID string               `json:"customer_id"`
	Items      []EcommerceOrderItem `json:"items"`
	Total      float64              `json:"total"`
	Status     string               `json:"status"`
	Priority   string               `json:"priority"`
	CreatedAt  time.Time            `json:"created_at"`
	Email      string               `json:"email"`
}

type EcommerceOrderItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Customer struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Email               string    `json:"email"`
	Tier                string    `json:"tier"`
	TotalOrders         int       `json:"total_orders"`
	TotalSpent          float64   `json:"total_spent"`
	LastOrderDate       time.Time `json:"last_order_date"`
	PreferredCategories []string  `json:"preferred_categories"`
}

// OrderProcessingHandler implements the complex order processing workflow
type OrderProcessingHandler struct {
	orders    map[string]*EcommerceOrder
	customers map[string]*Customer
	inventory map[string]int
}

func NewOrderProcessingHandler() *OrderProcessingHandler {
	// Initialize with mock data
	orders := map[string]*EcommerceOrder{
		"order_001": {
			ID: "order_001", CustomerID: "cust_001",
			Items: []EcommerceOrderItem{
				{ProductID: "prod_001", Name: "Laptop", Quantity: 1, Price: 999.99},
				{ProductID: "prod_002", Name: "Mouse", Quantity: 2, Price: 29.99},
			},
			Total: 1059.97, Status: "pending", Priority: "standard",
			CreatedAt: time.Now(), Email: "john@example.com",
		},
		"order_002": {
			ID: "order_002", CustomerID: "cust_002",
			Items: []EcommerceOrderItem{
				{ProductID: "prod_003", Name: "Smartphone", Quantity: 1, Price: 699.99},
			},
			Total: 699.99, Status: "pending", Priority: "express",
			CreatedAt: time.Now(), Email: "jane@example.com",
		},
	}

	customers := map[string]*Customer{
		"cust_001": {
			ID: "cust_001", Name: "John Doe", Email: "john@example.com",
			Tier: "gold", TotalOrders: 15, TotalSpent: 5000.00,
			LastOrderDate:       time.Now().AddDate(0, -1, 0),
			PreferredCategories: []string{"electronics", "accessories"},
		},
		"cust_002": {
			ID: "cust_002", Name: "Jane Smith", Email: "jane@example.com",
			Tier: "platinum", TotalOrders: 25, TotalSpent: 12000.00,
			LastOrderDate:       time.Now().AddDate(0, 0, -5),
			PreferredCategories: []string{"electronics", "premium"},
		},
	}

	inventory := map[string]int{
		"prod_001": 50,
		"prod_002": 100,
		"prod_003": 25,
	}

	return &OrderProcessingHandler{
		orders:    orders,
		customers: customers,
		inventory: inventory,
	}
}

func (h *OrderProcessingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "process_order":
		return h.processOrder(ctx, args)
	case "validate_order":
		return h.validateOrder(ctx, args)
	case "check_inventory":
		return h.checkInventory(ctx, args)
	case "process_payment":
		return h.processPayment(ctx, args)
	case "fulfill_order":
		return h.fulfillOrder(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *OrderProcessingHandler) processOrder(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	autoFulfill := h.getBoolDefault(args, "auto_fulfill", false)
	priority := h.getStringDefault(args, "priority", "standard")

	order, exists := h.orders[orderID]
	if !exists {
		return nil, mcp.NewMCPError("order_not_found", "order not found", orderID)
	}

	// Update priority if provided
	if priority != "standard" {
		order.Priority = priority
	}

	// Step 1: Validate order
	validationResult, err := h.validateOrder(ctx, map[string]interface{}{"order_id": orderID})
	if err != nil {
		return nil, err
	}

	validation := validationResult.(map[string]interface{})
	if !validation["valid"].(bool) {
		return map[string]interface{}{
			"order_id": orderID,
			"status":   "validation_failed",
			"step":     "validation",
			"errors":   validation["errors"],
		}, nil
	}

	// Step 2: Check inventory
	inventoryResult, err := h.checkInventory(ctx, map[string]interface{}{
		"order_id":      orderID,
		"reserve_items": true,
	})
	if err != nil {
		return nil, err
	}

	inventory := inventoryResult.(map[string]interface{})
	if !inventory["available"].(bool) {
		return map[string]interface{}{
			"order_id": orderID,
			"status":   "inventory_insufficient",
			"step":     "inventory_check",
			"details":  inventory,
		}, nil
	}

	// Step 3: Process payment
	paymentResult, err := h.processPayment(ctx, map[string]interface{}{
		"order_id":       orderID,
		"payment_method": "credit_card",
	})
	if err != nil {
		return nil, err
	}

	payment := paymentResult.(map[string]interface{})
	if payment["status"] != "success" {
		return map[string]interface{}{
			"order_id": orderID,
			"status":   "payment_failed",
			"step":     "payment_processing",
			"details":  payment,
		}, nil
	}

	// Step 4: Fulfill order if auto-fulfill is enabled
	var fulfillmentResult interface{}
	if autoFulfill {
		shippingMethod := "standard"
		if order.Priority == "express" {
			shippingMethod = "express"
		}
		fulfillmentResult, err = h.fulfillOrder(ctx, map[string]interface{}{
			"order_id":        orderID,
			"shipping_method": shippingMethod,
		})
		if err != nil {
			return nil, err
		}
	}

	// Update order status
	if autoFulfill {
		order.Status = "fulfilled"
	} else {
		order.Status = "ready_for_fulfillment"
	}

	return map[string]interface{}{
		"order_id":        orderID,
		"status":          "success",
		"order_status":    order.Status,
		"steps_completed": []string{"validation", "inventory_check", "payment_processing"},
		"validation":      validation,
		"inventory":       inventory,
		"payment":         payment,
		"fulfillment":     fulfillmentResult,
		"processed_at":    time.Now().Format(time.RFC3339),
	}, nil
}

func (h *OrderProcessingHandler) validateOrder(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	order, exists := h.orders[orderID]
	if !exists {
		return nil, mcp.NewMCPError("order_not_found", "order not found", orderID)
	}

	customer, exists := h.customers[order.CustomerID]
	if !exists {
		return map[string]interface{}{
			"valid":  false,
			"errors": []string{"customer not found"},
		}, nil
	}

	var errors []string

	// Validate order items
	if len(order.Items) == 0 {
		errors = append(errors, "order has no items")
	}

	// Validate customer email
	if order.Email == "" || customer.Email == "" {
		errors = append(errors, "missing customer email")
	}

	// Validate order total
	calculatedTotal := 0.0
	for _, item := range order.Items {
		calculatedTotal += item.Price * float64(item.Quantity)
	}

	if calculatedTotal != order.Total {
		errors = append(errors, "order total mismatch")
	}

	return map[string]interface{}{
		"valid":        len(errors) == 0,
		"errors":       errors,
		"customer":     customer,
		"order_total":  calculatedTotal,
		"validated_at": time.Now().Format(time.RFC3339),
	}, nil
}

func (h *OrderProcessingHandler) checkInventory(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	reserveItems := h.getBoolDefault(args, "reserve_items", false)

	order, exists := h.orders[orderID]
	if !exists {
		return nil, mcp.NewMCPError("order_not_found", "order not found", orderID)
	}

	var unavailableItems []map[string]interface{}
	var availableItems []map[string]interface{}

	for _, item := range order.Items {
		available := h.inventory[item.ProductID]
		if available >= item.Quantity {
			availableItems = append(availableItems, map[string]interface{}{
				"product_id": item.ProductID,
				"name":       item.Name,
				"requested":  item.Quantity,
				"available":  available,
			})

			// Reserve items if requested
			if reserveItems {
				h.inventory[item.ProductID] -= item.Quantity
			}
		} else {
			unavailableItems = append(unavailableItems, map[string]interface{}{
				"product_id": item.ProductID,
				"name":       item.Name,
				"requested":  item.Quantity,
				"available":  available,
				"shortage":   item.Quantity - available,
			})
		}
	}

	return map[string]interface{}{
		"available":         len(unavailableItems) == 0,
		"available_items":   availableItems,
		"unavailable_items": unavailableItems,
		"items_reserved":    reserveItems && len(unavailableItems) == 0,
		"checked_at":        time.Now().Format(time.RFC3339),
	}, nil
}

func (h *OrderProcessingHandler) processPayment(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	paymentMethod := h.getStringDefault(args, "payment_method", "credit_card")

	order, exists := h.orders[orderID]
	if !exists {
		return nil, mcp.NewMCPError("order_not_found", "order not found", orderID)
	}

	customer := h.customers[order.CustomerID]

	// Simulate payment processing
	transactionID := fmt.Sprintf("txn_%d", time.Now().Unix())

	// Simulate payment success/failure based on customer tier
	success := customer.Tier != "bronze" // Bronze tier has payment issues for demo

	result := map[string]interface{}{
		"status":         "success",
		"transaction_id": transactionID,
		"amount":         order.Total,
		"payment_method": paymentMethod,
		"processed_at":   time.Now().Format(time.RFC3339),
	}

	if !success {
		result["status"] = "failed"
		result["error"] = "payment declined"
		result["retry_allowed"] = true
	}

	return result, nil
}

func (h *OrderProcessingHandler) fulfillOrder(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	shippingMethod := h.getStringDefault(args, "shipping_method", "standard")

	_, exists := h.orders[orderID]
	if !exists {
		return nil, mcp.NewMCPError("order_not_found", "order not found", orderID)
	}

	// Generate tracking number
	trackingNumber := fmt.Sprintf("TRK%d", time.Now().Unix())

	// Calculate estimated delivery
	var deliveryDays int
	switch shippingMethod {
	case "overnight":
		deliveryDays = 1
	case "express":
		deliveryDays = 2
	default:
		deliveryDays = 5
	}

	estimatedDelivery := time.Now().AddDate(0, 0, deliveryDays)

	return map[string]interface{}{
		"status":             "fulfilled",
		"tracking_number":    trackingNumber,
		"shipping_method":    shippingMethod,
		"carrier":            "FastShip Express",
		"estimated_delivery": estimatedDelivery.Format("2006-01-02"),
		"fulfilled_at":       time.Now().Format(time.RFC3339),
	}, nil
}

// Helper methods
func (h *OrderProcessingHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *OrderProcessingHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *OrderProcessingHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *OrderProcessingHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
	if value, exists := args[key]; exists {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	}
	return defaultValue
}

// CustomerAnalyticsHandler implements customer analytics and recommendations
type CustomerAnalyticsHandler struct {
	customers map[string]*Customer
	orders    map[string]*EcommerceOrder
}

func NewCustomerAnalyticsHandler(customers map[string]*Customer, orders map[string]*EcommerceOrder) *CustomerAnalyticsHandler {
	return &CustomerAnalyticsHandler{
		customers: customers,
		orders:    orders,
	}
}

func (h *CustomerAnalyticsHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "analyze_customer":
		return h.analyzeCustomer(ctx, args)
	case "get_recommendations":
		return h.getRecommendations(ctx, args)
	case "calculate_lifetime_value":
		return h.calculateLifetimeValue(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *CustomerAnalyticsHandler) analyzeCustomer(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	customerID, err := h.getString(args, "customer_id")
	if err != nil {
		return nil, err
	}

	includeRecommendations := h.getBoolDefault(args, "include_recommendations", false)

	customer, exists := h.customers[customerID]
	if !exists {
		return nil, mcp.NewMCPError("customer_not_found", "customer not found", customerID)
	}

	// Calculate customer metrics
	avgOrderValue := customer.TotalSpent / float64(customer.TotalOrders)
	daysSinceLastOrder := int(time.Since(customer.LastOrderDate).Hours() / 24)

	// Determine customer segment
	var segment string
	switch {
	case customer.TotalSpent > 10000:
		segment = "VIP"
	case customer.TotalSpent > 5000:
		segment = "High Value"
	case customer.TotalSpent > 1000:
		segment = "Regular"
	default:
		segment = "New"
	}

	analysis := map[string]interface{}{
		"customer_id":           customerID,
		"name":                  customer.Name,
		"tier":                  customer.Tier,
		"segment":               segment,
		"total_orders":          customer.TotalOrders,
		"total_spent":           customer.TotalSpent,
		"average_order_value":   avgOrderValue,
		"days_since_last_order": daysSinceLastOrder,
		"preferred_categories":  customer.PreferredCategories,
		"risk_level":            h.calculateRiskLevel(customer, daysSinceLastOrder),
		"analyzed_at":           time.Now().Format(time.RFC3339),
	}

	if includeRecommendations {
		recommendations, _ := h.getRecommendations(ctx, map[string]interface{}{
			"customer_id": customerID,
			"limit":       5,
		})
		analysis["recommendations"] = recommendations
	}

	return analysis, nil
}

func (h *CustomerAnalyticsHandler) getRecommendations(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	customerID, err := h.getString(args, "customer_id")
	if err != nil {
		return nil, err
	}

	category := h.getStringDefault(args, "category", "")
	limit := int(h.getNumberDefault(args, "limit", 5))

	customer, exists := h.customers[customerID]
	if !exists {
		return nil, mcp.NewMCPError("customer_not_found", "customer not found", customerID)
	}

	// Mock product recommendations based on customer preferences
	allProducts := []map[string]interface{}{
		{"id": "prod_004", "name": "Wireless Headphones", "category": "electronics", "price": 199.99, "score": 0.95},
		{"id": "prod_005", "name": "Laptop Stand", "category": "accessories", "price": 49.99, "score": 0.88},
		{"id": "prod_006", "name": "Gaming Mouse", "category": "electronics", "price": 79.99, "score": 0.82},
		{"id": "prod_007", "name": "USB-C Hub", "category": "accessories", "price": 39.99, "score": 0.75},
		{"id": "prod_008", "name": "Premium Keyboard", "category": "electronics", "price": 149.99, "score": 0.90},
	}

	var recommendations []map[string]interface{}
	for _, product := range allProducts {
		// Filter by category if specified
		if category != "" && product["category"] != category {
			continue
		}

		// Check if product category matches customer preferences
		productCategory := product["category"].(string)
		for _, prefCategory := range customer.PreferredCategories {
			if prefCategory == productCategory {
				recommendations = append(recommendations, product)
				break
			}
		}

		if len(recommendations) >= limit {
			break
		}
	}

	return map[string]interface{}{
		"customer_id":     customerID,
		"recommendations": recommendations,
		"total_count":     len(recommendations),
		"generated_at":    time.Now().Format(time.RFC3339),
	}, nil
}

func (h *CustomerAnalyticsHandler) calculateLifetimeValue(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	customerID, err := h.getString(args, "customer_id")
	if err != nil {
		return nil, err
	}

	projectionMonths := int(h.getNumberDefault(args, "projection_months", 12))

	customer, exists := h.customers[customerID]
	if !exists {
		return nil, mcp.NewMCPError("customer_not_found", "customer not found", customerID)
	}

	// Calculate historical metrics
	avgOrderValue := customer.TotalSpent / float64(customer.TotalOrders)
	daysSinceFirstOrder := 365 // Assume 1 year for demo
	ordersPerMonth := float64(customer.TotalOrders) / (float64(daysSinceFirstOrder) / 30)

	// Project future value
	projectedOrders := ordersPerMonth * float64(projectionMonths)
	projectedValue := projectedOrders * avgOrderValue

	// Apply tier multiplier
	var tierMultiplier float64
	switch customer.Tier {
	case "platinum":
		tierMultiplier = 1.5
	case "gold":
		tierMultiplier = 1.2
	case "silver":
		tierMultiplier = 1.0
	default:
		tierMultiplier = 0.8
	}

	adjustedProjectedValue := projectedValue * tierMultiplier

	return map[string]interface{}{
		"customer_id":              customerID,
		"current_lifetime_value":   customer.TotalSpent,
		"average_order_value":      avgOrderValue,
		"orders_per_month":         ordersPerMonth,
		"projection_months":        projectionMonths,
		"projected_orders":         projectedOrders,
		"projected_value":          projectedValue,
		"tier_multiplier":          tierMultiplier,
		"adjusted_projected_value": adjustedProjectedValue,
		"total_projected_ltv":      customer.TotalSpent + adjustedProjectedValue,
		"calculated_at":            time.Now().Format(time.RFC3339),
	}, nil
}

func (h *CustomerAnalyticsHandler) calculateRiskLevel(customer *Customer, daysSinceLastOrder int) string {
	switch {
	case daysSinceLastOrder > 90:
		return "high"
	case daysSinceLastOrder > 30:
		return "medium"
	default:
		return "low"
	}
}

func (h *CustomerAnalyticsHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *CustomerAnalyticsHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *CustomerAnalyticsHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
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

func (h *CustomerAnalyticsHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

// StartEcommerceWorkflowServer starts the E-commerce Workflow MCP server
func StartEcommerceWorkflowServer() {
	// Create server
	s := server.NewServer("E-commerce Workflow MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8090),
	)

	// Register order processing tool
	orderTool := NewOrderProcessingTool()
	orderHandler := NewOrderProcessingHandler()

	if err := s.RegisterTool(orderTool, orderHandler); err != nil {
		log.Fatalf("Failed to register order processing tool: %v", err)
	}

	// Register customer analytics tool
	analyticsTool := NewCustomerAnalyticsTool()
	analyticsHandler := NewCustomerAnalyticsHandler(orderHandler.customers, orderHandler.orders)

	if err := s.RegisterTool(analyticsTool, analyticsHandler); err != nil {
		log.Fatalf("Failed to register customer analytics tool: %v", err)
	}

	fmt.Println("Starting E-commerce Workflow MCP Server on :8090")
	fmt.Println("Complex Workflow Features:")
	fmt.Println("  - Complete order processing pipeline")
	fmt.Println("  - Multi-step validation and verification")
	fmt.Println("  - Inventory management integration")
	fmt.Println("  - Payment processing simulation")
	fmt.Println("  - Automated fulfillment workflows")
	fmt.Println("  - Customer analytics and insights")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example workflow:")
	fmt.Println(`  curl -X POST http://localhost:8090/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"order_processor","operation_name":"process_order","arguments":{"order_id":"order_001","auto_fulfill":true,"priority":"express"}}'`)

	if err := s.Start(":8090"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
