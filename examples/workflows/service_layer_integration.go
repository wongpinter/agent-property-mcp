package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// Domain Models - These represent your existing business entities
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Order struct {
	ID        string      `json:"id"`
	UserID    string      `json:"user_id"`
	Items     []OrderItem `json:"items"`
	Total     float64     `json:"total"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

type OrderItem struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Category    string  `json:"category"`
}

// Service Layer Interfaces - These represent your existing business services
type UserService interface {
	GetUser(ctx context.Context, id string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, limit, offset int) ([]*User, error)
}

type OrderService interface {
	GetOrder(ctx context.Context, id string) (*Order, error)
	CreateOrder(ctx context.Context, order *Order) error
	UpdateOrderStatus(ctx context.Context, id, status string) error
	GetUserOrders(ctx context.Context, userID string) ([]*Order, error)
	CancelOrder(ctx context.Context, id string) error
}

type ProductService interface {
	GetProduct(ctx context.Context, id string) (*Product, error)
	ListProducts(ctx context.Context, category string, limit, offset int) ([]*Product, error)
	UpdateStock(ctx context.Context, id string, quantity int) error
	CheckAvailability(ctx context.Context, id string, quantity int) (bool, error)
}

// Concrete Service Implementations - These simulate your existing business logic
type userServiceImpl struct {
	users map[string]*User // In-memory store for demo
}

func NewUserService() UserService {
	return &userServiceImpl{
		users: map[string]*User{
			"user1": {ID: "user1", Name: "John Doe", Email: "john@example.com", Role: "customer", CreatedAt: time.Now()},
			"user2": {ID: "user2", Name: "Jane Smith", Email: "jane@example.com", Role: "admin", CreatedAt: time.Now()},
		},
	}
}

func (s *userServiceImpl) GetUser(ctx context.Context, id string) (*User, error) {
	user, exists := s.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", id)
	}
	return user, nil
}

func (s *userServiceImpl) CreateUser(ctx context.Context, user *User) error {
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	s.users[user.ID] = user
	return nil
}

func (s *userServiceImpl) UpdateUser(ctx context.Context, user *User) error {
	if _, exists := s.users[user.ID]; !exists {
		return fmt.Errorf("user not found: %s", user.ID)
	}
	user.UpdatedAt = time.Now()
	s.users[user.ID] = user
	return nil
}

func (s *userServiceImpl) DeleteUser(ctx context.Context, id string) error {
	if _, exists := s.users[id]; !exists {
		return fmt.Errorf("user not found: %s", id)
	}
	delete(s.users, id)
	return nil
}

func (s *userServiceImpl) ListUsers(ctx context.Context, limit, offset int) ([]*User, error) {
	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	// Simple pagination
	start := offset
	end := offset + limit
	if start >= len(users) {
		return []*User{}, nil
	}
	if end > len(users) {
		end = len(users)
	}

	return users[start:end], nil
}

type orderServiceImpl struct {
	orders map[string]*Order
}

func NewOrderService() OrderService {
	return &orderServiceImpl{
		orders: map[string]*Order{
			"order1": {
				ID: "order1", UserID: "user1",
				Items: []OrderItem{{ProductID: "prod1", Quantity: 2, Price: 99.99}},
				Total: 199.98, Status: "pending", CreatedAt: time.Now(),
			},
		},
	}
}

func (s *orderServiceImpl) GetOrder(ctx context.Context, id string) (*Order, error) {
	order, exists := s.orders[id]
	if !exists {
		return nil, fmt.Errorf("order not found: %s", id)
	}
	return order, nil
}

func (s *orderServiceImpl) CreateOrder(ctx context.Context, order *Order) error {
	order.CreatedAt = time.Now()
	s.orders[order.ID] = order
	return nil
}

func (s *orderServiceImpl) UpdateOrderStatus(ctx context.Context, id, status string) error {
	order, exists := s.orders[id]
	if !exists {
		return fmt.Errorf("order not found: %s", id)
	}
	order.Status = status
	return nil
}

func (s *orderServiceImpl) GetUserOrders(ctx context.Context, userID string) ([]*Order, error) {
	var userOrders []*Order
	for _, order := range s.orders {
		if order.UserID == userID {
			userOrders = append(userOrders, order)
		}
	}
	return userOrders, nil
}

func (s *orderServiceImpl) CancelOrder(ctx context.Context, id string) error {
	return s.UpdateOrderStatus(ctx, id, "cancelled")
}

// MCP Tool Adapters - These adapt your services to MCP tools
type UserManagementTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewUserManagementTool() *UserManagementTool {
	return &UserManagementTool{
		name:        "user_management",
		description: "User management operations integrated with existing UserService",
		operations: []mcp.Operation{
			{
				Name:        "get_user",
				Description: "Get user by ID",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("user_id", true, "User ID"),
				},
			},
			{
				Name:        "create_user",
				Description: "Create a new user",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("id", true, "User ID"),
					mcp.WithStringParameter("name", true, "User name"),
					mcp.WithStringParameter("email", true, "User email"),
					mcp.WithStringParameter("role", false, "User role", "customer", "admin", "moderator"),
				},
			},
			{
				Name:        "list_users",
				Description: "List users with pagination",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("limit", false, "Number of users to return (default: 10)"),
					mcp.WithNumberParameter("offset", false, "Number of users to skip (default: 0)"),
				},
			},
			{
				Name:        "update_user",
				Description: "Update user information",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("user_id", true, "User ID"),
					mcp.WithStringParameter("name", false, "New user name"),
					mcp.WithStringParameter("email", false, "New user email"),
					mcp.WithStringParameter("role", false, "New user role", "customer", "admin", "moderator"),
				},
			},
		},
	}
}

func (t *UserManagementTool) Name() string {
	return t.name
}

func (t *UserManagementTool) Description() string {
	return t.description
}

func (t *UserManagementTool) Operations() []mcp.Operation {
	return t.operations
}

// MCP Handler that adapts UserService to MCP protocol
type UserManagementHandler struct {
	userService UserService
}

func NewUserManagementHandler(userService UserService) *UserManagementHandler {
	return &UserManagementHandler{
		userService: userService,
	}
}

func (h *UserManagementHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "get_user":
		return h.getUser(ctx, args)
	case "create_user":
		return h.createUser(ctx, args)
	case "list_users":
		return h.listUsers(ctx, args)
	case "update_user":
		return h.updateUser(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *UserManagementHandler) getUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getString(args, "user_id")
	if err != nil {
		return nil, err
	}

	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return nil, mcp.NewMCPError("user_not_found", err.Error())
	}

	return user, nil
}

func (h *UserManagementHandler) createUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	id, err := h.getString(args, "id")
	if err != nil {
		return nil, err
	}

	name, err := h.getString(args, "name")
	if err != nil {
		return nil, err
	}

	email, err := h.getString(args, "email")
	if err != nil {
		return nil, err
	}

	role := h.getStringDefault(args, "role", "customer")

	user := &User{
		ID:    id,
		Name:  name,
		Email: email,
		Role:  role,
	}

	err = h.userService.CreateUser(ctx, user)
	if err != nil {
		return nil, mcp.NewMCPError("create_failed", err.Error())
	}

	return map[string]interface{}{
		"user":    user,
		"message": "User created successfully",
	}, nil
}

func (h *UserManagementHandler) listUsers(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	limit := int(h.getNumberDefault(args, "limit", 10))
	offset := int(h.getNumberDefault(args, "offset", 0))

	users, err := h.userService.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, mcp.NewMCPError("list_failed", err.Error())
	}

	return map[string]interface{}{
		"users":  users,
		"count":  len(users),
		"limit":  limit,
		"offset": offset,
	}, nil
}

func (h *UserManagementHandler) updateUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getString(args, "user_id")
	if err != nil {
		return nil, err
	}

	// Get existing user
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return nil, mcp.NewMCPError("user_not_found", err.Error())
	}

	// Update fields if provided
	if name, exists := args["name"]; exists {
		if nameStr, ok := name.(string); ok {
			user.Name = nameStr
		}
	}

	if email, exists := args["email"]; exists {
		if emailStr, ok := email.(string); ok {
			user.Email = emailStr
		}
	}

	if role, exists := args["role"]; exists {
		if roleStr, ok := role.(string); ok {
			user.Role = roleStr
		}
	}

	err = h.userService.UpdateUser(ctx, user)
	if err != nil {
		return nil, mcp.NewMCPError("update_failed", err.Error())
	}

	return map[string]interface{}{
		"user":    user,
		"message": "User updated successfully",
	}, nil
}

// Order Management Tool
type OrderManagementTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewOrderManagementTool() *OrderManagementTool {
	return &OrderManagementTool{
		name:        "order_management",
		description: "Order management operations integrated with existing OrderService",
		operations: []mcp.Operation{
			{
				Name:        "get_order",
				Description: "Get order by ID",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID"),
				},
			},
			{
				Name:        "get_user_orders",
				Description: "Get all orders for a user",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("user_id", true, "User ID"),
				},
			},
			{
				Name:        "update_order_status",
				Description: "Update order status",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("order_id", true, "Order ID"),
					mcp.WithStringParameter("status", true, "New status", "pending", "processing", "shipped", "delivered", "cancelled"),
				},
			},
		},
	}
}

func (t *OrderManagementTool) Name() string {
	return t.name
}

func (t *OrderManagementTool) Description() string {
	return t.description
}

func (t *OrderManagementTool) Operations() []mcp.Operation {
	return t.operations
}

// Order Management Handler
type OrderManagementHandler struct {
	orderService OrderService
	userService  UserService // For validation
}

func NewOrderManagementHandler(orderService OrderService, userService UserService) *OrderManagementHandler {
	return &OrderManagementHandler{
		orderService: orderService,
		userService:  userService,
	}
}

func (h *OrderManagementHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "get_order":
		return h.getOrder(ctx, args)
	case "get_user_orders":
		return h.getUserOrders(ctx, args)
	case "update_order_status":
		return h.updateOrderStatus(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *OrderManagementHandler) getOrder(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	order, err := h.orderService.GetOrder(ctx, orderID)
	if err != nil {
		return nil, mcp.NewMCPError("order_not_found", err.Error())
	}

	return order, nil
}

func (h *OrderManagementHandler) getUserOrders(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getString(args, "user_id")
	if err != nil {
		return nil, err
	}

	// Validate user exists
	_, err = h.userService.GetUser(ctx, userID)
	if err != nil {
		return nil, mcp.NewMCPError("user_not_found", err.Error())
	}

	orders, err := h.orderService.GetUserOrders(ctx, userID)
	if err != nil {
		return nil, mcp.NewMCPError("orders_fetch_failed", err.Error())
	}

	return map[string]interface{}{
		"user_id": userID,
		"orders":  orders,
		"count":   len(orders),
	}, nil
}

func (h *OrderManagementHandler) updateOrderStatus(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	orderID, err := h.getString(args, "order_id")
	if err != nil {
		return nil, err
	}

	status, err := h.getString(args, "status")
	if err != nil {
		return nil, err
	}

	// Validate order exists
	order, err := h.orderService.GetOrder(ctx, orderID)
	if err != nil {
		return nil, mcp.NewMCPError("order_not_found", err.Error())
	}

	err = h.orderService.UpdateOrderStatus(ctx, orderID, status)
	if err != nil {
		return nil, mcp.NewMCPError("status_update_failed", err.Error())
	}

	return map[string]interface{}{
		"order_id":   orderID,
		"old_status": order.Status,
		"new_status": status,
		"message":    "Order status updated successfully",
		"updated_at": time.Now().Format(time.RFC3339),
	}, nil
}

// Helper methods
func (h *UserManagementHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *UserManagementHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *UserManagementHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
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

func (h *OrderManagementHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func main2() {
	// Initialize your existing services (dependency injection)
	userService := NewUserService()
	orderService := NewOrderService()

	// Create MCP server
	s := server.NewServer("Service Layer Integration MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8088),
	)

	// Create MCP tools that adapt your services
	userTool := NewUserManagementTool()
	userHandler := NewUserManagementHandler(userService)

	orderTool := NewOrderManagementTool()
	orderHandler := NewOrderManagementHandler(orderService, userService)

	// Register tools with the MCP server
	if err := s.RegisterTool(userTool, userHandler); err != nil {
		log.Fatalf("Failed to register user management tool: %v", err)
	}

	if err := s.RegisterTool(orderTool, orderHandler); err != nil {
		log.Fatalf("Failed to register order management tool: %v", err)
	}

	fmt.Println("Starting Service Layer Integration MCP Server on :8088")
	fmt.Println("Architecture:")
	fmt.Println("  - MCP Tools act as adapters to existing services")
	fmt.Println("  - Business logic remains in service layer")
	fmt.Println("  - Clean separation of concerns")
	fmt.Println("  - Dependency injection for testability")
	fmt.Println()
	fmt.Println("Integrated Services:")
	fmt.Println("  - UserService (user management)")
	fmt.Println("  - OrderService (order management)")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8088/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"user_management","operation_name":"get_user","arguments":{"user_id":"user1"}}'`)
	fmt.Println()
	fmt.Println(`  curl -X POST http://localhost:8088/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"order_management","operation_name":"get_user_orders","arguments":{"user_id":"user1"}}'`)

	if err := s.Start(":8088"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
