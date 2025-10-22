# Sensitive Data Flagger

A lightweight Go microservice that detects sensitive data (Social Security Numbers, credit card numbers, and email addresses) in text content via a REST API.

> 🎯 **Built using Vibe Coding**: This project was developed using the structured AI development workflow from [Ray Carson's AI Dev Tasks](https://github.com/snarktank/ai-dev-tasks), which guides AI assistants through PRD creation, task generation, and iterative implementation.

## Features

- **Multiple Detection Types**: Identifies SSNs, credit card numbers, and email addresses
- **Accurate Credit Card Validation**: Uses Luhn algorithm to reduce false positives
- **Precise Location Tracking**: Returns character offsets for all detected sensitive data
- **RESTful API**: Simple JSON-based API for easy integration
- **Graceful Shutdown**: Handles SIGINT/SIGTERM for clean server shutdown
- **Configurable**: Port configuration via environment variables

## Supported Sensitive Data Types

### Social Security Numbers (SSN)
- Format with dashes: `123-45-6789`
- Format without dashes: `123456789`

### Credit Card Numbers
- **Visa**: 16 digits, starts with 4
- **MasterCard**: 16 digits, starts with 51-55 or 2221-2720
- **American Express**: 15 digits, starts with 34 or 37
- **Discover**: 16 digits, starts with 6011, 644-649, or 65
- All credit cards validated using the Luhn algorithm

### Email Addresses
- Standard email format: `user@domain.com`

## Quick Start

### Prerequisites
- Go 1.24.7 or higher

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd sensitive-data-flagger

# Download dependencies
go mod download

# Run the service
go run main.go
```

The service will start on port `8090` by default.

### Using a Custom Port

```bash
PORT=3000 go run main.go
```

## API Documentation

### Endpoint

```
POST /api/v1/flagdata
```

### Request Format

```json
{
  "content": "Your text content to scan for sensitive data"
}
```

### Response Format

**Success Response (HTTP 200):**

```json
{
  "flags": {
    "email": {
      "offsets": ["0-19"],
      "text": ["user@example.com"]
    },
    "cc": {
      "offsets": ["50-68"],
      "text": ["4532-1234-5678-9010"]
    },
    "ssn": {
      "offsets": ["100-111"],
      "text": ["123-45-6789"]
    }
  }
}
```

**No Sensitive Data Found (HTTP 200):**

```json
{
  "flags": {}
}
```

**Error Response (HTTP 400/500):**

```json
{
  "error": "Description of what went wrong"
}
```

### Example Usage

#### Using cURL

```bash
curl -X POST http://localhost:8090/api/v1/flagdata \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Contact me at john@example.com or call my SSN 123-45-6789"
  }'
```

#### Using HTTPie

```bash
http POST localhost:8090/api/v1/flagdata \
  content="My credit card is 4532-1234-5678-9010"
```

#### Using Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type Request struct {
    Content string `json:"content"`
}

type Response struct {
    Flags map[string]struct {
        Offsets []string `json:"offsets"`
        Text    []string `json:"text"`
    } `json:"flags"`
}

func main() {
    req := Request{
        Content: "Email: test@example.com, SSN: 123-45-6789",
    }
    
    body, _ := json.Marshal(req)
    resp, _ := http.Post(
        "http://localhost:8090/api/v1/flagdata",
        "application/json",
        bytes.NewBuffer(body),
    )
    defer resp.Body.Close()
    
    var result Response
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Printf("Detected sensitive data: %+v\n", result.Flags)
}
```

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### Building

```bash
# Build for current platform
go build -o sensitive-data-flagger

# Run the binary
./sensitive-data-flagger
```

### Building for Different Platforms

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o sensitive-data-flagger-linux

# Windows
GOOS=windows GOARCH=amd64 go build -o sensitive-data-flagger.exe

# macOS
GOOS=darwin GOARCH=amd64 go build -o sensitive-data-flagger-macos
```

## Project Structure

```
.
├── main.go                          # Application entry point
├── go.mod                           # Go module definition
├── internal/
│   ├── detector/                    # Detection logic
│   │   ├── detector.go              # Detector registry and interface
│   │   ├── detector_test.go
│   │   ├── ssn.go                   # SSN detection
│   │   ├── ssn_test.go
│   │   ├── creditcard.go            # Credit card detection
│   │   ├── creditcard_test.go
│   │   ├── email.go                 # Email detection
│   │   ├── email_test.go
│   │   ├── luhn.go                  # Luhn algorithm implementation
│   │   └── luhn_test.go
│   ├── handlers/                    # HTTP handlers
│   │   ├── handlers.go
│   │   └── handlers_test.go
│   └── models/                      # Data models
│       └── models.go
└── tasks/                           # Project documentation
    └── 0001-prd-sensitive-data-detection.md
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Port number for the HTTP server | `8090` |

### Server Timeouts

The service is configured with the following timeouts:
- **Read Timeout**: 10 seconds
- **Write Timeout**: 10 seconds
- **Idle Timeout**: 60 seconds

### Content Size Limit

Maximum request body size: **1MB**

## HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| `200 OK` | Request processed successfully |
| `400 Bad Request` | Invalid request (malformed JSON, missing content field, content too large) |
| `405 Method Not Allowed` | Non-POST request to the endpoint |
| `500 Internal Server Error` | Unexpected server error |

## Design Decisions

### Zero-Based Indexing
Character offsets are zero-based, consistent with most programming languages. For example, offset `"0-5"` refers to characters at positions 0 through 4 (inclusive start, exclusive end).

### Luhn Algorithm Validation
Credit card numbers are validated using the Luhn checksum algorithm to minimize false positives from random digit sequences.

### Extensible Architecture
The detector system uses an interface-based design, making it easy to add new detection types by implementing the `Detector` interface.

### Standard Library First
The service primarily uses Go's standard library to minimize external dependencies and reduce security surface area.

## Limitations

- **First Iteration**: This is a baseline implementation focused on correctness over performance optimization
- **No Authentication**: No built-in authentication or authorization
- **No Rate Limiting**: No request rate limiting
- **No Data Persistence**: Does not store or log the scanned content
- **US SSN Only**: Only detects US Social Security Numbers (not Canadian SIN, UK National Insurance, etc.)
- **Synchronous Processing**: All requests are processed synchronously

## Contributing

When adding new detectors:

1. Implement the `Detector` interface in `internal/detector/`
2. Add comprehensive unit tests
3. Register the detector in `NewDetectorRegistry()`
4. Update this README with detection capabilities

## Security Considerations

- The service does **not log** the content being scanned to prevent accidental exposure of sensitive data
- All detection happens in-memory without persistence
- The service is stateless and suitable for horizontal scaling
- Consider deploying behind an API gateway with authentication and rate limiting in production

## Future Enhancements

Potential improvements for future versions:
- Additional data types (phone numbers, API keys, etc.)
- Batch processing support
- Async processing with webhooks
- Custom pattern configuration
- Streaming support for large content
- Prometheus metrics endpoint
- Health check endpoint

## Development Methodology

This project was built using **Vibe Coding**, a structured AI-assisted development workflow created by [Ray Carson](https://github.com/snarktank/ai-dev-tasks). The methodology follows a systematic approach:

1. **PRD Creation**: Define clear product requirements and scope
2. **Task Generation**: Break down the PRD into granular, actionable tasks
3. **Iterative Implementation**: Guide AI to implement one task at a time with human review

This structured approach ensures code quality, maintainability, and allows for step-by-step verification of AI-generated code. The `vibe/` directory contains the workflow templates used during development.

**Learn more about Vibe Coding**: [github.com/snarktank/ai-dev-tasks](https://github.com/snarktank/ai-dev-tasks)

**Built with Go** | **Vibe Coded** ✨

