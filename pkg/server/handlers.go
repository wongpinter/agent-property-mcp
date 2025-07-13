package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// setupRoutes configures the HTTP routes for the MCP server
func (s *Server) setupRoutes(mux *http.ServeMux) {
	// Apply middleware to all routes
	statusHandler := s.applyMiddleware(http.HandlerFunc(s.handleStatus))
	toolsListHandler := s.applyMiddleware(http.HandlerFunc(s.handleToolsList))
	toolInvokeHandler := s.applyMiddleware(http.HandlerFunc(s.handleToolInvoke))
	promptsListHandler := s.applyMiddleware(http.HandlerFunc(s.handlePromptsList))
	promptInvokeHandler := s.applyMiddleware(http.HandlerFunc(s.handlePromptInvoke))

	// Status endpoint
	mux.Handle("/mcp/status", statusHandler)

	// Tool endpoints
	mux.Handle("/mcp/tools", toolsListHandler)
	mux.Handle("/mcp/tools/invoke", toolInvokeHandler)

	// Prompt endpoints
	mux.Handle("/mcp/prompts", promptsListHandler)
	mux.Handle("/mcp/prompts/invoke", promptInvokeHandler)
}

// applyMiddleware applies all middleware to a handler
func (s *Server) applyMiddleware(handler http.Handler) http.Handler {
	// Apply middleware in reverse order (last applied is executed first)
	handler = s.contentTypeMiddleware(handler)
	handler = s.corsMiddleware(handler)
	handler = s.loggingMiddleware(handler)
	return handler
}

// handleStatus handles GET /mcp/status
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	status := s.GetStatus()
	s.writeJSONResponse(w, http.StatusOK, status)
}

// handleToolsList handles GET /mcp/tools
func (s *Server) handleToolsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if !s.config.ToolCapabilities {
		s.writeErrorResponse(w, http.StatusNotFound, "tool capabilities are disabled")
		return
	}

	tools := s.GetTools()
	response := mcp.NewToolListResponse(tools)
	s.writeJSONResponse(w, http.StatusOK, response)
}

// handleToolInvoke handles POST /mcp/tools/invoke
func (s *Server) handleToolInvoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if !s.config.ToolCapabilities {
		s.writeErrorResponse(w, http.StatusNotFound, "tool capabilities are disabled")
		return
	}

	var request mcp.ToolInvokeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeErrorResponse(w, http.StatusBadRequest, "invalid request body", mcp.ErrorCodeValidationError)
		return
	}

	// Validate request
	if err := request.Validate(); err != nil {
		if mcpErr, ok := err.(*mcp.MCPError); ok {
			s.writeErrorResponse(w, http.StatusBadRequest, mcpErr.Message, mcpErr.Code)
		} else {
			s.writeErrorResponse(w, http.StatusBadRequest, err.Error(), mcp.ErrorCodeValidationError)
		}
		return
	}

	// Get tool and handler
	tool, exists := s.GetTool(request.ToolName)
	if !exists {
		s.writeErrorResponse(w, http.StatusNotFound, "tool not found", mcp.ErrorCodeToolNotFound)
		return
	}

	s.mu.RLock()
	handler, exists := s.toolHandlers[request.ToolName]
	s.mu.RUnlock()

	if !exists {
		s.writeErrorResponse(w, http.StatusInternalServerError, "tool handler not found", mcp.ErrorCodeInternalError)
		return
	}

	// Execute tool operation
	result, err := s.executor.ExecuteToolOperation(r.Context(), tool, handler, request.OperationName, request.Arguments)
	if err != nil {
		if mcpErr, ok := err.(*mcp.MCPError); ok {
			s.writeErrorResponse(w, http.StatusBadRequest, mcpErr.Message, mcpErr.Code)
		} else {
			s.writeErrorResponse(w, http.StatusInternalServerError, err.Error(), mcp.ErrorCodeInternalError)
		}
		return
	}

	response := mcp.NewSuccessResponse(result)
	s.writeJSONResponse(w, http.StatusOK, response)
}

// handlePromptsList handles GET /mcp/prompts
func (s *Server) handlePromptsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if !s.config.PromptCapabilities {
		s.writeErrorResponse(w, http.StatusNotFound, "prompt capabilities are disabled")
		return
	}

	prompts := s.GetPrompts()
	response := mcp.NewPromptListResponse(prompts)
	s.writeJSONResponse(w, http.StatusOK, response)
}

// handlePromptInvoke handles POST /mcp/prompts/invoke
func (s *Server) handlePromptInvoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if !s.config.PromptCapabilities {
		s.writeErrorResponse(w, http.StatusNotFound, "prompt capabilities are disabled")
		return
	}

	var request mcp.PromptInvokeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeErrorResponse(w, http.StatusBadRequest, "invalid request body", mcp.ErrorCodeValidationError)
		return
	}

	// Validate request
	if err := request.Validate(); err != nil {
		if mcpErr, ok := err.(*mcp.MCPError); ok {
			s.writeErrorResponse(w, http.StatusBadRequest, mcpErr.Message, mcpErr.Code)
		} else {
			s.writeErrorResponse(w, http.StatusBadRequest, err.Error(), mcp.ErrorCodeValidationError)
		}
		return
	}

	// Get prompt and handler
	prompt, exists := s.GetPrompt(request.PromptName)
	if !exists {
		s.writeErrorResponse(w, http.StatusNotFound, "prompt not found", mcp.ErrorCodePromptNotFound)
		return
	}

	s.mu.RLock()
	handler, exists := s.promptHandlers[request.PromptName]
	s.mu.RUnlock()

	if !exists {
		s.writeErrorResponse(w, http.StatusInternalServerError, "prompt handler not found", mcp.ErrorCodeInternalError)
		return
	}

	// Execute prompt
	result, err := s.executor.ExecutePrompt(r.Context(), prompt, handler, request.Arguments)
	if err != nil {
		if mcpErr, ok := err.(*mcp.MCPError); ok {
			s.writeErrorResponse(w, http.StatusBadRequest, mcpErr.Message, mcpErr.Code)
		} else {
			s.writeErrorResponse(w, http.StatusInternalServerError, err.Error(), mcp.ErrorCodeInternalError)
		}
		return
	}

	response := mcp.NewSuccessResponse(result)
	s.writeJSONResponse(w, http.StatusOK, response)
}

// writeJSONResponse writes a JSON response
func (s *Server) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("Error encoding JSON response: %v\n", err)
	}
}

// writeErrorResponse writes an error response
func (s *Server) writeErrorResponse(w http.ResponseWriter, statusCode int, message string, errorCode ...string) {
	var code string
	if len(errorCode) > 0 {
		code = errorCode[0]
	}

	response := mcp.NewErrorResponse(message, code)
	s.writeJSONResponse(w, statusCode, response)
}

// CORS middleware
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("%s %s %s\n", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// contentTypeMiddleware ensures JSON content type for POST requests
func (s *Server) contentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			contentType := r.Header.Get("Content-Type")
			if !strings.Contains(contentType, "application/json") {
				s.writeErrorResponse(w, http.StatusUnsupportedMediaType, "content type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
