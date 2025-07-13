package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// BusinessIntelligenceTool provides comprehensive business analytics and reporting
type BusinessIntelligenceTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewBusinessIntelligenceTool() *BusinessIntelligenceTool {
	return &BusinessIntelligenceTool{
		name:        "business_intelligence",
		description: "Comprehensive business intelligence and analytics platform",
		operations: []mcp.Operation{
			{
				Name:        "generate_dashboard",
				Description: "Generate executive dashboard with key metrics",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("time_period", true, "Time period for analysis", "daily", "weekly", "monthly", "quarterly"),
					mcp.WithStringParameter("dashboard_type", false, "Type of dashboard", "executive", "sales", "operations", "financial"),
				},
			},
			{
				Name:        "analyze_sales_trends",
				Description: "Analyze sales trends and patterns",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("period", true, "Analysis period", "7d", "30d", "90d", "1y"),
					mcp.WithStringParameter("segment", false, "Customer segment filter"),
					mcp.WithBooleanParameter("include_forecast", false, "Include sales forecast"),
				},
			},
			{
				Name:        "customer_segmentation",
				Description: "Perform customer segmentation analysis",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("method", false, "Segmentation method", "rfm", "behavioral", "demographic"),
					mcp.WithNumberParameter("segments", false, "Number of segments to create"),
				},
			},
			{
				Name:        "inventory_optimization",
				Description: "Analyze inventory and provide optimization recommendations",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("category", false, "Product category filter"),
					mcp.WithBooleanParameter("include_reorder_points", false, "Include reorder point calculations"),
				},
			},
			{
				Name:        "financial_analysis",
				Description: "Comprehensive financial performance analysis",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("period", true, "Analysis period", "monthly", "quarterly", "yearly"),
					mcp.WithBooleanParameter("include_projections", false, "Include financial projections"),
				},
			},
		},
	}
}

func (t *BusinessIntelligenceTool) Name() string {
	return t.name
}

func (t *BusinessIntelligenceTool) Description() string {
	return t.description
}

func (t *BusinessIntelligenceTool) Operations() []mcp.Operation {
	return t.operations
}

// DataAggregationTool handles data collection and aggregation from multiple sources
type DataAggregationTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewDataAggregationTool() *DataAggregationTool {
	return &DataAggregationTool{
		name:        "data_aggregation",
		description: "Data collection and aggregation from multiple business systems",
		operations: []mcp.Operation{
			{
				Name:        "collect_sales_data",
				Description: "Collect and aggregate sales data from multiple channels",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("start_date", true, "Start date (YYYY-MM-DD)"),
					mcp.WithStringParameter("end_date", true, "End date (YYYY-MM-DD)"),
					mcp.WithStringParameter("channels", false, "Sales channels to include", "online", "retail", "wholesale", "all"),
				},
			},
			{
				Name:        "collect_customer_data",
				Description: "Aggregate customer data from CRM and transaction systems",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("data_types", false, "Types of data to collect", "profile", "transactions", "interactions", "all"),
					mcp.WithBooleanParameter("include_inactive", false, "Include inactive customers"),
				},
			},
			{
				Name:        "collect_operational_data",
				Description: "Collect operational metrics and KPIs",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("metrics", false, "Specific metrics to collect", "inventory", "fulfillment", "support", "all"),
					mcp.WithStringParameter("granularity", false, "Data granularity", "hourly", "daily", "weekly"),
				},
			},
		},
	}
}

func (t *DataAggregationTool) Name() string {
	return t.name
}

func (t *DataAggregationTool) Description() string {
	return t.description
}

func (t *DataAggregationTool) Operations() []mcp.Operation {
	return t.operations
}

// Mock data structures for business intelligence
type SalesData struct {
	Date     time.Time `json:"date"`
	Channel  string    `json:"channel"`
	Revenue  float64   `json:"revenue"`
	Orders   int       `json:"orders"`
	Units    int       `json:"units"`
	Category string    `json:"category"`
}

type CustomerSegment struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Size        int     `json:"size"`
	AvgRevenue  float64 `json:"avg_revenue"`
	Frequency   float64 `json:"frequency"`
	Recency     int     `json:"recency"`
	Description string  `json:"description"`
}

type InventoryItem struct {
	ProductID    string  `json:"product_id"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Stock        int     `json:"stock"`
	ReorderPoint int     `json:"reorder_point"`
	TurnoverRate float64 `json:"turnover_rate"`
	DaysOfStock  int     `json:"days_of_stock"`
}

// BusinessIntelligenceHandler implements comprehensive BI analytics
type BusinessIntelligenceHandler struct {
	salesData     []SalesData
	inventoryData []InventoryItem
}

func NewBusinessIntelligenceHandler() *BusinessIntelligenceHandler {
	// Generate mock sales data
	salesData := generateMockSalesData()
	inventoryData := generateMockInventoryData()

	return &BusinessIntelligenceHandler{
		salesData:     salesData,
		inventoryData: inventoryData,
	}
}

func (h *BusinessIntelligenceHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "generate_dashboard":
		return h.generateDashboard(ctx, args)
	case "analyze_sales_trends":
		return h.analyzeSalesTrends(ctx, args)
	case "customer_segmentation":
		return h.customerSegmentation(ctx, args)
	case "inventory_optimization":
		return h.inventoryOptimization(ctx, args)
	case "financial_analysis":
		return h.financialAnalysis(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *BusinessIntelligenceHandler) generateDashboard(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	timePeriod, err := h.getString(args, "time_period")
	if err != nil {
		return nil, err
	}

	dashboardType := h.getStringDefault(args, "dashboard_type", "executive")

	// Calculate key metrics
	totalRevenue := h.calculateTotalRevenue(timePeriod)
	totalOrders := h.calculateTotalOrders(timePeriod)
	avgOrderValue := totalRevenue / float64(totalOrders)

	// Growth metrics
	previousPeriodRevenue := h.calculatePreviousPeriodRevenue(timePeriod)
	revenueGrowth := ((totalRevenue - previousPeriodRevenue) / previousPeriodRevenue) * 100

	dashboard := map[string]interface{}{
		"dashboard_type": dashboardType,
		"time_period":    timePeriod,
		"generated_at":   time.Now().Format(time.RFC3339),
		"metrics": map[string]interface{}{
			"total_revenue":   totalRevenue,
			"total_orders":    totalOrders,
			"avg_order_value": avgOrderValue,
			"revenue_growth":  revenueGrowth,
		},
	}

	// Add dashboard-specific metrics
	switch dashboardType {
	case "executive":
		dashboard["executive_summary"] = h.generateExecutiveSummary()
	case "sales":
		dashboard["sales_breakdown"] = h.generateSalesBreakdown()
	case "operations":
		dashboard["operational_metrics"] = h.generateOperationalMetrics()
	case "financial":
		dashboard["financial_metrics"] = h.generateFinancialMetrics()
	}

	return dashboard, nil
}

func (h *BusinessIntelligenceHandler) analyzeSalesTrends(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	period, err := h.getString(args, "period")
	if err != nil {
		return nil, err
	}

	segment := h.getStringDefault(args, "segment", "all")
	includeForecast := h.getBoolDefault(args, "include_forecast", false)

	// Filter sales data by period
	filteredData := h.filterSalesDataByPeriod(period)

	// Calculate trends
	trends := h.calculateSalesTrends(filteredData)

	result := map[string]interface{}{
		"period":      period,
		"segment":     segment,
		"data_points": len(filteredData),
		"trends":      trends,
		"analyzed_at": time.Now().Format(time.RFC3339),
	}

	if includeForecast {
		forecast := h.generateSalesForecast(filteredData)
		result["forecast"] = forecast
	}

	return result, nil
}

func (h *BusinessIntelligenceHandler) customerSegmentation(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	method := h.getStringDefault(args, "method", "rfm")
	segments := int(h.getNumberDefault(args, "segments", 5))

	// Generate customer segments based on method
	var customerSegments []CustomerSegment

	switch method {
	case "rfm":
		customerSegments = h.generateRFMSegments(segments)
	case "behavioral":
		customerSegments = h.generateBehavioralSegments(segments)
	case "demographic":
		customerSegments = h.generateDemographicSegments(segments)
	default:
		customerSegments = h.generateRFMSegments(segments)
	}

	// Calculate segment insights
	totalCustomers := 0
	totalRevenue := 0.0
	for _, segment := range customerSegments {
		totalCustomers += segment.Size
		totalRevenue += segment.AvgRevenue * float64(segment.Size)
	}

	return map[string]interface{}{
		"method":          method,
		"total_segments":  len(customerSegments),
		"total_customers": totalCustomers,
		"total_revenue":   totalRevenue,
		"segments":        customerSegments,
		"insights":        h.generateSegmentInsights(customerSegments),
		"segmented_at":    time.Now().Format(time.RFC3339),
	}, nil
}

func (h *BusinessIntelligenceHandler) inventoryOptimization(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	category := h.getStringDefault(args, "category", "all")
	includeReorderPoints := h.getBoolDefault(args, "include_reorder_points", false)

	// Filter inventory by category
	var filteredInventory []InventoryItem
	for _, item := range h.inventoryData {
		if category == "all" || item.Category == category {
			filteredInventory = append(filteredInventory, item)
		}
	}

	// Analyze inventory
	analysis := h.analyzeInventory(filteredInventory)

	result := map[string]interface{}{
		"category":        category,
		"items_analyzed":  len(filteredInventory),
		"analysis":        analysis,
		"recommendations": h.generateInventoryRecommendations(filteredInventory),
		"analyzed_at":     time.Now().Format(time.RFC3339),
	}

	if includeReorderPoints {
		reorderPoints := h.calculateReorderPoints(filteredInventory)
		result["reorder_points"] = reorderPoints
	}

	return result, nil
}

func (h *BusinessIntelligenceHandler) financialAnalysis(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	period, err := h.getString(args, "period")
	if err != nil {
		return nil, err
	}

	includeProjections := h.getBoolDefault(args, "include_projections", false)

	// Calculate financial metrics
	revenue := h.calculateRevenue(period)
	costs := h.calculateCosts(period)
	profit := revenue - costs
	margin := (profit / revenue) * 100

	analysis := map[string]interface{}{
		"period":      period,
		"revenue":     revenue,
		"costs":       costs,
		"profit":      profit,
		"margin":      margin,
		"ratios":      h.calculateFinancialRatios(revenue, costs, profit),
		"analyzed_at": time.Now().Format(time.RFC3339),
	}

	if includeProjections {
		projections := h.generateFinancialProjections(revenue, costs, profit)
		analysis["projections"] = projections
	}

	return analysis, nil
}

// Helper methods for calculations and data generation
func generateMockSalesData() []SalesData {
	var data []SalesData
	channels := []string{"online", "retail", "wholesale"}
	categories := []string{"electronics", "accessories", "software"}

	for i := 0; i < 90; i++ {
		date := time.Now().AddDate(0, 0, -i)
		for _, channel := range channels {
			for _, category := range categories {
				data = append(data, SalesData{
					Date:     date,
					Channel:  channel,
					Revenue:  float64(1000 + i*10 + len(channel)*100),
					Orders:   10 + i/3,
					Units:    20 + i/2,
					Category: category,
				})
			}
		}
	}
	return data
}

func generateMockInventoryData() []InventoryItem {
	return []InventoryItem{
		{ProductID: "prod_001", Name: "Laptop", Category: "electronics", Stock: 50, ReorderPoint: 10, TurnoverRate: 12.0, DaysOfStock: 30},
		{ProductID: "prod_002", Name: "Mouse", Category: "accessories", Stock: 200, ReorderPoint: 50, TurnoverRate: 24.0, DaysOfStock: 15},
		{ProductID: "prod_003", Name: "Software License", Category: "software", Stock: 1000, ReorderPoint: 100, TurnoverRate: 6.0, DaysOfStock: 60},
		{ProductID: "prod_004", Name: "Keyboard", Category: "accessories", Stock: 75, ReorderPoint: 20, TurnoverRate: 18.0, DaysOfStock: 20},
		{ProductID: "prod_005", Name: "Monitor", Category: "electronics", Stock: 25, ReorderPoint: 5, TurnoverRate: 8.0, DaysOfStock: 45},
	}
}

func (h *BusinessIntelligenceHandler) calculateTotalRevenue(period string) float64 {
	total := 0.0
	for _, sale := range h.salesData {
		if h.isInPeriod(sale.Date, period) {
			total += sale.Revenue
		}
	}
	return total
}

func (h *BusinessIntelligenceHandler) calculateTotalOrders(period string) int {
	total := 0
	for _, sale := range h.salesData {
		if h.isInPeriod(sale.Date, period) {
			total += sale.Orders
		}
	}
	return total
}

func (h *BusinessIntelligenceHandler) calculatePreviousPeriodRevenue(period string) float64 {
	// Simplified calculation for demo
	return h.calculateTotalRevenue(period) * 0.9 // Assume 10% growth
}

func (h *BusinessIntelligenceHandler) isInPeriod(date time.Time, period string) bool {
	now := time.Now()
	switch period {
	case "daily":
		return date.After(now.AddDate(0, 0, -1))
	case "weekly":
		return date.After(now.AddDate(0, 0, -7))
	case "monthly":
		return date.After(now.AddDate(0, -1, 0))
	case "quarterly":
		return date.After(now.AddDate(0, -3, 0))
	default:
		return true
	}
}

func (h *BusinessIntelligenceHandler) generateExecutiveSummary() map[string]interface{} {
	return map[string]interface{}{
		"key_highlights": []string{
			"Revenue growth of 15% compared to previous period",
			"Customer acquisition up 8%",
			"Inventory turnover improved by 12%",
		},
		"top_performers":   []string{"Electronics category", "Online channel", "Premium customers"},
		"areas_of_concern": []string{"Wholesale channel declining", "High inventory in accessories"},
	}
}

func (h *BusinessIntelligenceHandler) generateSalesBreakdown() map[string]interface{} {
	return map[string]interface{}{
		"by_channel": map[string]float64{
			"online":    45000.0,
			"retail":    35000.0,
			"wholesale": 20000.0,
		},
		"by_category": map[string]float64{
			"electronics": 50000.0,
			"accessories": 30000.0,
			"software":    20000.0,
		},
	}
}

func (h *BusinessIntelligenceHandler) generateOperationalMetrics() map[string]interface{} {
	return map[string]interface{}{
		"fulfillment_rate":      98.5,
		"avg_processing_time":   "2.3 hours",
		"inventory_turnover":    12.5,
		"customer_satisfaction": 4.7,
	}
}

func (h *BusinessIntelligenceHandler) generateFinancialMetrics() map[string]interface{} {
	return map[string]interface{}{
		"gross_margin":     35.2,
		"operating_margin": 18.7,
		"cash_flow":        125000.0,
		"roi":              22.5,
	}
}

func (h *BusinessIntelligenceHandler) filterSalesDataByPeriod(period string) []SalesData {
	var filtered []SalesData
	cutoff := time.Now()

	switch period {
	case "7d":
		cutoff = cutoff.AddDate(0, 0, -7)
	case "30d":
		cutoff = cutoff.AddDate(0, 0, -30)
	case "90d":
		cutoff = cutoff.AddDate(0, 0, -90)
	case "1y":
		cutoff = cutoff.AddDate(-1, 0, 0)
	}

	for _, sale := range h.salesData {
		if sale.Date.After(cutoff) {
			filtered = append(filtered, sale)
		}
	}
	return filtered
}

func (h *BusinessIntelligenceHandler) calculateSalesTrends(data []SalesData) map[string]interface{} {
	if len(data) < 2 {
		return map[string]interface{}{"trend": "insufficient_data"}
	}

	// Group by date and calculate daily totals
	dailyTotals := make(map[string]float64)
	for _, sale := range data {
		dateKey := sale.Date.Format("2006-01-02")
		dailyTotals[dateKey] += sale.Revenue
	}

	// Calculate trend
	var revenues []float64
	var dates []string
	for date, revenue := range dailyTotals {
		dates = append(dates, date)
		revenues = append(revenues, revenue)
	}

	sort.Strings(dates)
	sortedRevenues := make([]float64, len(dates))
	for i, date := range dates {
		sortedRevenues[i] = dailyTotals[date]
	}

	// Simple linear trend calculation
	trend := "stable"
	if len(sortedRevenues) > 1 {
		first := sortedRevenues[0]
		last := sortedRevenues[len(sortedRevenues)-1]
		change := ((last - first) / first) * 100

		if change > 5 {
			trend = "increasing"
		} else if change < -5 {
			trend = "decreasing"
		}
	}

	return map[string]interface{}{
		"trend":             trend,
		"data_points":       len(sortedRevenues),
		"avg_daily_revenue": h.average(sortedRevenues),
		"min_daily_revenue": h.min(sortedRevenues),
		"max_daily_revenue": h.max(sortedRevenues),
	}
}

func (h *BusinessIntelligenceHandler) generateSalesForecast(data []SalesData) map[string]interface{} {
	// Simple forecast based on recent trend
	recentRevenue := h.calculateRecentAverage(data, 7)

	return map[string]interface{}{
		"next_7_days":  recentRevenue * 7,
		"next_30_days": recentRevenue * 30,
		"confidence":   "medium",
		"method":       "moving_average",
	}
}

func (h *BusinessIntelligenceHandler) generateRFMSegments(count int) []CustomerSegment {
	return []CustomerSegment{
		{ID: "champions", Name: "Champions", Size: 150, AvgRevenue: 2500, Frequency: 12, Recency: 5, Description: "High value, frequent, recent customers"},
		{ID: "loyal", Name: "Loyal Customers", Size: 300, AvgRevenue: 1800, Frequency: 8, Recency: 15, Description: "Regular customers with good value"},
		{ID: "potential", Name: "Potential Loyalists", Size: 200, AvgRevenue: 1200, Frequency: 4, Recency: 10, Description: "Recent customers with potential"},
		{ID: "at_risk", Name: "At Risk", Size: 100, AvgRevenue: 800, Frequency: 2, Recency: 45, Description: "Customers who may churn"},
		{ID: "hibernating", Name: "Hibernating", Size: 75, AvgRevenue: 400, Frequency: 1, Recency: 90, Description: "Inactive customers"},
	}[:count]
}

func (h *BusinessIntelligenceHandler) generateBehavioralSegments(count int) []CustomerSegment {
	return []CustomerSegment{
		{ID: "power_users", Name: "Power Users", Size: 120, AvgRevenue: 3000, Description: "Heavy platform users"},
		{ID: "bargain_hunters", Name: "Bargain Hunters", Size: 250, AvgRevenue: 600, Description: "Price-sensitive customers"},
		{ID: "premium_seekers", Name: "Premium Seekers", Size: 80, AvgRevenue: 4000, Description: "Quality-focused customers"},
		{ID: "occasional_buyers", Name: "Occasional Buyers", Size: 180, AvgRevenue: 800, Description: "Infrequent purchasers"},
	}[:count]
}

func (h *BusinessIntelligenceHandler) generateDemographicSegments(count int) []CustomerSegment {
	return []CustomerSegment{
		{ID: "millennials", Name: "Millennials", Size: 400, AvgRevenue: 1500, Description: "Age 25-40, tech-savvy"},
		{ID: "gen_x", Name: "Generation X", Size: 300, AvgRevenue: 2200, Description: "Age 40-55, established careers"},
		{ID: "boomers", Name: "Baby Boomers", Size: 200, AvgRevenue: 1800, Description: "Age 55+, traditional preferences"},
		{ID: "gen_z", Name: "Generation Z", Size: 150, AvgRevenue: 800, Description: "Age 18-25, mobile-first"},
	}[:count]
}

func (h *BusinessIntelligenceHandler) generateSegmentInsights(segments []CustomerSegment) []string {
	insights := []string{
		"Champions segment drives 40% of total revenue",
		"At-risk customers need immediate retention campaigns",
		"Potential loyalists show high conversion opportunity",
	}

	// Find highest value segment
	var highestValue CustomerSegment
	for _, segment := range segments {
		if segment.AvgRevenue > highestValue.AvgRevenue {
			highestValue = segment
		}
	}

	insights = append(insights, fmt.Sprintf("%s segment has highest average revenue of $%.2f", highestValue.Name, highestValue.AvgRevenue))

	return insights
}

func (h *BusinessIntelligenceHandler) analyzeInventory(items []InventoryItem) map[string]interface{} {
	totalValue := 0.0
	lowStockItems := 0
	highTurnoverItems := 0

	for _, item := range items {
		totalValue += float64(item.Stock) * 100 // Assume $100 average cost
		if item.Stock <= item.ReorderPoint {
			lowStockItems++
		}
		if item.TurnoverRate > 15 {
			highTurnoverItems++
		}
	}

	return map[string]interface{}{
		"total_items":         len(items),
		"total_value":         totalValue,
		"low_stock_items":     lowStockItems,
		"high_turnover_items": highTurnoverItems,
		"avg_turnover_rate":   h.calculateAvgTurnover(items),
	}
}

func (h *BusinessIntelligenceHandler) generateInventoryRecommendations(items []InventoryItem) []string {
	var recommendations []string

	for _, item := range items {
		if item.Stock <= item.ReorderPoint {
			recommendations = append(recommendations, fmt.Sprintf("Reorder %s - stock below reorder point", item.Name))
		}
		if item.DaysOfStock < 15 {
			recommendations = append(recommendations, fmt.Sprintf("Increase stock for %s - only %d days remaining", item.Name, item.DaysOfStock))
		}
		if item.TurnoverRate < 6 {
			recommendations = append(recommendations, fmt.Sprintf("Consider promotion for %s - low turnover rate", item.Name))
		}
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Inventory levels are optimal")
	}

	return recommendations
}

func (h *BusinessIntelligenceHandler) calculateReorderPoints(items []InventoryItem) map[string]int {
	reorderPoints := make(map[string]int)
	for _, item := range items {
		// Simple reorder point calculation: (average daily usage * lead time) + safety stock
		avgDailyUsage := int(item.TurnoverRate / 30) // Approximate daily usage
		leadTime := 7                                // Assume 7 days lead time
		safetyStock := avgDailyUsage * 3             // 3 days safety stock

		reorderPoints[item.ProductID] = (avgDailyUsage * leadTime) + safetyStock
	}
	return reorderPoints
}

func (h *BusinessIntelligenceHandler) calculateRevenue(period string) float64 {
	return h.calculateTotalRevenue(period)
}

func (h *BusinessIntelligenceHandler) calculateCosts(period string) float64 {
	// Simplified cost calculation (typically 65% of revenue)
	return h.calculateRevenue(period) * 0.65
}

func (h *BusinessIntelligenceHandler) calculateFinancialRatios(revenue, costs, profit float64) map[string]float64 {
	return map[string]float64{
		"gross_margin":    (profit / revenue) * 100,
		"cost_ratio":      (costs / revenue) * 100,
		"profit_margin":   (profit / revenue) * 100,
		"return_on_sales": (profit / revenue) * 100,
	}
}

func (h *BusinessIntelligenceHandler) generateFinancialProjections(revenue, costs, profit float64) map[string]interface{} {
	// Simple growth projections
	growthRate := 0.15 // Assume 15% growth

	return map[string]interface{}{
		"next_quarter": map[string]float64{
			"revenue": revenue * (1 + growthRate),
			"costs":   costs * (1 + growthRate*0.8),  // Costs grow slower
			"profit":  profit * (1 + growthRate*1.2), // Profit grows faster
		},
		"next_year": map[string]float64{
			"revenue": revenue * math.Pow(1+growthRate, 4),
			"costs":   costs * math.Pow(1+growthRate*0.8, 4),
			"profit":  profit * math.Pow(1+growthRate*1.2, 4),
		},
		"assumptions": []string{
			"15% quarterly growth rate",
			"Cost efficiency improvements",
			"Market conditions remain stable",
		},
	}
}

// Utility functions
func (h *BusinessIntelligenceHandler) average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func (h *BusinessIntelligenceHandler) min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
	}
	return min
}

func (h *BusinessIntelligenceHandler) max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	max := values[0]
	for _, v := range values {
		if v > max {
			max = v
		}
	}
	return max
}

func (h *BusinessIntelligenceHandler) calculateRecentAverage(data []SalesData, days int) float64 {
	cutoff := time.Now().AddDate(0, 0, -days)
	total := 0.0
	count := 0

	for _, sale := range data {
		if sale.Date.After(cutoff) {
			total += sale.Revenue
			count++
		}
	}

	if count == 0 {
		return 0
	}
	return total / float64(count)
}

func (h *BusinessIntelligenceHandler) calculateAvgTurnover(items []InventoryItem) float64 {
	if len(items) == 0 {
		return 0
	}

	total := 0.0
	for _, item := range items {
		total += item.TurnoverRate
	}
	return total / float64(len(items))
}

func (h *BusinessIntelligenceHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *BusinessIntelligenceHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *BusinessIntelligenceHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *BusinessIntelligenceHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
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

// StartBusinessIntelligenceServer starts the Business Intelligence MCP server
func StartBusinessIntelligenceServer() {
	// Create server
	s := server.NewServer("Business Intelligence MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8091),
	)

	// Register business intelligence tool
	biTool := NewBusinessIntelligenceTool()
	biHandler := NewBusinessIntelligenceHandler()

	if err := s.RegisterTool(biTool, biHandler); err != nil {
		log.Fatalf("Failed to register business intelligence tool: %v", err)
	}

	// Register data aggregation tool (placeholder for future implementation)
	// dataTool := NewDataAggregationTool()
	// dataHandler := NewDataAggregationHandler() // Would be implemented similarly

	fmt.Println("Starting Business Intelligence MCP Server on :8091")
	fmt.Println("Complex BI Workflow Features:")
	fmt.Println("  - Executive dashboards and KPI tracking")
	fmt.Println("  - Sales trend analysis and forecasting")
	fmt.Println("  - Customer segmentation and analytics")
	fmt.Println("  - Inventory optimization recommendations")
	fmt.Println("  - Financial analysis and projections")
	fmt.Println("  - Multi-source data aggregation")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example BI workflow:")
	fmt.Println(`  curl -X POST http://localhost:8091/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"business_intelligence","operation_name":"generate_dashboard","arguments":{"time_period":"monthly","dashboard_type":"executive"}}'`)

	if err := s.Start(":8091"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
