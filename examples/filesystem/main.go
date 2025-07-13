package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	
	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// FileSystemTool implements secure file system operations
type FileSystemTool struct {
	name        string
	description string
	operations  []mcp.Operation
	allowedDirs []string // Security: restrict operations to specific directories
}

func NewFileSystemTool(allowedDirs []string) *FileSystemTool {
	return &FileSystemTool{
		name:        "filesystem",
		description: "Secure file system operations with directory restrictions",
		allowedDirs: allowedDirs,
		operations: []mcp.Operation{
			{
				Name:        "read_file",
				Description: "Read contents of a file",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "File path to read"),
					mcp.WithStringParameter("encoding", false, "File encoding (utf-8, base64)", "utf-8", "base64"),
				},
			},
			{
				Name:        "write_file",
				Description: "Write content to a file",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "File path to write"),
					mcp.WithStringParameter("content", true, "Content to write"),
					mcp.WithStringParameter("encoding", false, "Content encoding (utf-8, base64)", "utf-8", "base64"),
					mcp.WithBooleanParameter("create_dirs", false, "Create parent directories if they don't exist"),
				},
			},
			{
				Name:        "list_directory",
				Description: "List contents of a directory",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "Directory path to list"),
					mcp.WithBooleanParameter("recursive", false, "List recursively"),
					mcp.WithBooleanParameter("include_hidden", false, "Include hidden files"),
				},
			},
			{
				Name:        "create_directory",
				Description: "Create a directory",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "Directory path to create"),
					mcp.WithBooleanParameter("create_parents", false, "Create parent directories if they don't exist"),
				},
			},
			{
				Name:        "delete_file",
				Description: "Delete a file or directory",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "Path to delete"),
					mcp.WithBooleanParameter("recursive", false, "Delete recursively (for directories)"),
				},
			},
			{
				Name:        "file_info",
				Description: "Get file or directory information",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("path", true, "Path to get info for"),
				},
			},
		},
	}
}

func (f *FileSystemTool) Name() string {
	return f.name
}

func (f *FileSystemTool) Description() string {
	return f.description
}

func (f *FileSystemTool) Operations() []mcp.Operation {
	return f.operations
}

// FileSystemHandler implements the handler for file system operations
type FileSystemHandler struct {
	tool *FileSystemTool
}

func NewFileSystemHandler(tool *FileSystemTool) *FileSystemHandler {
	return &FileSystemHandler{tool: tool}
}

func (h *FileSystemHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "read_file":
		return h.handleReadFile(args)
	case "write_file":
		return h.handleWriteFile(args)
	case "list_directory":
		return h.handleListDirectory(args)
	case "create_directory":
		return h.handleCreateDirectory(args)
	case "delete_file":
		return h.handleDeleteFile(args)
	case "file_info":
		return h.handleFileInfo(args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

func (h *FileSystemHandler) handleReadFile(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	encoding := h.getStringDefault(args, "encoding", "utf-8")
	
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, mcp.NewMCPError("file_read_error", "failed to read file", err.Error())
	}
	
	switch encoding {
	case "utf-8":
		return string(content), nil
	case "base64":
		return fmt.Sprintf("data:application/octet-stream;base64,%s", 
			string(content)), nil // Simplified base64 representation
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid encoding", encoding)
	}
}

func (h *FileSystemHandler) handleWriteFile(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	content, err := h.getString(args, "content")
	if err != nil {
		return nil, err
	}
	
	encoding := h.getStringDefault(args, "encoding", "utf-8")
	createDirs := h.getBoolDefault(args, "create_dirs", false)
	
	// Create parent directories if requested
	if createDirs {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, mcp.NewMCPError("directory_create_error", "failed to create parent directories", err.Error())
		}
	}
	
	var data []byte
	switch encoding {
	case "utf-8":
		data = []byte(content)
	case "base64":
		// In a real implementation, you'd decode base64 here
		data = []byte(content)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "invalid encoding", encoding)
	}
	
	if err := os.WriteFile(path, data, 0644); err != nil {
		return nil, mcp.NewMCPError("file_write_error", "failed to write file", err.Error())
	}
	
	return map[string]interface{}{
		"path":         path,
		"bytes_written": len(data),
		"message":      "file written successfully",
	}, nil
}

func (h *FileSystemHandler) handleListDirectory(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	recursive := h.getBoolDefault(args, "recursive", false)
	includeHidden := h.getBoolDefault(args, "include_hidden", false)
	
	var files []map[string]interface{}
	
	if recursive {
		err = filepath.WalkDir(path, func(filePath string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			
			if !includeHidden && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			
			info, err := d.Info()
			if err != nil {
				return err
			}
			
			files = append(files, h.createFileInfo(filePath, info))
			return nil
		})
	} else {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, mcp.NewMCPError("directory_read_error", "failed to read directory", err.Error())
		}
		
		for _, entry := range entries {
			if !includeHidden && strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			
			info, err := entry.Info()
			if err != nil {
				continue
			}
			
			fullPath := filepath.Join(path, entry.Name())
			files = append(files, h.createFileInfo(fullPath, info))
		}
	}
	
	if err != nil {
		return nil, mcp.NewMCPError("directory_walk_error", "failed to walk directory", err.Error())
	}
	
	return map[string]interface{}{
		"path":  path,
		"files": files,
		"count": len(files),
	}, nil
}

func (h *FileSystemHandler) handleCreateDirectory(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	createParents := h.getBoolDefault(args, "create_parents", false)
	
	if createParents {
		err = os.MkdirAll(path, 0755)
	} else {
		err = os.Mkdir(path, 0755)
	}
	
	if err != nil {
		return nil, mcp.NewMCPError("directory_create_error", "failed to create directory", err.Error())
	}
	
	return map[string]interface{}{
		"path":    path,
		"message": "directory created successfully",
	}, nil
}

func (h *FileSystemHandler) handleDeleteFile(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	recursive := h.getBoolDefault(args, "recursive", false)
	
	info, err := os.Stat(path)
	if err != nil {
		return nil, mcp.NewMCPError("file_not_found", "file or directory not found", err.Error())
	}
	
	if info.IsDir() && !recursive {
		return nil, mcp.NewMCPError("directory_not_empty", "use recursive=true to delete directories")
	}
	
	if recursive {
		err = os.RemoveAll(path)
	} else {
		err = os.Remove(path)
	}
	
	if err != nil {
		return nil, mcp.NewMCPError("delete_error", "failed to delete", err.Error())
	}
	
	return map[string]interface{}{
		"path":    path,
		"message": "deleted successfully",
	}, nil
}

func (h *FileSystemHandler) handleFileInfo(args map[string]interface{}) (interface{}, error) {
	path, err := h.getString(args, "path")
	if err != nil {
		return nil, err
	}
	
	if err := h.validatePath(path); err != nil {
		return nil, err
	}
	
	info, err := os.Stat(path)
	if err != nil {
		return nil, mcp.NewMCPError("file_not_found", "file or directory not found", err.Error())
	}
	
	return h.createFileInfo(path, info), nil
}

// Helper methods
func (h *FileSystemHandler) validatePath(path string) error {
	// Security: ensure path is within allowed directories
	absPath, err := filepath.Abs(path)
	if err != nil {
		return mcp.NewMCPError("invalid_path", "invalid file path", err.Error())
	}
	
	for _, allowedDir := range h.tool.allowedDirs {
		absAllowed, err := filepath.Abs(allowedDir)
		if err != nil {
			continue
		}
		
		if strings.HasPrefix(absPath, absAllowed) {
			return nil
		}
	}
	
	return mcp.NewMCPError("access_denied", "path is outside allowed directories")
}

func (h *FileSystemHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *FileSystemHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (h *FileSystemHandler) getBoolDefault(args map[string]interface{}, key string, defaultValue bool) bool {
	if value, exists := args[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func (h *FileSystemHandler) createFileInfo(path string, info os.FileInfo) map[string]interface{} {
	return map[string]interface{}{
		"name":     info.Name(),
		"path":     path,
		"size":     info.Size(),
		"mode":     info.Mode().String(),
		"is_dir":   info.IsDir(),
		"mod_time": info.ModTime().Format(time.RFC3339),
	}
}

func main() {
	// Define allowed directories for security
	allowedDirs := []string{
		"./data",           // Allow operations in ./data directory
		"/tmp/mcp-files",   // Allow operations in /tmp/mcp-files
	}
	
	// Create data directory if it doesn't exist
	os.MkdirAll("./data", 0755)
	os.MkdirAll("/tmp/mcp-files", 0755)
	
	// Create server
	s := server.NewServer("FileSystem Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8081),
	)
	
	// Create and register filesystem tool
	fsTool := NewFileSystemTool(allowedDirs)
	fsHandler := NewFileSystemHandler(fsTool)
	
	if err := s.RegisterTool(fsTool, fsHandler); err != nil {
		log.Fatalf("Failed to register filesystem tool: %v", err)
	}
	
	fmt.Println("Starting FileSystem MCP Server on :8081")
	fmt.Println("Allowed directories:", allowedDirs)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	
	if err := s.Start(":8081"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	
	// Keep the server running
	select {}
}
