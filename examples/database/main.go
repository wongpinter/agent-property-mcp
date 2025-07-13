package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"time"
	
	_ "github.com/mattn/go-sqlite3"
	
	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// DatabaseTool implements CRUD operations with connection pooling
type DatabaseTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewDatabaseTool() *DatabaseTool {
	return &DatabaseTool{
		name:        "database",
		description: "Database CRUD operations with connection pooling and transaction support",
		operations: []mcp.Operation{
			{
				Name:        "create_user",
				Description: "Create a new user",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("name", true, "User name"),
					mcp.WithStringParameter("email", true, "User email"),
					mcp.WithStringParameter("role", false, "User role", "user", "admin", "moderator"),
				},
			},
			{
				Name:        "get_user",
				Description: "Get user by ID",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("id", true, "User ID"),
				},
			},
			{
				Name:        "update_user",
				Description: "Update user information",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("id", true, "User ID"),
					mcp.WithStringParameter("name", false, "New user name"),
					mcp.WithStringParameter("email", false, "New user email"),
					mcp.WithStringParameter("role", false, "New user role", "user", "admin", "moderator"),
				},
			},
			{
				Name:        "delete_user",
				Description: "Delete user by ID",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("id", true, "User ID"),
				},
			},
			{
				Name:        "list_users",
				Description: "List users with pagination",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("page", false, "Page number (default: 1)"),
					mcp.WithNumberParameter("limit", false, "Items per page (default: 10)"),
					mcp.WithStringParameter("role", false, "Filter by role", "user", "admin", "moderator"),
				},
			},
			{
				Name:        "create_post",
				Description: "Create a new post",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("user_id", true, "Author user ID"),
					mcp.WithStringParameter("title", true, "Post title"),
					mcp.WithStringParameter("content", true, "Post content"),
					mcp.WithStringParameter("status", false, "Post status", "draft", "published", "archived"),
				},
			},
			{
				Name:        "get_user_posts",
				Description: "Get posts by user ID",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("user_id", true, "User ID"),
					mcp.WithStringParameter("status", false, "Filter by status", "draft", "published", "archived"),
				},
			},
			{
				Name:        "execute_transaction",
				Description: "Execute multiple operations in a transaction",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("operations", true, "JSON array of operations to execute"),
				},
			},
		},
	}
}

func (t *DatabaseTool) Name() string {
	return t.name
}

func (t *DatabaseTool) Description() string {
	return t.description
}

func (t *DatabaseTool) Operations() []mcp.Operation {
	return t.operations
}

// DatabaseHandler handles database operations
type DatabaseHandler struct {
	db *sql.DB
}

func NewDatabaseHandler(db *sql.DB) *DatabaseHandler {
	return &DatabaseHandler{db: db}
}

func (h *DatabaseHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "create_user":
		return h.createUser(ctx, args)
	case "get_user":
		return h.getUser(ctx, args)
	case "update_user":
		return h.updateUser(ctx, args)
	case "delete_user":
		return h.deleteUser(ctx, args)
	case "list_users":
		return h.listUsers(ctx, args)
	case "create_post":
		return h.createPost(ctx, args)
	case "get_user_posts":
		return h.getUserPosts(ctx, args)
	case "execute_transaction":
		return h.executeTransaction(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *DatabaseHandler) createUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	name, err := h.getString(args, "name")
	if err != nil {
		return nil, err
	}
	
	email, err := h.getString(args, "email")
	if err != nil {
		return nil, err
	}
	
	role := h.getStringDefault(args, "role", "user")
	
	query := `INSERT INTO users (name, email, role, created_at) VALUES (?, ?, ?, ?)`
	result, err := h.db.ExecContext(ctx, query, name, email, role, time.Now())
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to create user", err.Error())
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to get user ID", err.Error())
	}
	
	return map[string]interface{}{
		"id":      id,
		"name":    name,
		"email":   email,
		"role":    role,
		"message": "user created successfully",
	}, nil
}

func (h *DatabaseHandler) getUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	id, err := h.getNumber(args, "id")
	if err != nil {
		return nil, err
	}
	
	query := `SELECT id, name, email, role, created_at FROM users WHERE id = ?`
	row := h.db.QueryRowContext(ctx, query, int64(id))
	
	var user struct {
		ID        int64     `json:"id"`
		Name      string    `json:"name"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		CreatedAt time.Time `json:"created_at"`
	}
	
	err = row.Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, mcp.NewMCPError("user_not_found", "user not found")
		}
		return nil, mcp.NewMCPError("database_error", "failed to get user", err.Error())
	}
	
	return user, nil
}

func (h *DatabaseHandler) updateUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	id, err := h.getNumber(args, "id")
	if err != nil {
		return nil, err
	}
	
	// Build dynamic update query
	setParts := []string{}
	values := []interface{}{}
	
	if name, exists := args["name"]; exists {
		setParts = append(setParts, "name = ?")
		values = append(values, name)
	}
	
	if email, exists := args["email"]; exists {
		setParts = append(setParts, "email = ?")
		values = append(values, email)
	}
	
	if role, exists := args["role"]; exists {
		setParts = append(setParts, "role = ?")
		values = append(values, role)
	}
	
	if len(setParts) == 0 {
		return nil, mcp.NewMCPError("validation_error", "no fields to update")
	}
	
	setParts = append(setParts, "updated_at = ?")
	values = append(values, time.Now())
	values = append(values, int64(id))
	
	query := fmt.Sprintf("UPDATE users SET %s WHERE id = ?", 
		fmt.Sprintf("%s", setParts[0]))
	for i := 1; i < len(setParts); i++ {
		query = fmt.Sprintf("%s, %s", query, setParts[i])
	}
	
	result, err := h.db.ExecContext(ctx, query, values...)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to update user", err.Error())
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to get affected rows", err.Error())
	}
	
	if rowsAffected == 0 {
		return nil, mcp.NewMCPError("user_not_found", "user not found")
	}
	
	return map[string]interface{}{
		"id":            int64(id),
		"rows_affected": rowsAffected,
		"message":       "user updated successfully",
	}, nil
}

func (h *DatabaseHandler) deleteUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	id, err := h.getNumber(args, "id")
	if err != nil {
		return nil, err
	}
	
	// Start transaction to delete user and their posts
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to start transaction", err.Error())
	}
	defer tx.Rollback()
	
	// Delete user's posts first
	_, err = tx.ExecContext(ctx, "DELETE FROM posts WHERE user_id = ?", int64(id))
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to delete user posts", err.Error())
	}
	
	// Delete user
	result, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id = ?", int64(id))
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to delete user", err.Error())
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to get affected rows", err.Error())
	}
	
	if rowsAffected == 0 {
		return nil, mcp.NewMCPError("user_not_found", "user not found")
	}
	
	if err = tx.Commit(); err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to commit transaction", err.Error())
	}
	
	return map[string]interface{}{
		"id":      int64(id),
		"message": "user and related posts deleted successfully",
	}, nil
}

func (h *DatabaseHandler) listUsers(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	page := int(h.getNumberDefault(args, "page", 1))
	limit := int(h.getNumberDefault(args, "limit", 10))
	role := h.getStringDefault(args, "role", "")
	
	offset := (page - 1) * limit
	
	// Build query with optional role filter
	query := "SELECT id, name, email, role, created_at FROM users"
	countQuery := "SELECT COUNT(*) FROM users"
	values := []interface{}{}
	
	if role != "" {
		query += " WHERE role = ?"
		countQuery += " WHERE role = ?"
		values = append(values, role)
	}
	
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	queryValues := append(values, limit, offset)
	
	// Get total count
	var total int64
	err := h.db.QueryRowContext(ctx, countQuery, values...).Scan(&total)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to count users", err.Error())
	}
	
	// Get users
	rows, err := h.db.QueryContext(ctx, query, queryValues...)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to list users", err.Error())
	}
	defer rows.Close()
	
	var users []map[string]interface{}
	for rows.Next() {
		var id int64
		var name, email, userRole string
		var createdAt time.Time
		
		err := rows.Scan(&id, &name, &email, &userRole, &createdAt)
		if err != nil {
			return nil, mcp.NewMCPError("database_error", "failed to scan user", err.Error())
		}
		
		users = append(users, map[string]interface{}{
			"id":         id,
			"name":       name,
			"email":      email,
			"role":       userRole,
			"created_at": createdAt.Format(time.RFC3339),
		})
	}
	
	return map[string]interface{}{
		"users":      users,
		"pagination": map[string]interface{}{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	}, nil
}

func (h *DatabaseHandler) createPost(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getNumber(args, "user_id")
	if err != nil {
		return nil, err
	}
	
	title, err := h.getString(args, "title")
	if err != nil {
		return nil, err
	}
	
	content, err := h.getString(args, "content")
	if err != nil {
		return nil, err
	}
	
	status := h.getStringDefault(args, "status", "draft")
	
	// Verify user exists
	var exists bool
	err = h.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", int64(userID)).Scan(&exists)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to verify user", err.Error())
	}
	if !exists {
		return nil, mcp.NewMCPError("user_not_found", "user not found")
	}
	
	query := `INSERT INTO posts (user_id, title, content, status, created_at) VALUES (?, ?, ?, ?, ?)`
	result, err := h.db.ExecContext(ctx, query, int64(userID), title, content, status, time.Now())
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to create post", err.Error())
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to get post ID", err.Error())
	}
	
	return map[string]interface{}{
		"id":      id,
		"user_id": int64(userID),
		"title":   title,
		"content": content,
		"status":  status,
		"message": "post created successfully",
	}, nil
}

func (h *DatabaseHandler) getUserPosts(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	userID, err := h.getNumber(args, "user_id")
	if err != nil {
		return nil, err
	}
	
	status := h.getStringDefault(args, "status", "")
	
	query := "SELECT id, title, content, status, created_at FROM posts WHERE user_id = ?"
	values := []interface{}{int64(userID)}
	
	if status != "" {
		query += " AND status = ?"
		values = append(values, status)
	}
	
	query += " ORDER BY created_at DESC"
	
	rows, err := h.db.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, mcp.NewMCPError("database_error", "failed to get user posts", err.Error())
	}
	defer rows.Close()
	
	var posts []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, content, postStatus string
		var createdAt time.Time
		
		err := rows.Scan(&id, &title, &content, &postStatus, &createdAt)
		if err != nil {
			return nil, mcp.NewMCPError("database_error", "failed to scan post", err.Error())
		}
		
		posts = append(posts, map[string]interface{}{
			"id":         id,
			"title":      title,
			"content":    content,
			"status":     postStatus,
			"created_at": createdAt.Format(time.RFC3339),
		})
	}
	
	return map[string]interface{}{
		"user_id": int64(userID),
		"posts":   posts,
		"count":   len(posts),
	}, nil
}

func (h *DatabaseHandler) executeTransaction(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	// This is a simplified transaction example
	// In a real implementation, you'd parse the operations JSON and execute them
	return map[string]interface{}{
		"message": "transaction feature not fully implemented in this example",
		"note":    "this would execute multiple operations atomically",
	}, nil
}

// Helper methods
func (h *DatabaseHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *DatabaseHandler) getNumber(args map[string]interface{}, key string) (float64, error) {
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

func (h *DatabaseHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *DatabaseHandler) getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
	if value, exists := args[key]; exists {
		if num, err := h.getNumber(map[string]interface{}{key: value}, key); err == nil {
			return num
		}
	}
	return defaultValue
}

func initializeDatabase(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		role TEXT DEFAULT 'user',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		status TEXT DEFAULT 'draft',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users (id)
	);
	
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
	CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);
	CREATE INDEX IF NOT EXISTS idx_posts_status ON posts(status);
	`
	
	_, err := db.Exec(schema)
	return err
}

func main() {
	// Initialize database
	db, err := sql.Open("sqlite3", "./database_example.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()
	
	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	
	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	
	// Initialize schema
	if err := initializeDatabase(db); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	// Create server
	s := server.NewServer("Database MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8085),
	)
	
	// Create and register database tool
	dbTool := NewDatabaseTool()
	dbHandler := NewDatabaseHandler(db)
	
	if err := s.RegisterTool(dbTool, dbHandler); err != nil {
		log.Fatalf("Failed to register database tool: %v", err)
	}
	
	fmt.Println("Starting Database MCP Server on :8085")
	fmt.Println("Database: SQLite (./database_example.db)")
	fmt.Println("Features:")
	fmt.Println("  - User CRUD operations")
	fmt.Println("  - Post management")
	fmt.Println("  - Connection pooling")
	fmt.Println("  - Transaction support")
	fmt.Println("  - Pagination")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8085/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"database","operation_name":"create_user","arguments":{"name":"John Doe","email":"john@example.com","role":"user"}}'`)
	
	if err := s.Start(":8085"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	
	// Keep the server running
	select {}
}
