package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// ExternalAPITool demonstrates integration with various external APIs
type ExternalAPITool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewExternalAPITool() *ExternalAPITool {
	return &ExternalAPITool{
		name:        "external_api",
		description: "Integration with external APIs for weather, notifications, and other services",
		operations: []mcp.Operation{
			{
				Name:        "get_weather",
				Description: "Get weather information for a location",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("location", true, "Location (city, country)"),
					mcp.WithStringParameter("units", false, "Temperature units", "metric", "imperial", "kelvin"),
				},
			},
			{
				Name:        "send_notification",
				Description: "Send a notification (simulated)",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("type", true, "Notification type", "email", "sms", "push"),
					mcp.WithStringParameter("recipient", true, "Recipient identifier"),
					mcp.WithStringParameter("message", true, "Notification message"),
					mcp.WithStringParameter("priority", false, "Priority level", "low", "normal", "high", "urgent"),
				},
			},
			{
				Name:        "currency_convert",
				Description: "Convert currency amounts",
				Parameters: []mcp.ToolParameter{
					mcp.WithNumberParameter("amount", true, "Amount to convert"),
					mcp.WithStringParameter("from", true, "Source currency code (e.g., USD)"),
					mcp.WithStringParameter("to", true, "Target currency code (e.g., EUR)"),
				},
			},
			{
				Name:        "geocode",
				Description: "Get coordinates for an address",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("address", true, "Address to geocode"),
					mcp.WithStringParameter("country", false, "Country code for better accuracy"),
				},
			},
			{
				Name:        "url_shortener",
				Description: "Shorten a URL (simulated)",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("url", true, "URL to shorten"),
					mcp.WithStringParameter("custom_alias", false, "Custom alias for the short URL"),
				},
			},
			{
				Name:        "qr_code",
				Description: "Generate QR code for text or URL",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("data", true, "Data to encode in QR code"),
					mcp.WithStringParameter("size", false, "QR code size", "small", "medium", "large"),
					mcp.WithStringParameter("format", false, "Output format", "png", "svg", "url"),
				},
			},
		},
	}
}

func (t *ExternalAPITool) Name() string {
	return t.name
}

func (t *ExternalAPITool) Description() string {
	return t.description
}

func (t *ExternalAPITool) Operations() []mcp.Operation {
	return t.operations
}

// ExternalAPIHandler handles external API operations
type ExternalAPIHandler struct {
	httpClient *http.Client
}

func NewExternalAPIHandler() *ExternalAPIHandler {
	return &ExternalAPIHandler{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (h *ExternalAPIHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "get_weather":
		return h.getWeather(ctx, args)
	case "send_notification":
		return h.sendNotification(ctx, args)
	case "currency_convert":
		return h.currencyConvert(ctx, args)
	case "geocode":
		return h.geocode(ctx, args)
	case "url_shortener":
		return h.urlShortener(ctx, args)
	case "qr_code":
		return h.generateQRCode(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
	}
}

// Mock weather API response structure
type WeatherResponse struct {
	Location    string  `json:"location"`
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
	Humidity    int     `json:"humidity"`
	WindSpeed   float64 `json:"wind_speed"`
	Units       string  `json:"units"`
}

func (h *ExternalAPIHandler) getWeather(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	location, err := h.getString(args, "location")
	if err != nil {
		return nil, err
	}

	units := h.getStringDefault(args, "units", "metric")

	// In a real implementation, you would call an actual weather API like OpenWeatherMap
	// For this example, we'll simulate the response

	// Simulate API call delay
	time.Sleep(100 * time.Millisecond)

	// Mock weather data based on location
	mockWeather := map[string]WeatherResponse{
		"london":   {Location: "London, UK", Temperature: 15.5, Description: "Partly cloudy", Humidity: 65, WindSpeed: 12.3, Units: units},
		"new york": {Location: "New York, USA", Temperature: 22.1, Description: "Sunny", Humidity: 45, WindSpeed: 8.7, Units: units},
		"tokyo":    {Location: "Tokyo, Japan", Temperature: 18.9, Description: "Light rain", Humidity: 78, WindSpeed: 6.2, Units: units},
		"sydney":   {Location: "Sydney, Australia", Temperature: 25.3, Description: "Clear sky", Humidity: 52, WindSpeed: 15.1, Units: units},
	}

	locationKey := strings.ToLower(strings.Split(location, ",")[0])
	weather, exists := mockWeather[locationKey]
	if !exists {
		// Default weather for unknown locations
		weather = WeatherResponse{
			Location:    location,
			Temperature: 20.0,
			Description: "Data not available",
			Humidity:    50,
			WindSpeed:   10.0,
			Units:       units,
		}
	}

	// Convert temperature based on units
	if units == "imperial" {
		weather.Temperature = weather.Temperature*9/5 + 32
		weather.WindSpeed = weather.WindSpeed * 0.621371 // km/h to mph
	} else if units == "kelvin" {
		weather.Temperature = weather.Temperature + 273.15
	}

	return map[string]interface{}{
		"location":    weather.Location,
		"temperature": weather.Temperature,
		"description": weather.Description,
		"humidity":    weather.Humidity,
		"wind_speed":  weather.WindSpeed,
		"units":       units,
		"timestamp":   time.Now().Format(time.RFC3339),
		"source":      "Mock Weather API",
	}, nil
}

func (h *ExternalAPIHandler) sendNotification(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	notificationType, err := h.getString(args, "type")
	if err != nil {
		return nil, err
	}

	recipient, err := h.getString(args, "recipient")
	if err != nil {
		return nil, err
	}

	message, err := h.getString(args, "message")
	if err != nil {
		return nil, err
	}

	priority := h.getStringDefault(args, "priority", "normal")

	// Simulate notification sending
	time.Sleep(50 * time.Millisecond)

	// In a real implementation, you would integrate with services like:
	// - SendGrid/Mailgun for email
	// - Twilio for SMS
	// - Firebase/APNs for push notifications

	notificationID := fmt.Sprintf("notif_%d", time.Now().Unix())

	return map[string]interface{}{
		"notification_id": notificationID,
		"type":            notificationType,
		"recipient":       recipient,
		"message":         message,
		"priority":        priority,
		"status":          "sent",
		"timestamp":       time.Now().Format(time.RFC3339),
		"delivery_info":   fmt.Sprintf("Simulated %s notification sent to %s", notificationType, recipient),
	}, nil
}

func (h *ExternalAPIHandler) currencyConvert(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	amount, err := h.getNumber(args, "amount")
	if err != nil {
		return nil, err
	}

	from, err := h.getString(args, "from")
	if err != nil {
		return nil, err
	}

	to, err := h.getString(args, "to")
	if err != nil {
		return nil, err
	}

	// Mock exchange rates (in a real implementation, use a service like Fixer.io or CurrencyAPI)
	exchangeRates := map[string]map[string]float64{
		"USD": {"EUR": 0.85, "GBP": 0.73, "JPY": 110.0, "AUD": 1.35},
		"EUR": {"USD": 1.18, "GBP": 0.86, "JPY": 129.5, "AUD": 1.59},
		"GBP": {"USD": 1.37, "EUR": 1.16, "JPY": 150.8, "AUD": 1.85},
		"JPY": {"USD": 0.0091, "EUR": 0.0077, "GBP": 0.0066, "AUD": 0.012},
	}

	from = strings.ToUpper(from)
	to = strings.ToUpper(to)

	if from == to {
		return map[string]interface{}{
			"original_amount":  amount,
			"converted_amount": amount,
			"from_currency":    from,
			"to_currency":      to,
			"exchange_rate":    1.0,
			"timestamp":        time.Now().Format(time.RFC3339),
		}, nil
	}

	rates, exists := exchangeRates[from]
	if !exists {
		return nil, mcp.NewMCPError("currency_not_supported", "source currency not supported", from)
	}

	rate, exists := rates[to]
	if !exists {
		return nil, mcp.NewMCPError("currency_not_supported", "target currency not supported", to)
	}

	convertedAmount := amount * rate

	return map[string]interface{}{
		"original_amount":  amount,
		"converted_amount": convertedAmount,
		"from_currency":    from,
		"to_currency":      to,
		"exchange_rate":    rate,
		"timestamp":        time.Now().Format(time.RFC3339),
		"source":           "Mock Exchange Rate API",
	}, nil
}

func (h *ExternalAPIHandler) geocode(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	address, err := h.getString(args, "address")
	if err != nil {
		return nil, err
	}

	country := h.getStringDefault(args, "country", "")

	// Mock geocoding results (in a real implementation, use Google Maps API, Mapbox, etc.)
	mockLocations := map[string]map[string]interface{}{
		"times square": {
			"latitude":          40.7580,
			"longitude":         -73.9855,
			"formatted_address": "Times Square, New York, NY, USA",
			"country":           "USA",
		},
		"big ben": {
			"latitude":          51.4994,
			"longitude":         -0.1245,
			"formatted_address": "Big Ben, Westminster, London, UK",
			"country":           "UK",
		},
		"eiffel tower": {
			"latitude":          48.8584,
			"longitude":         2.2945,
			"formatted_address": "Eiffel Tower, Paris, France",
			"country":           "France",
		},
	}

	addressKey := strings.ToLower(address)
	location, exists := mockLocations[addressKey]
	if !exists {
		// Return a default location for unknown addresses
		location = map[string]interface{}{
			"latitude":          0.0,
			"longitude":         0.0,
			"formatted_address": address,
			"country":           country,
			"note":              "Mock geocoding - coordinates not available",
		}
	}

	return map[string]interface{}{
		"query":             address,
		"latitude":          location["latitude"],
		"longitude":         location["longitude"],
		"formatted_address": location["formatted_address"],
		"country":           location["country"],
		"timestamp":         time.Now().Format(time.RFC3339),
		"source":            "Mock Geocoding API",
	}, nil
}

func (h *ExternalAPIHandler) urlShortener(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	originalURL, err := h.getString(args, "url")
	if err != nil {
		return nil, err
	}

	customAlias := h.getStringDefault(args, "custom_alias", "")

	// Validate URL
	_, err = url.Parse(originalURL)
	if err != nil {
		return nil, mcp.NewMCPError("invalid_url", "invalid URL format", err.Error())
	}

	// Generate short URL (simulated)
	var shortURL string
	if customAlias != "" {
		shortURL = fmt.Sprintf("https://short.ly/%s", customAlias)
	} else {
		shortCode := fmt.Sprintf("abc%d", time.Now().Unix()%10000)
		shortURL = fmt.Sprintf("https://short.ly/%s", shortCode)
	}

	return map[string]interface{}{
		"original_url": originalURL,
		"short_url":    shortURL,
		"custom_alias": customAlias,
		"created_at":   time.Now().Format(time.RFC3339),
		"clicks":       0,
		"status":       "active",
		"service":      "Mock URL Shortener",
	}, nil
}

func (h *ExternalAPIHandler) generateQRCode(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	data, err := h.getString(args, "data")
	if err != nil {
		return nil, err
	}

	size := h.getStringDefault(args, "size", "medium")
	format := h.getStringDefault(args, "format", "url")

	// Map size to dimensions
	dimensions := map[string]string{
		"small":  "150x150",
		"medium": "300x300",
		"large":  "600x600",
	}

	dimension := dimensions[size]
	if dimension == "" {
		dimension = "300x300"
	}

	// Generate QR code URL (using a public QR code API)
	encodedData := url.QueryEscape(data)
	qrURL := fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=%s&data=%s", dimension, encodedData)

	result := map[string]interface{}{
		"data":      data,
		"size":      size,
		"format":    format,
		"dimension": dimension,
		"qr_url":    qrURL,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if format == "svg" {
		result["qr_url"] = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=%s&format=svg&data=%s", dimension, encodedData)
	}

	return result, nil
}

// Helper methods
func (h *ExternalAPIHandler) getString(args map[string]interface{}, key string) (string, error) {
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

func (h *ExternalAPIHandler) getNumber(args map[string]interface{}, key string) (float64, error) {
	value, exists := args[key]
	if !exists {
		return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing parameter", key)
	}

	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	default:
		return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a number", key)
	}
}

func (h *ExternalAPIHandler) getStringDefault(args map[string]interface{}, key, defaultValue string) string {
	if value, exists := args[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func main() {
	// Create server
	s := server.NewServer("External API MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(false),
		server.WithHost("localhost"),
		server.WithPort(8086),
	)

	// Create and register external API tool
	apiTool := NewExternalAPITool()
	apiHandler := NewExternalAPIHandler()

	if err := s.RegisterTool(apiTool, apiHandler); err != nil {
		log.Fatalf("Failed to register external API tool: %v", err)
	}

	fmt.Println("Starting External API MCP Server on :8086")
	fmt.Println("Integrated Services (Simulated):")
	fmt.Println("  - Weather API")
	fmt.Println("  - Notification Services (Email, SMS, Push)")
	fmt.Println("  - Currency Exchange")
	fmt.Println("  - Geocoding")
	fmt.Println("  - URL Shortener")
	fmt.Println("  - QR Code Generator")
	fmt.Println()
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /mcp/status")
	fmt.Println("  GET  /mcp/tools")
	fmt.Println("  POST /mcp/tools/invoke")
	fmt.Println()
	fmt.Println("Example requests:")
	fmt.Println(`  curl -X POST http://localhost:8086/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"external_api","operation_name":"get_weather","arguments":{"location":"London","units":"metric"}}'`)
	fmt.Println()
	fmt.Println(`  curl -X POST http://localhost:8086/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{"tool_name":"external_api","operation_name":"currency_convert","arguments":{"amount":100,"from":"USD","to":"EUR"}}'`)

	if err := s.Start(":8086"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Keep the server running
	select {}
}
