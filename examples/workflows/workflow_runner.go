package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run workflow_runner.go <workflow_type>")
		fmt.Println("Available workflows:")
		fmt.Println("  ecommerce     - E-commerce order processing workflow (port 8090)")
		fmt.Println("  business_intel - Business intelligence and analytics (port 8091)")
		fmt.Println("  comprehensive - Comprehensive workflow integration (port 8092)")
		fmt.Println("  smart_orchestration - Smart tool orchestration (port 8087)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go run workflow_runner.go ecommerce")
		fmt.Println("  go run workflow_runner.go business_intel")
		fmt.Println("  go run workflow_runner.go comprehensive")
		os.Exit(1)
	}

	workflowType := os.Args[1]

	switch workflowType {
	case "ecommerce":
		fmt.Println("Starting E-commerce Workflow...")
		StartEcommerceWorkflowServer()
	case "business_intel":
		fmt.Println("Starting Business Intelligence Workflow...")
		StartBusinessIntelligenceServer()
	case "comprehensive":
		fmt.Println("Starting Comprehensive Workflow...")
		StartComprehensiveWorkflowServer()
	case "smart_orchestration":
		fmt.Println("Starting Smart Orchestration Workflow...")
		StartSmartOrchestrationServer()
	default:
		fmt.Printf("Unknown workflow type: %s\n", workflowType)
		fmt.Println("Available workflows: ecommerce, business_intel, comprehensive, smart_orchestration")
		os.Exit(1)
	}
}
