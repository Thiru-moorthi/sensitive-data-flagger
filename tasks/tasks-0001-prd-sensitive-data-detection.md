# Task List: Sensitive Data Detection Microservice

Based on PRD: `0001-prd-sensitive-data-detection.md`

## Current State Assessment

- **Codebase Status:** Greenfield project - no existing Go code
- **Infrastructure:** None - need to set up from scratch
- **Architecture Pattern:** Will implement as standalone Go microservice using standard library
- **Dependencies:** Minimal - primarily Go standard library

## Relevant Files

- `go.mod` - Go module definition with dependencies
- `go.sum` - Go dependency checksums
- `main.go` - Application entry point and HTTP server setup
- `internal/detector/detector.go` - Core detection logic interface and orchestration
- `internal/detector/ssn.go` - SSN detection implementation
- `internal/detector/creditcard.go` - Credit card detection with Luhn validation
- `internal/detector/email.go` - Email detection implementation
- `internal/detector/luhn.go` - Luhn algorithm validator utility
- `internal/detector/detector_test.go` - Tests for main detector
- `internal/detector/ssn_test.go` - Tests for SSN detection
- `internal/detector/creditcard_test.go` - Tests for credit card detection
- `internal/detector/email_test.go` - Tests for email detection
- `internal/detector/luhn_test.go` - Tests for Luhn validator
- `internal/handlers/handlers.go` - HTTP request handlers for /api/v1/flagdata
- `internal/handlers/handlers_test.go` - Tests for HTTP handlers
- `internal/models/models.go` - Request/response models and data structures
- `Dockerfile` - Container definition for deployment
- `README.md` - Project documentation and API usage guide
- `.gitignore` - Git ignore patterns for Go projects

### Notes

- Unit tests should be placed alongside the code files they are testing (e.g., `detector.go` and `detector_test.go` in the same directory).
- Use `go test ./...` to run all tests in the project.
- Use `go test -v ./internal/detector` to run tests for a specific package.

## Tasks

- [ ] 1.0 Initialize Go project structure and dependencies
  - [x] 1.1 Initialize Go module with `go mod init`
  - [x] 1.2 Create directory structure (internal/detector, internal/handlers, internal/models)
  - [x] 1.3 Create main.go with basic structure and imports
  - [x] 1.4 Create .gitignore file for Go projects
  - [x] 1.5 Create internal/models/models.go with request/response struct definitions
- [ ] 2.0 Implement core detection logic for sensitive data patterns
  - [x] 2.1 Implement Luhn algorithm validator in internal/detector/luhn.go
  - [x] 2.2 Implement SSN detection in internal/detector/ssn.go (with and without dashes)
  - [x] 2.3 Implement credit card detection in internal/detector/creditcard.go (all major providers)
  - [x] 2.4 Integrate Luhn validation into credit card detector
  - [x] 2.5 Implement email detection in internal/detector/email.go
  - [x] 2.6 Create main detector orchestrator in internal/detector/detector.go that coordinates all detectors
- [ ] 3.0 Implement REST API handlers and routing
  - [x] 3.1 Implement POST /api/v1/flagdata handler in internal/handlers/handlers.go
  - [x] 3.2 Add request validation (JSON parsing, required fields, content size limits)
  - [x] 3.3 Add error handling with proper HTTP status codes and error response format
  - [x] 3.4 Integrate detector logic into handler
  - [x] 3.5 Set up HTTP router and server in main.go with graceful shutdown
  - [x] 3.6 Add basic logging for errors and service health
- [ ] 4.0 Add comprehensive unit tests for all components
  - [x] 4.1 Write tests for Luhn validator (internal/detector/luhn_test.go)
  - [x] 4.2 Write tests for SSN detector with various formats (internal/detector/ssn_test.go)
  - [x] 4.3 Write tests for credit card detector including Luhn validation (internal/detector/creditcard_test.go)
  - [x] 4.4 Write tests for email detector (internal/detector/email_test.go)
  - [x] 4.5 Write tests for main detector orchestrator (internal/detector/detector_test.go)
  - [x] 4.6 Write tests for HTTP handlers including error cases (internal/handlers/handlers_test.go)
  - [x] 4.7 Run full test suite and ensure 100% pass rate
- [ ] 5.0 Add containerization and documentation
  - [ ] 5.1 Create Dockerfile with multi-stage build
  - [ ] 5.2 Create README.md with API documentation, usage examples, and setup instructions
  - [ ] 5.3 Add environment variable configuration support
  - [ ] 5.4 Document open questions decisions (offset indexing, content size limits, etc.)

