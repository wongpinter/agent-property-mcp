package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// Event represents a domain event
type Event struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	AggregateID string                 `json:"aggregate_id"`
	Data        map[string]interface{} `json:"data"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp"`
	Version     int                    `json:"version"`
}

// EventStore interface for event storage
type EventStore interface {
	SaveEvent(ctx context.Context, event *Event) error
	GetEvents(ctx context.Context, aggregateID string, fromVersion int) ([]*Event, error)
	GetEventsByType(ctx context.Context, eventType string, limit int) ([]*Event, error)
	GetAllEvents(ctx context.Context, limit int) ([]*Event, error)
}

// InMemoryEventStore is a simple in-memory event store
type InMemoryEventStore struct {
	events []Event
	mutex  sync.RWMutex
}

func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make([]Event, 0),
	}
}

func (s *InMemoryEventStore) SaveEvent(ctx context.Context, event *Event) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Calculate version
	version := 1
	for _, e := range s.events {
		if e.AggregateID == event.AggregateID && e.Version >= version {
			version = e.Version + 1
		}
	}
	event.Version = version

	s.events = append(s.events, *event)
	return nil
}

func (s *InMemoryEventStore) GetEvents(ctx context.Context, aggregateID string, fromVersion int) ([]*Event, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var result []*Event
	for i := range s.events {
		if s.events[i].AggregateID == aggregateID && s.events[i].Version >= fromVersion {
			result = append(result, &s.events[i])
		}
	}
	return result, nil
}

func (s *InMemoryEventStore) GetEventsByType(ctx context.Context, eventType string, limit int) ([]*Event, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var result []*Event
	count := 0
	for i := len(s.events) - 1; i >= 0 && count < limit; i-- {
		if s.events[i].Type == eventType {
			result = append(result, &s.events[i])
			count++
		}
	}
	return result, nil
}

func (s *InMemoryEventStore) GetAllEvents(ctx context.Context, limit int) ([]*Event, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	start := len(s.events) - limit
	if start < 0 {
		start = 0
	}

	var result []*Event
	for i := start; i < len(s.events); i++ {
		result = append(result, &s.events[i])
	}
	return result, nil
}

// EventProjector interface for event projections
type EventProjector interface {
	Project(ctx context.Context, event *Event) error
	GetProjectionName() string
}

// UserProjector projects user-related events
type UserProjector struct {
	users map[string]map[string]interface{}
	mutex sync.RWMutex
}

func NewUserProjector() *UserProjector {
	return &UserProjector{
		users: make(map[string]map[string]interface{}),
	}
}

func (p *UserProjector) Project(ctx context.Context, event *Event) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	switch event.Type {
	case "user_created":
		p.users[event.AggregateID] = map[string]interface{}{
			"id":         event.AggregateID,
			"name":       event.Data["name"],
			"email":      event.Data["email"],
			"created_at": event.Timestamp,
			"active":     true,
		}
	case "user_updated":
		if user, exists := p.users[event.AggregateID]; exists {
			for key, value := range event.Data {
				user[key] = value
			}
			user["updated_at"] = event.Timestamp
		}
	case "user_deactivated":
		if user, exists := p.users[event.AggregateID]; exists {
			user["active"] = false
			user["deactivated_at"] = event.Timestamp
		}
	}
	return nil
}

func (p *UserProjector) GetProjectionName() string {
	return "user_projection"
}

func (p *UserProjector) GetUser(userID string) (map[string]interface{}, bool) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	user, exists := p.users[userID]
	return user, exists
}

func (p *UserProjector) GetAllUsers() map[string]map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	result := make(map[string]map[string]interface{})
	for k, v := range p.users {
		result[k] = v
	}
	return result
}

// EventSourcingTool represents the event sourcing tool
type EventSourcingTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewEventSourcingTool() *EventSourcingTool {
	return &EventSourcingTool{
		name:        "event_sourcing",
		description: "Event sourcing and CQRS operations",
		operations: []mcp.Operation{
			{
				Name:        "save_event",
				Description: "Save event to event store",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("event_type", true, "Type of event"),
					mcp.WithStringParameter("aggregate_id", true, "Aggregate identifier"),
					mcp.WithStringParameter("data", true, "Event data as JSON"),
					mcp.WithStringParameter("metadata", false, "Event metadata as JSON"),
				},
			},
			{
				Name:        "get_events",
				Description: "Get events for aggregate",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("aggregate_id", true, "Aggregate identifier"),
					mcp.WithNumberParameter("from_version", false, "Starting version (default: 1)"),
				},
			},
			{
				Name:        "get_events_by_type",
				Description: "Get events by type",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("event_type", true, "Event type"),
					mcp.WithNumberParameter("limit", false, "Maximum number of events (default: 10)"),
				},
			},
			{
				Name:        "replay_events",
				Description: "Replay events to rebuild projections",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("aggregate_id", false, "Specific aggregate ID (optional)"),
					mcp.WithNumberParameter("limit", false, "Maximum events to replay (default: 100)"),
				},
			},
			{
				Name:        "get_projection",
				Description: "Get current projection state",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("projection_name", true, "Name of projection"),
					mcp.WithStringParameter("entity_id", false, "Specific entity ID (optional)"),
				},
			},
		},
	}
}

func (t *EventSourcingTool) Name() string        { return t.name }
func (t *EventSourcingTool) Description() string { return t.description }
func (t *EventSourcingTool) Operations() []mcp.Operation { return t.operations }

// EventSourcingHandler handles event sourcing operations
type EventSourcingHandler struct {
	eventStore EventStore
	projectors map[string]EventProjector
}

func NewEventSourcingHandler(eventStore EventStore) *EventSourcingHandler {
	projectors := make(map[string]EventProjector)
	projectors["user_projection"] = NewUserProjector()

	return &EventSourcingHandler{
		eventStore: eventStore,
		projectors: projectors,
	}
}

func (h *EventSourcingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "save_event":
		return h.saveEvent(ctx, args)
	case "get_events":
		return h.getEvents(ctx, args)
	case "get_events_by_type":
		return h.getEventsByType(ctx, args)
	case "replay_events":
		return h.replayEvents(ctx, args)
	case "get_projection":
		return h.getProjection(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

func (h *EventSourcingHandler) saveEvent(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	eventType, ok := args["event_type"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid event_type parameter")
	}

	aggregateID, ok := args["aggregate_id"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid aggregate_id parameter")
	}

	dataStr, ok := args["data"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid data parameter")
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid JSON in data parameter", err.Error())
	}

	event := &Event{
		ID:          generateEventID(),
		Type:        eventType,
		AggregateID: aggregateID,
		Data:        data,
		Timestamp:   time.Now(),
	}

	// Add metadata if provided
	if metadataStr, exists := args["metadata"]; exists {
		if metaStr, ok := metadataStr.(string); ok {
			var metadata map[string]interface{}
			if err := json.Unmarshal([]byte(metaStr), &metadata); err == nil {
				event.Metadata = metadata
			}
		}
	}

	if err := h.eventStore.SaveEvent(ctx, event); err != nil {
		return nil, mcp.NewMCPError("event_store_error", "Failed to save event", err.Error())
	}

	// Project event to read models
	for _, projector := range h.projectors {
		if err := projector.Project(ctx, event); err != nil {
			// Log error but don't fail the event save
			log.Printf("Projection error for %s: %v", projector.GetProjectionName(), err)
		}
	}

	return map[string]interface{}{
		"event_id":     event.ID,
		"saved":        true,
		"aggregate_id": aggregateID,
		"version":      event.Version,
		"timestamp":    event.Timestamp,
	}, nil
}

func (h *EventSourcingHandler) getEvents(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	aggregateID, ok := args["aggregate_id"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid aggregate_id parameter")
	}

	fromVersion := 1
	if versionValue, exists := args["from_version"]; exists {
		if versionFloat, ok := versionValue.(float64); ok {
			fromVersion = int(versionFloat)
		}
	}

	events, err := h.eventStore.GetEvents(ctx, aggregateID, fromVersion)
	if err != nil {
		return nil, mcp.NewMCPError("event_store_error", "Failed to get events", err.Error())
	}

	return map[string]interface{}{
		"aggregate_id": aggregateID,
		"from_version": fromVersion,
		"events":       events,
		"count":        len(events),
	}, nil
}

func (h *EventSourcingHandler) getEventsByType(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	eventType, ok := args["event_type"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid event_type parameter")
	}

	limit := 10
	if limitValue, exists := args["limit"]; exists {
		if limitFloat, ok := limitValue.(float64); ok {
			limit = int(limitFloat)
		}
	}

	events, err := h.eventStore.GetEventsByType(ctx, eventType, limit)
	if err != nil {
		return nil, mcp.NewMCPError("event_store_error", "Failed to get events by type", err.Error())
	}

	return map[string]interface{}{
		"event_type": eventType,
		"limit":      limit,
		"events":     events,
		"count":      len(events),
	}, nil
}

func (h *EventSourcingHandler) replayEvents(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	limit := 100
	if limitValue, exists := args["limit"]; exists {
		if limitFloat, ok := limitValue.(float64); ok {
			limit = int(limitFloat)
		}
	}

	var events []*Event
	var err error

	if aggregateID, exists := args["aggregate_id"]; exists {
		if aggID, ok := aggregateID.(string); ok {
			events, err = h.eventStore.GetEvents(ctx, aggID, 1)
		}
	} else {
		events, err = h.eventStore.GetAllEvents(ctx, limit)
	}

	if err != nil {
		return nil, mcp.NewMCPError("event_store_error", "Failed to get events for replay", err.Error())
	}

	// Replay events through projectors
	projectedCount := 0
	for _, event := range events {
		for _, projector := range h.projectors {
			if err := projector.Project(ctx, event); err != nil {
				log.Printf("Replay projection error for %s: %v", projector.GetProjectionName(), err)
			} else {
				projectedCount++
			}
		}
	}

	return map[string]interface{}{
		"replayed":         true,
		"events_count":     len(events),
		"projections_count": projectedCount,
		"projectors":       len(h.projectors),
	}, nil
}

func (h *EventSourcingHandler) getProjection(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectionName, ok := args["projection_name"].(string)
	if !ok {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid projection_name parameter")
	}

	projector, exists := h.projectors[projectionName]
	if !exists {
		return nil, mcp.NewMCPError("projection_not_found", "Projection not found", projectionName)
	}

	switch projectionName {
	case "user_projection":
		userProjector := projector.(*UserProjector)
		if entityID, exists := args["entity_id"]; exists {
			if userID, ok := entityID.(string); ok {
				if user, found := userProjector.GetUser(userID); found {
					return map[string]interface{}{
						"projection": projectionName,
						"entity_id":  userID,
						"data":       user,
					}, nil
				} else {
					return map[string]interface{}{
						"projection": projectionName,
						"entity_id":  userID,
						"found":      false,
					}, nil
				}
			}
		} else {
			users := userProjector.GetAllUsers()
			return map[string]interface{}{
				"projection": projectionName,
				"data":       users,
				"count":      len(users),
			}, nil
		}
	}

	return nil, mcp.NewMCPError("projection_error", "Failed to get projection data")
}

func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

func main() {
	// Create event store
	eventStore := NewInMemoryEventStore()

	// Create MCP server
	s := server.NewServer("Event Sourcing MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8080),
	)

	// Register event sourcing tool
	eventSourcingTool := NewEventSourcingTool()
	eventSourcingHandler := NewEventSourcingHandler(eventStore)

	if err := s.RegisterTool(eventSourcingTool, eventSourcingHandler); err != nil {
		log.Fatalf("Failed to register event sourcing tool: %v", err)
	}

	fmt.Println("📚 Event Sourcing MCP Server starting on :8080")
	fmt.Println()
	fmt.Println("Available operations:")
	fmt.Println("  • save_event        - Save event to event store")
	fmt.Println("  • get_events        - Get events for aggregate")
	fmt.Println("  • get_events_by_type - Get events by type")
	fmt.Println("  • replay_events     - Replay events to rebuild projections")
	fmt.Println("  • get_projection    - Get current projection state")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{
      "tool_name": "event_sourcing",
      "operation_name": "save_event",
      "arguments": {
        "event_type": "user_created",
        "aggregate_id": "user-123",
        "data": "{\"name\":\"John Doe\",\"email\":\"john@example.com\"}"
      }
    }'`)

	if err := s.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
