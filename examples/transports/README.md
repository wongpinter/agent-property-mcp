# MCP Transport Examples

This directory demonstrates the multiple transport protocols supported by the MCP framework: HTTP, stdio, and Server-Sent Events (SSE).

## Overview

The MCP framework supports three transport protocols:

1. **HTTP**: Traditional request-response over HTTP with JSON payloads
2. **stdio**: Standard input/output communication for command-line tools
3. **SSE**: Server-Sent Events for real-time streaming communication

## Multi-Transport Server

**File:** `multi_transport_server.go`

### Features
- Demonstrates all three transport protocols in a single server
- Transport abstraction layer for protocol-agnostic message handling
- Automatic client management for SSE connections
- Graceful shutdown handling

### Running the Server

#### Full Multi-Transport Mode
```bash
go run multi_transport_server.go
```

This starts:
- SSE server on `localhost:8089/mcp/sse`
- stdio transport (ready for pipe input)

#### Stdio-Only Mode
```bash
go run multi_transport_server.go stdio
```

This runs the server in stdio-only mode for command-line usage.

## Transport Protocols

### 1. HTTP Transport

Traditional HTTP-based communication with JSON request/response.

**Endpoints:**
- `GET /mcp/status` - Server status
- `GET /mcp/tools` - List available tools
- `POST /mcp/tools/invoke` - Invoke a tool
- `GET /mcp/prompts` - List available prompts
- `POST /mcp/prompts/invoke` - Invoke a prompt

**Example:**
```bash
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "echo",
    "operation_name": "echo",
    "arguments": {
      "message": "Hello HTTP!",
      "transport": "http"
    }
  }'
```

### 2. stdio Transport

Standard input/output communication using line-delimited JSON.

**Message Format:**
```json
{"method": "tools/invoke", "id": "1", "params": {"tool_name": "echo", "operation_name": "echo", "arguments": {"message": "Hello stdio!"}}}
```

**Examples:**

Test server status:
```bash
echo '{"method": "server/status", "id": "1"}' | go run multi_transport_server.go stdio
```

Invoke echo tool:
```bash
echo '{"method": "tools/invoke", "id": "2", "params": {"tool_name": "echo", "operation_name": "echo", "arguments": {"message": "Hello stdio!", "transport": "stdio"}}}' | go run multi_transport_server.go stdio
```

List tools:
```bash
echo '{"method": "tools/list", "id": "3"}' | go run multi_transport_server.go stdio
```

**Interactive Mode:**
```bash
go run multi_transport_server.go stdio
# Then type JSON messages line by line
{"method": "server/status", "id": "1"}
{"method": "tools/list", "id": "2"}
```

### 3. SSE (Server-Sent Events) Transport

Real-time streaming communication using Server-Sent Events.

**Connection:**
```javascript
const eventSource = new EventSource('http://localhost:8089/mcp/sse');

eventSource.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('Received:', message);
};

eventSource.onerror = function(event) {
    console.error('SSE error:', event);
};
```

**Sending Messages:**
```javascript
// Send message via POST to /mcp/sse/send
fetch('http://localhost:8089/mcp/sse/send', {
    method: 'POST',
    headers: {
        'Content-Type': 'application/x-www-form-urlencoded',
    },
    body: 'message=' + encodeURIComponent(JSON.stringify({
        method: 'tools/invoke',
        id: '1',
        params: {
            tool_name: 'echo',
            operation_name: 'echo',
            arguments: {
                message: 'Hello SSE!',
                transport: 'sse'
            }
        }
    }))
});
```

**HTML Example:**
```html
<!DOCTYPE html>
<html>
<head>
    <title>MCP SSE Client</title>
</head>
<body>
    <div id="messages"></div>
    <input type="text" id="messageInput" placeholder="Enter message">
    <button onclick="sendMessage()">Send</button>

    <script>
        const eventSource = new EventSource('http://localhost:8089/mcp/sse');
        const messagesDiv = document.getElementById('messages');

        eventSource.onmessage = function(event) {
            const message = JSON.parse(event.data);
            messagesDiv.innerHTML += '<div>' + JSON.stringify(message, null, 2) + '</div>';
        };

        function sendMessage() {
            const input = document.getElementById('messageInput');
            const message = {
                method: 'tools/invoke',
                id: Date.now().toString(),
                params: {
                    tool_name: 'echo',
                    operation_name: 'echo',
                    arguments: {
                        message: input.value,
                        transport: 'sse'
                    }
                }
            };

            fetch('http://localhost:8089/mcp/sse/send', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: 'message=' + encodeURIComponent(JSON.stringify(message))
            });

            input.value = '';
        }
    </script>
</body>
</html>
```

## Transport Abstraction

The framework provides a transport abstraction layer that allows:

### Transport Interface
```go
type Transport interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    Send(ctx context.Context, message *Message) error
    Receive() <-chan *Message
    Type() TransportType
    IsConnected() bool
}
```

### Transport Manager
```go
type TransportManager struct {
    // Manages multiple transports
    // Routes messages between transports and handlers
    // Provides unified interface for all protocols
}
```

### Message Format
```go
type Message struct {
    ID     string                 `json:"id,omitempty"`
    Method string                 `json:"method"`
    Params map[string]interface{} `json:"params,omitempty"`
    Result interface{}            `json:"result,omitempty"`
    Error  *mcp.MCPError         `json:"error,omitempty"`
}
```

## Configuration

### stdio Configuration
```go
type StdioConfig struct {
    UseStderr     bool `json:"use_stderr"`      // Write errors to stderr
    BufferSize    int  `json:"buffer_size"`     // Read buffer size
    LineDelimited bool `json:"line_delimited"`  // Line-delimited JSON
}
```

### SSE Configuration
```go
type SSEConfig struct {
    Host              string        `json:"host"`
    Port              int           `json:"port"`
    Path              string        `json:"path"`
    AllowOrigin       string        `json:"allow_origin"`
    AllowCredentials  bool          `json:"allow_credentials"`
    KeepAliveInterval time.Duration `json:"keep_alive_interval"`
    ClientTimeout     time.Duration `json:"client_timeout"`
    MessageBufferSize int           `json:"message_buffer_size"`
}
```

## Use Cases

### stdio Transport
- **Command-line tools**: Perfect for CLI applications
- **Shell scripting**: Easy integration with shell scripts
- **Process communication**: Inter-process communication
- **Testing**: Simple testing with echo commands

### SSE Transport
- **Real-time dashboards**: Live data streaming
- **Notifications**: Push notifications to web clients
- **Live monitoring**: Real-time system monitoring
- **Chat applications**: Real-time messaging

### HTTP Transport
- **Web APIs**: Traditional REST-like APIs
- **Integration**: Easy integration with existing HTTP infrastructure
- **Load balancing**: Works with standard HTTP load balancers
- **Caching**: Can leverage HTTP caching mechanisms

## Testing

### Unit Tests
```bash
go test ./pkg/transport/...
```

### Integration Tests
```bash
# Test stdio
echo '{"method": "server/status", "id": "1"}' | go run multi_transport_server.go stdio

# Test SSE (requires browser or curl with SSE support)
curl -N -H "Accept: text/event-stream" http://localhost:8089/mcp/sse
```

### Load Testing
```bash
# stdio load test
for i in {1..100}; do
    echo '{"method": "server/status", "id": "'$i'"}' | go run multi_transport_server.go stdio &
done
wait
```

## Best Practices

### Transport Selection
- **stdio**: Use for CLI tools and process communication
- **HTTP**: Use for web APIs and traditional client-server architectures
- **SSE**: Use for real-time streaming and push notifications

### Error Handling
- All transports provide consistent error handling
- Errors are returned in standardized MCP error format
- Transport-specific errors are wrapped appropriately

### Performance Considerations
- **stdio**: Lowest latency, highest throughput for local communication
- **HTTP**: Good for request-response patterns, supports caching
- **SSE**: Good for real-time streaming, maintains persistent connections

### Security
- **stdio**: Inherits process security model
- **HTTP**: Supports standard HTTP security (HTTPS, authentication)
- **SSE**: Supports CORS and standard web security practices

This transport system provides maximum flexibility for different deployment scenarios while maintaining a consistent programming interface.
