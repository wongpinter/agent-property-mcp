# Contributing to ProperMCP

We welcome contributions to ProperMCP! This document provides guidelines for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Contributing Guidelines](#contributing-guidelines)
- [Pull Request Process](#pull-request-process)
- [Coding Standards](#coding-standards)
- [Testing Guidelines](#testing-guidelines)
- [Documentation](#documentation)
- [Issue Reporting](#issue-reporting)

## Code of Conduct

This project adheres to a code of conduct that we expect all contributors to follow. Please read and follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Getting Started

### Prerequisites

- Go 1.21 or later
- Git
- Make (optional, for using Makefile commands)
- Docker (for running integration tests)

### Development Setup

1. **Fork the repository**
   ```bash
   # Fork the repo on GitHub, then clone your fork
   git clone https://github.com/your-username/propermcp.git
   cd propermcp
   ```

2. **Add upstream remote**
   ```bash
   git remote add upstream https://github.com/original-org/propermcp.git
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run tests to verify setup**
   ```bash
   go test ./...
   ```

5. **Run examples to verify functionality**
   ```bash
   go run examples/calculator/main.go
   ```

### Project Structure

```
propermcp/
├── pkg/                    # Core library code
│   ├── mcp/               # MCP interfaces and types
│   ├── server/            # Server implementation
│   └── transport/         # Transport protocols
├── examples/              # Example implementations
├── tests/                 # Test suites
│   ├── unit/             # Unit tests
│   └── integration/      # Integration tests
├── docs/                 # Documentation
├── scripts/              # Build and utility scripts
├── .github/              # GitHub workflows and templates
├── Makefile              # Build automation
├── go.mod                # Go module definition
└── README.md             # Project overview
```

## Contributing Guidelines

### Types of Contributions

We welcome several types of contributions:

1. **Bug Reports**: Help us identify and fix issues
2. **Feature Requests**: Suggest new features or improvements
3. **Code Contributions**: Bug fixes, new features, performance improvements
4. **Documentation**: Improve existing docs or add new documentation
5. **Examples**: Add new examples or improve existing ones
6. **Tests**: Add or improve test coverage

### Before You Start

1. **Check existing issues**: Look for existing issues or discussions about your idea
2. **Create an issue**: For significant changes, create an issue to discuss the approach
3. **Get feedback**: Engage with maintainers and community for feedback
4. **Start small**: Begin with small, focused contributions

### Development Workflow

1. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**
   - Follow coding standards
   - Add tests for new functionality
   - Update documentation as needed

3. **Test your changes**
   ```bash
   # Run all tests
   make test
   
   # Run specific test suites
   go test ./pkg/...
   go test ./tests/unit/...
   go test ./tests/integration/...
   
   # Run with coverage
   make test-coverage
   ```

4. **Commit your changes**
   ```bash
   git add .
   git commit -m "feat: add new feature description"
   ```

5. **Push and create PR**
   ```bash
   git push origin feature/your-feature-name
   ```

## Pull Request Process

### Before Submitting

- [ ] Code follows project coding standards
- [ ] Tests pass locally
- [ ] New functionality includes tests
- [ ] Documentation is updated
- [ ] Commit messages follow conventional format
- [ ] No merge conflicts with main branch

### PR Requirements

1. **Clear Description**: Explain what changes you made and why
2. **Issue Reference**: Link to related issues using `Fixes #123` or `Closes #123`
3. **Test Coverage**: Include tests for new functionality
4. **Documentation**: Update relevant documentation
5. **Breaking Changes**: Clearly mark any breaking changes

### PR Template

```markdown
## Description
Brief description of changes made.

## Type of Change
- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] Documentation update

## Related Issues
Fixes #(issue number)

## Testing
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed

## Checklist
- [ ] Code follows project style guidelines
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] Tests added for new functionality
```

### Review Process

1. **Automated Checks**: CI/CD pipeline runs tests and checks
2. **Code Review**: Maintainers review code for quality and design
3. **Feedback**: Address any feedback or requested changes
4. **Approval**: Once approved, maintainers will merge the PR

## Coding Standards

### Go Style Guide

Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) and these additional guidelines:

#### Formatting
```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run
```

#### Naming Conventions
- Use `camelCase` for variables and functions
- Use `PascalCase` for exported types and functions
- Use descriptive names that explain purpose
- Avoid abbreviations unless they're well-known

#### Error Handling
```go
// Good: Explicit error handling
result, err := someFunction()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}

// Bad: Ignoring errors
result, _ := someFunction()
```

#### Interface Design
```go
// Good: Small, focused interfaces
type Reader interface {
    Read([]byte) (int, error)
}

// Bad: Large interfaces with many methods
type EverythingDoer interface {
    Read() error
    Write() error
    Process() error
    Validate() error
}
```

#### Package Organization
- Keep packages focused on a single responsibility
- Use clear, descriptive package names
- Avoid circular dependencies
- Place interfaces close to their usage

### MCP-Specific Guidelines

#### Tool Implementation
```go
// Good: Clear tool structure
type CalculatorTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func (t *CalculatorTool) Name() string {
    return t.name
}

// Implement all required methods...
```

#### Error Handling
```go
// Good: Use MCP error types
return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a number", key)

// Bad: Generic errors
return nil, errors.New("bad parameter")
```

#### Parameter Validation
```go
// Good: Comprehensive validation
func validateParameters(args map[string]interface{}) error {
    if value, exists := args["required_param"]; !exists {
        return mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing required parameter", "required_param")
    } else if _, ok := value.(string); !ok {
        return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a string", "required_param")
    }
    return nil
}
```

## Testing Guidelines

### Test Structure

```go
func TestCalculatorAdd(t *testing.T) {
    // Arrange
    calculator := NewCalculatorHandler()
    args := map[string]interface{}{
        "a": 5.0,
        "b": 3.0,
    }
    
    // Act
    result, err := calculator.Handle(context.Background(), "add", args)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    
    resultMap, ok := result.(map[string]interface{})
    assert.True(t, ok)
    assert.Equal(t, 8.0, resultMap["result"])
}
```

### Test Categories

#### Unit Tests
- Test individual functions and methods
- Mock external dependencies
- Fast execution
- High coverage

```go
func TestToolValidation(t *testing.T) {
    tests := []struct {
        name    string
        args    map[string]interface{}
        wantErr bool
    }{
        {
            name: "valid parameters",
            args: map[string]interface{}{"a": 1.0, "b": 2.0},
            wantErr: false,
        },
        {
            name: "missing parameter",
            args: map[string]interface{}{"a": 1.0},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := validateParameters(tt.args)
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

#### Integration Tests
- Test component interactions
- Use real dependencies when possible
- Test complete workflows

```go
func TestServerIntegration(t *testing.T) {
    // Setup test server
    server := setupTestServer(t)
    defer server.Close()
    
    // Test tool invocation
    resp, err := http.Post(
        server.URL+"/mcp/tools/invoke",
        "application/json",
        strings.NewReader(`{"tool_name":"calculator","operation_name":"add","arguments":{"a":5,"b":3}}`),
    )
    
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

### Test Utilities

```go
// Test helpers
func setupTestServer(t *testing.T) *httptest.Server {
    s := server.NewServer("Test Server", "1.0.0")
    
    // Register test tools
    tool := NewCalculatorTool()
    handler := NewCalculatorHandler()
    require.NoError(t, s.RegisterTool(tool, handler))
    
    return httptest.NewServer(s.Handler())
}

func assertMCPError(t *testing.T, err error, expectedCode string) {
    var mcpErr *mcp.MCPError
    require.True(t, errors.As(err, &mcpErr))
    assert.Equal(t, expectedCode, mcpErr.Code)
}
```

## Documentation

### Code Documentation

```go
// CalculatorTool provides basic mathematical operations.
// It supports addition, subtraction, multiplication, and division
// with proper error handling for edge cases like division by zero.
type CalculatorTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

// Handle processes calculator operations and returns results.
// It validates input parameters and performs the requested mathematical operation.
//
// Parameters:
//   - ctx: Request context for cancellation and timeouts
//   - operation: The mathematical operation to perform (add, subtract, multiply, divide)
//   - args: Map containing the operands 'a' and 'b' as numbers
//
// Returns:
//   - interface{}: Result map containing the calculation result and metadata
//   - error: MCP error if validation fails or operation is unsupported
func (h *CalculatorHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Implementation...
}
```

### README Updates

When adding new features:
- Update feature list
- Add usage examples
- Update API documentation links
- Include any new dependencies

### Example Documentation

```go
// examples/new-feature/README.md
# New Feature Example

This example demonstrates how to use the new feature.

## Overview
Brief description of what this example shows.

## Running the Example
```bash
go run main.go
```

## Key Concepts
- Concept 1: Explanation
- Concept 2: Explanation

## API Usage
```go
// Code example
```
```

## Issue Reporting

### Bug Reports

Use the bug report template and include:

- **Description**: Clear description of the bug
- **Steps to Reproduce**: Detailed steps to reproduce the issue
- **Expected Behavior**: What you expected to happen
- **Actual Behavior**: What actually happened
- **Environment**: Go version, OS, ProperMCP version
- **Additional Context**: Logs, screenshots, etc.

### Feature Requests

Use the feature request template and include:

- **Problem**: What problem does this solve?
- **Solution**: Proposed solution or feature
- **Alternatives**: Alternative solutions considered
- **Additional Context**: Use cases, examples, etc.

### Security Issues

For security vulnerabilities:
- **Do not** create public issues
- Email security@propermcp.dev
- Include detailed description and reproduction steps
- Allow time for fix before public disclosure

## Release Process

### Versioning

We follow [Semantic Versioning](https://semver.org/):
- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

### Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
type(scope): description

feat(server): add new authentication middleware
fix(transport): resolve connection timeout issue
docs(api): update tool registration examples
test(calculator): add edge case tests
```

Types:
- `feat`: New features
- `fix`: Bug fixes
- `docs`: Documentation changes
- `test`: Test additions/changes
- `refactor`: Code refactoring
- `perf`: Performance improvements
- `chore`: Maintenance tasks

## Getting Help

- **Documentation**: Check [docs/](docs/) directory
- **Examples**: Look at [examples/](examples/) directory
- **Discussions**: Use GitHub Discussions for questions
- **Issues**: Create issues for bugs and feature requests
- **Community**: Join our community channels

## Recognition

Contributors will be recognized in:
- CONTRIBUTORS.md file
- Release notes
- Project documentation

Thank you for contributing to ProperMCP! 🚀
