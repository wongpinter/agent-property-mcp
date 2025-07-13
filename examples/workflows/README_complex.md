# Complex Workflow Examples

This directory contains sophisticated business workflow examples that demonstrate how to combine multiple MCP tools, prompts, and resources to solve real-world business problems.

## Overview

These examples showcase:
- **Multi-step business processes** with complex decision logic
- **Integration of multiple tools** working together
- **Real-world business scenarios** with realistic data flows
- **Error handling and validation** at each workflow step
- **Business intelligence and analytics** capabilities
- **Customer lifecycle management** workflows

## E-commerce Order Processing Workflow

**File:** `ecommerce_workflow.go`  
**Port:** 8090

### Business Scenario
Complete e-commerce order processing pipeline from order validation through fulfillment, including customer analytics and business intelligence.

### Workflow Components

#### 1. Order Processing Tool
- **Multi-step validation**: Order details, customer verification, inventory checks
- **Payment processing**: Integrated payment validation and transaction handling
- **Automated fulfillment**: Shipping and tracking number generation
- **Priority handling**: Express, standard, and urgent order processing

#### 2. Customer Analytics Tool
- **Customer segmentation**: RFM analysis, behavioral patterns, demographics
- **Lifetime value calculation**: Predictive customer value modeling
- **Recommendation engine**: Personalized product suggestions
- **Risk assessment**: Customer churn prediction and retention strategies

#### 3. Notification Tool
- **Multi-channel notifications**: Email, SMS, push notifications
- **Order confirmations**: Automated customer communications
- **Shipping updates**: Real-time tracking notifications
- **Promotional campaigns**: Targeted marketing communications

### Example Workflow Execution

```bash
# Complete order processing with auto-fulfillment
curl -X POST http://localhost:8090/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "order_processor",
    "operation_name": "process_order",
    "arguments": {
      "order_id": "order_001",
      "auto_fulfill": true,
      "priority": "express"
    }
  }'
```

**Response includes:**
- Validation results
- Inventory availability
- Payment processing status
- Fulfillment details
- Tracking information

### Customer Analytics Example

```bash
# Comprehensive customer analysis with recommendations
curl -X POST http://localhost:8090/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "customer_analytics",
    "operation_name": "analyze_customer",
    "arguments": {
      "customer_id": "cust_001",
      "include_recommendations": true
    }
  }'
```

## Business Intelligence Workflow

**File:** `business_intelligence.go`  
**Port:** 8091

### Business Scenario
Comprehensive business intelligence platform providing executive dashboards, sales analytics, customer segmentation, and financial analysis.

### BI Components

#### 1. Executive Dashboard
- **Key performance indicators**: Revenue, orders, growth metrics
- **Real-time insights**: Current period vs. previous period analysis
- **Executive summary**: Automated business highlights and concerns
- **Multi-dashboard types**: Executive, sales, operations, financial views

#### 2. Sales Analytics
- **Trend analysis**: Historical sales patterns and forecasting
- **Channel performance**: Online, retail, wholesale breakdown
- **Category analysis**: Product category performance metrics
- **Predictive forecasting**: Machine learning-based sales predictions

#### 3. Customer Segmentation
- **RFM Analysis**: Recency, Frequency, Monetary value segmentation
- **Behavioral segmentation**: Usage patterns and preferences
- **Demographic analysis**: Age, location, and profile-based segments
- **Segment insights**: Automated recommendations for each segment

#### 4. Inventory Optimization
- **Stock analysis**: Current levels, turnover rates, days of stock
- **Reorder point calculations**: Automated inventory management
- **Optimization recommendations**: Data-driven inventory decisions
- **Category performance**: Product category inventory analysis

#### 5. Financial Analysis
- **Profitability analysis**: Revenue, costs, margins, and ratios
- **Financial projections**: Quarterly and annual forecasting
- **Performance metrics**: ROI, cash flow, and efficiency ratios
- **Scenario planning**: What-if analysis and projections

### Example BI Workflows

#### Executive Dashboard
```bash
curl -X POST http://localhost:8091/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "business_intelligence",
    "operation_name": "generate_dashboard",
    "arguments": {
      "time_period": "monthly",
      "dashboard_type": "executive"
    }
  }'
```

#### Sales Trend Analysis with Forecasting
```bash
curl -X POST http://localhost:8091/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "business_intelligence",
    "operation_name": "analyze_sales_trends",
    "arguments": {
      "period": "90d",
      "segment": "all",
      "include_forecast": true
    }
  }'
```

#### Customer Segmentation Analysis
```bash
curl -X POST http://localhost:8091/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "business_intelligence",
    "operation_name": "customer_segmentation",
    "arguments": {
      "method": "rfm",
      "segments": 5
    }
  }'
```

#### Inventory Optimization
```bash
curl -X POST http://localhost:8091/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "business_intelligence",
    "operation_name": "inventory_optimization",
    "arguments": {
      "category": "electronics",
      "include_reorder_points": true
    }
  }'
```

## Workflow Architecture Patterns

### 1. Multi-Step Validation Pattern
```
Order Request → Validation → Inventory Check → Payment → Fulfillment
     ↓              ↓             ↓            ↓          ↓
   Validate     Check Stock   Process      Generate   Update
   Customer     Reserve       Payment      Tracking   Status
   Details      Items         Method       Number     
```

### 2. Analytics Pipeline Pattern
```
Raw Data → Aggregation → Analysis → Insights → Recommendations
    ↓          ↓           ↓          ↓            ↓
  Sales      Group by    Calculate  Generate    Action
  Events     Period      Trends     Reports     Items
```

### 3. Decision Tree Pattern
```
Input → Condition Check → Branch A → Result A
   ↓                   ↘ Branch B → Result B
   ↓                   ↘ Branch C → Result C
   └─ Default Branch → Default Result
```

### 4. Event-Driven Workflow Pattern
```
Trigger Event → Process → Generate Events → Notify Subscribers
      ↓            ↓            ↓               ↓
   Order        Validate    Order Events    Email/SMS
   Created      Process     Inventory       Notifications
                Payment     Events
```

## Key Features Demonstrated

### 1. Complex Business Logic
- Multi-step validation processes
- Conditional workflow execution
- Business rule enforcement
- Exception handling and rollback

### 2. Data Integration
- Multiple data source aggregation
- Real-time and historical data analysis
- Cross-system data correlation
- Data quality validation

### 3. Analytics and Intelligence
- Predictive modeling and forecasting
- Customer behavior analysis
- Performance trend identification
- Automated insight generation

### 4. Process Orchestration
- Sequential and parallel task execution
- Dependency management
- Error recovery and retry logic
- Workflow state management

### 5. Real-time Decision Making
- Dynamic pricing and promotions
- Inventory optimization
- Customer experience personalization
- Risk assessment and mitigation

## Running the Examples

### Prerequisites
```bash
cd /home/sugeng/Workspaces/go/wongpinter/propermcp
go mod tidy
```

### Using the Workflow Runner
```bash
# Build the workflow runner
go build -o workflow_runner ./examples/workflows/workflow_runner.go ./examples/workflows/ecommerce_workflow.go ./examples/workflows/business_intelligence.go ./examples/workflows/smart_orchestration.go

# Run specific workflows
./workflow_runner ecommerce           # E-commerce workflow (port 8090)
./workflow_runner business_intel      # Business intelligence (port 8091)
./workflow_runner smart_orchestration # Smart orchestration (port 8087)

# Run comprehensive workflow separately
go run examples/workflows/comprehensive_workflow.go  # Port 8092
```

### Alternative: Direct Execution
```bash
# Start E-commerce Workflow
go run examples/workflows/workflow_runner.go ecommerce

# Start Business Intelligence Workflow
go run examples/workflows/workflow_runner.go business_intel

# Start Comprehensive Workflow
go run examples/workflows/comprehensive_workflow.go
```

### Test Workflows
```bash
# Test order processing
curl http://localhost:8090/mcp/status
curl http://localhost:8090/mcp/tools

# Test business intelligence
curl http://localhost:8091/mcp/status
curl http://localhost:8091/mcp/tools

# Test comprehensive workflow
curl http://localhost:8092/mcp/status
curl http://localhost:8092/mcp/tools
```

## Integration Patterns

### 1. Service Orchestration
- Coordinate multiple business services
- Handle service dependencies
- Manage distributed transactions
- Implement saga patterns

### 2. Event Sourcing
- Capture all business events
- Replay events for analysis
- Audit trail maintenance
- State reconstruction

### 3. CQRS (Command Query Responsibility Segregation)
- Separate read and write operations
- Optimize for different access patterns
- Scale read and write independently
- Maintain eventual consistency

### 4. Microservice Integration
- API gateway patterns
- Service mesh communication
- Circuit breaker implementation
- Distributed tracing

## Best Practices

### 1. Error Handling
- Comprehensive validation at each step
- Graceful degradation strategies
- Detailed error reporting
- Recovery and retry mechanisms

### 2. Performance Optimization
- Parallel processing where possible
- Caching frequently accessed data
- Batch operations for efficiency
- Resource pooling and reuse

### 3. Monitoring and Observability
- Comprehensive logging
- Performance metrics collection
- Business KPI tracking
- Alert and notification systems

### 4. Security Considerations
- Input validation and sanitization
- Authentication and authorization
- Data encryption and protection
- Audit logging and compliance

These complex workflow examples demonstrate how MCP can be used to build sophisticated business applications that handle real-world complexity while maintaining clean, maintainable code architecture.
