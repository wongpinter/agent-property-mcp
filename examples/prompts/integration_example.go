package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// This example demonstrates how to integrate prompting with the mark3labs/mcp-go package
// for advanced LLM interactions and dynamic content generation

// LLMIntegrationPrompt demonstrates how to create prompts for LLM integration
type LLMIntegrationPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewLLMIntegrationPrompt() *LLMIntegrationPrompt {
	return &LLMIntegrationPrompt{
		name:        "llm_integration",
		description: "Generate prompts for LLM interactions with context and instructions",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("task_type", "string", "Type of task for the LLM", true, "analysis", "generation", "summarization", "translation"),
			mcp.NewPromptParameter("context", "string", "Context information for the task", false),
			mcp.NewPromptParameter("instructions", "string", "Specific instructions for the LLM", false),
			mcp.NewPromptParameter("format", "string", "Output format", false, "text", "json", "markdown"),
		},
	}
}

func (p *LLMIntegrationPrompt) Name() string {
	return p.name
}

func (p *LLMIntegrationPrompt) Description() string {
	return p.description
}

func (p *LLMIntegrationPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// CodeAnalysisPrompt demonstrates prompts for code analysis tasks
type CodeAnalysisPrompt struct {
	name        string
	description string
	arguments   []mcp.PromptParameter
}

func NewCodeAnalysisPrompt() *CodeAnalysisPrompt {
	return &CodeAnalysisPrompt{
		name:        "code_analysis",
		description: "Generate prompts for code analysis and review",
		arguments: []mcp.PromptParameter{
			mcp.NewPromptParameter("code_snippet", "string", "Code to analyze", true),
			mcp.NewPromptParameter("language", "string", "Programming language", true),
			mcp.NewPromptParameter("analysis_type", "string", "Type of analysis", true, "security", "performance", "style", "bugs", "complexity"),
			mcp.NewPromptParameter("detail_level", "string", "Level of detail", false, "basic", "detailed", "comprehensive"),
		},
	}
}

func (p *CodeAnalysisPrompt) Name() string {
	return p.name
}

func (p *CodeAnalysisPrompt) Description() string {
	return p.description
}

func (p *CodeAnalysisPrompt) Arguments() []mcp.PromptParameter {
	return p.arguments
}

// LLMIntegrationHandler handles LLM integration prompts
type LLMIntegrationHandler struct{}

func NewLLMIntegrationHandler() *LLMIntegrationHandler {
	return &LLMIntegrationHandler{}
}

func (h *LLMIntegrationHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	taskType := getStringDefault(args, "task_type", "analysis")
	context := getStringDefault(args, "context", "")
	instructions := getStringDefault(args, "instructions", "")
	format := getStringDefault(args, "format", "text")

	prompt := h.generateLLMPrompt(taskType, context, instructions)

	switch format {
	case "json":
		result := map[string]interface{}{
			"prompt":       prompt,
			"task_type":    taskType,
			"context":      context,
			"instructions": instructions,
			"timestamp":    time.Now().Format(time.RFC3339),
		}
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return "", mcp.NewMCPError("json_marshal_error", "failed to marshal prompt to JSON")
		}
		return string(data), nil

	case "markdown":
		return h.formatAsMarkdown(prompt, taskType, context, instructions), nil

	default:
		return prompt, nil
	}
}

func (h *LLMIntegrationHandler) generateLLMPrompt(taskType, context, instructions string) string {
	basePrompts := map[string]string{
		"analysis":      "You are an expert analyst. Please analyze the following information carefully and provide detailed insights.",
		"generation":    "You are a creative content generator. Please create high-quality content based on the following requirements.",
		"summarization": "You are a skilled summarizer. Please provide a concise and accurate summary of the following content.",
		"translation":   "You are a professional translator. Please translate the following content accurately while maintaining context and tone.",
	}

	prompt := basePrompts[taskType]
	if prompt == "" {
		prompt = "You are a helpful AI assistant. Please help with the following task."
	}

	if context != "" {
		prompt += fmt.Sprintf("\n\nContext: %s", context)
	}

	if instructions != "" {
		prompt += fmt.Sprintf("\n\nSpecific Instructions: %s", instructions)
	}

	prompt += "\n\nPlease provide a thorough and helpful response."

	return prompt
}

func (h *LLMIntegrationHandler) formatAsMarkdown(prompt, taskType, context, instructions string) string {
	md := "# LLM Integration Prompt\n\n"
	md += fmt.Sprintf("**Task Type:** %s\n\n", taskType)

	if context != "" {
		md += fmt.Sprintf("**Context:** %s\n\n", context)
	}

	if instructions != "" {
		md += fmt.Sprintf("**Instructions:** %s\n\n", instructions)
	}

	md += fmt.Sprintf("## Generated Prompt\n\n```\n%s\n```\n\n", prompt)
	md += fmt.Sprintf("*Generated at: %s*", time.Now().Format(time.RFC3339))

	return md
}

// CodeAnalysisHandler handles code analysis prompts
type CodeAnalysisHandler struct{}

func NewCodeAnalysisHandler() *CodeAnalysisHandler {
	return &CodeAnalysisHandler{}
}

func (h *CodeAnalysisHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
	codeSnippet := getStringDefault(args, "code_snippet", "")
	language := getStringDefault(args, "language", "")
	analysisType := getStringDefault(args, "analysis_type", "general")
	detailLevel := getStringDefault(args, "detail_level", "basic")

	if codeSnippet == "" {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "code_snippet is required")
	}

	if language == "" {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "language is required")
	}

	prompt := h.generateCodeAnalysisPrompt(codeSnippet, language, analysisType, detailLevel)

	return prompt, nil
}

func (h *CodeAnalysisHandler) generateCodeAnalysisPrompt(code, language, analysisType, detailLevel string) string {
	analysisInstructions := map[string]string{
		"security":    "Focus on identifying potential security vulnerabilities, unsafe practices, and security best practices.",
		"performance": "Analyze the code for performance bottlenecks, optimization opportunities, and efficiency improvements.",
		"style":       "Review the code style, formatting, naming conventions, and adherence to best practices.",
		"bugs":        "Look for potential bugs, logical errors, edge cases, and correctness issues.",
		"complexity":  "Evaluate code complexity, maintainability, readability, and suggest simplifications.",
	}

	detailInstructions := map[string]string{
		"basic":         "Provide a high-level overview with key findings.",
		"detailed":      "Provide detailed analysis with specific examples and recommendations.",
		"comprehensive": "Provide comprehensive analysis including code quality metrics, detailed explanations, and actionable recommendations.",
	}

	prompt := fmt.Sprintf("You are an expert %s code reviewer. Please analyze the following %s code for %s issues.\n\n",
		language, language, analysisType)

	if instruction, exists := analysisInstructions[analysisType]; exists {
		prompt += fmt.Sprintf("Analysis Focus: %s\n\n", instruction)
	}

	if detail, exists := detailInstructions[detailLevel]; exists {
		prompt += fmt.Sprintf("Detail Level: %s\n\n", detail)
	}

	prompt += fmt.Sprintf("Code to analyze:\n```%s\n%s\n```\n\n", language, code)
	prompt += "Please provide your analysis with clear explanations and actionable recommendations."

	return prompt
}

// IntegratedMCPServer demonstrates a complete MCP server with prompting capabilities
func RunIntegratedExample() {
	fmt.Println("=== MCP Server with Prompting Integration Example ===")

	// Create server with both tools and prompts enabled
	s := server.NewServer("Integrated MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8083),
	)

	// Register prompts
	llmPrompt := NewLLMIntegrationPrompt()
	llmHandler := NewLLMIntegrationHandler()

	codePrompt := NewCodeAnalysisPrompt()
	codeHandler := NewCodeAnalysisHandler()

	if err := s.RegisterPrompt(llmPrompt, llmHandler); err != nil {
		log.Fatalf("Failed to register LLM integration prompt: %v", err)
	}

	if err := s.RegisterPrompt(codePrompt, codeHandler); err != nil {
		log.Fatalf("Failed to register code analysis prompt: %v", err)
	}

	fmt.Println("Starting Integrated MCP Server on :8083")
	fmt.Println("This server demonstrates:")
	fmt.Println("  - Dynamic prompt generation for LLM interactions")
	fmt.Println("  - Code analysis prompt templates")
	fmt.Println("  - Integration with mark3labs/mcp-go patterns")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/prompts")
	fmt.Println("  POST /mcp/prompts/invoke")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println(`  curl -X POST http://localhost:8083/mcp/prompts/invoke \
    -H "Content-Type: application/json" \
    -d '{"prompt_name":"llm_integration","arguments":{"task_type":"analysis","context":"User feedback analysis","format":"json"}}'`)

	// Start server
	go func() {
		if err := s.Start(":8083"); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait a moment for server to start
	time.Sleep(2 * time.Second)

	// Demonstrate client usage
	demonstrateClientUsage()
}

func demonstrateClientUsage() {
	fmt.Println("\n=== Demonstrating Client Usage ===")

	// Example 1: LLM Integration Prompt
	fmt.Println("\n1. Testing LLM Integration Prompt:")
	testLLMIntegration()

	// Example 2: Code Analysis Prompt
	fmt.Println("\n2. Testing Code Analysis Prompt:")
	testCodeAnalysis()
}

func testLLMIntegration() {
	payload := map[string]interface{}{
		"prompt_name": "llm_integration",
		"arguments": map[string]interface{}{
			"task_type":    "analysis",
			"context":      "Customer feedback from e-commerce platform",
			"instructions": "Focus on sentiment analysis and actionable insights",
			"format":       "json",
		},
	}

	makeTestRequest("http://localhost:8083/mcp/prompts/invoke", payload)
}

func testCodeAnalysis() {
	payload := map[string]interface{}{
		"prompt_name": "code_analysis",
		"arguments": map[string]interface{}{
			"code_snippet": `func processUser(id string) error {
    user := getUser(id)
    if user == nil {
        return nil
    }
    user.process()
    return nil
}`,
			"language":      "go",
			"analysis_type": "bugs",
			"detail_level":  "detailed",
		},
	}

	makeTestRequest("http://localhost:8083/mcp/prompts/invoke", payload)
}

func makeTestRequest(url string, payload map[string]interface{}) {
	data, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Request would be: %s\n", string(data))
}

func init() {
	// This example can be run independently or as part of the main prompts example
	if len(os.Args) > 1 && os.Args[1] == "integration" {
		RunIntegratedExample()
		select {} // Keep running
	}
}
