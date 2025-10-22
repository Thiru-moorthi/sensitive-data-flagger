package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"sensitive-data-flagger/internal/detector"
	"sensitive-data-flagger/internal/models"
)

const (
	// MaxContentSize is the maximum allowed content size (1MB)
	MaxContentSize = 1024 * 1024 // 1MB
)

// ValidationError represents a validation error
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// FlagDataHandler handles POST requests to /api/v1/flagdata
func FlagDataHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set response content type
	w.Header().Set("Content-Type", "application/json")

	// Parse and validate request
	request, err := parseRequest(r)
	if err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Detect sensitive data
	response := detector.DetectSensitiveData(request.Content)

	// Send response
	sendJSON(w, response, http.StatusOK)
}

// parseRequest parses and validates the incoming request
func parseRequest(r *http.Request) (*models.FlagDataRequest, error) {
	// Limit request body size
	r.Body = http.MaxBytesReader(nil, r.Body, MaxContentSize)

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	// Parse JSON
	var request models.FlagDataRequest
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, err
	}

	// Validate required fields
	if request.Content == "" {
		return nil, &ValidationError{Message: "content field is required"}
	}

	return &request, nil
}

// sendJSON sends a JSON response
func sendJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// sendError sends an error response
func sendError(w http.ResponseWriter, message string, statusCode int) {
	w.WriteHeader(statusCode)
	errorResponse := models.ErrorResponse{
		Error: message,
	}
	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		log.Printf("Error encoding error response: %v", err)
	}
}
