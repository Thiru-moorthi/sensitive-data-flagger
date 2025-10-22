package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sensitive-data-flagger/internal/models"
)

func TestFlagDataHandler_Success(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantSSN   bool
		wantCC    bool
		wantEmail bool
	}{
		{
			name:      "Content with all types",
			content:   "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com",
			wantSSN:   true,
			wantCC:    true,
			wantEmail: true,
		},
		{
			name:      "Content with only SSN",
			content:   "My SSN is 987654321",
			wantSSN:   true,
			wantCC:    false,
			wantEmail: false,
		},
		{
			name:      "Content with only credit card",
			content:   "Card: 5425233430109903",
			wantSSN:   false,
			wantCC:    true,
			wantEmail: false,
		},
		{
			name:      "Content with only email",
			content:   "Contact: admin@test.org",
			wantSSN:   false,
			wantCC:    false,
			wantEmail: true,
		},
		{
			name:      "No sensitive data",
			content:   "This is just regular text",
			wantSSN:   false,
			wantCC:    false,
			wantEmail: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody := models.FlagDataRequest{Content: tt.content}
			body, _ := json.Marshal(reqBody)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			FlagDataHandler(w, req)

			// Check status code
			if w.Code != http.StatusOK {
				t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
			}

			// Check content type
			if ct := w.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Expected Content-Type application/json, got %s", ct)
			}

			// Parse response
			var response models.FlagDataResponse
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to parse response: %v", err)
			}

			// Check for expected data types
			_, hasSSN := response.Flags["ssn"]
			if hasSSN != tt.wantSSN {
				t.Errorf("SSN detection: got %v, want %v", hasSSN, tt.wantSSN)
			}

			_, hasCC := response.Flags["cc"]
			if hasCC != tt.wantCC {
				t.Errorf("Credit card detection: got %v, want %v", hasCC, tt.wantCC)
			}

			_, hasEmail := response.Flags["email"]
			if hasEmail != tt.wantEmail {
				t.Errorf("Email detection: got %v, want %v", hasEmail, tt.wantEmail)
			}
		})
	}
}

func TestFlagDataHandler_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/api/v1/flagdata", nil)
			w := httptest.NewRecorder()

			FlagDataHandler(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
			}

			var errResp models.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("Failed to parse error response: %v", err)
			}

			if errResp.Error == "" {
				t.Error("Expected error message, got empty string")
			}
		})
	}
}

func TestFlagDataHandler_MalformedJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "Invalid JSON syntax",
			body: `{"content": "test"`,
		},
		{
			name: "Not JSON at all",
			body: "this is not json",
		},
		{
			name: "Empty object",
			body: "{}",
		},
		{
			name: "Null content",
			body: `{"content": null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			FlagDataHandler(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
			}

			var errResp models.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("Failed to parse error response: %v", err)
			}

			if errResp.Error == "" {
				t.Error("Expected error message, got empty string")
			}
		})
	}
}

func TestFlagDataHandler_MissingContentField(t *testing.T) {
	reqBody := models.FlagDataRequest{Content: ""}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var errResp models.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errResp.Error == "" {
		t.Error("Expected error message, got empty string")
	}
}

func TestFlagDataHandler_ContentSizeLimit(t *testing.T) {
	// Create content larger than MaxContentSize (1MB)
	largeContent := strings.Repeat("a", MaxContentSize+1)
	reqBody := models.FlagDataRequest{Content: largeContent}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for oversized content, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestFlagDataHandler_ResponseStructure(t *testing.T) {
	reqBody := models.FlagDataRequest{
		Content: "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	var response models.FlagDataResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify response has flags
	if response.Flags == nil {
		t.Fatal("Response flags is nil")
	}

	// Verify each flag type has proper structure
	if ssn, ok := response.Flags["ssn"]; ok {
		if len(ssn.Offsets) != len(ssn.Text) {
			t.Errorf("SSN offsets and text arrays have different lengths: %d vs %d", len(ssn.Offsets), len(ssn.Text))
		}
		if len(ssn.Offsets) == 0 {
			t.Error("SSN offsets array is empty")
		}
	} else {
		t.Error("Expected SSN in response")
	}

	if cc, ok := response.Flags["cc"]; ok {
		if len(cc.Offsets) != len(cc.Text) {
			t.Errorf("CC offsets and text arrays have different lengths: %d vs %d", len(cc.Offsets), len(cc.Text))
		}
		if len(cc.Offsets) == 0 {
			t.Error("CC offsets array is empty")
		}
	} else {
		t.Error("Expected credit card in response")
	}

	if email, ok := response.Flags["email"]; ok {
		if len(email.Offsets) != len(email.Text) {
			t.Errorf("Email offsets and text arrays have different lengths: %d vs %d", len(email.Offsets), len(email.Text))
		}
		if len(email.Offsets) == 0 {
			t.Error("Email offsets array is empty")
		}
	} else {
		t.Error("Expected email in response")
	}
}

func TestFlagDataHandler_EmptyResponse(t *testing.T) {
	reqBody := models.FlagDataRequest{Content: "No sensitive data here"}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response models.FlagDataResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if len(response.Flags) != 0 {
		t.Errorf("Expected empty flags map, got %d entries", len(response.Flags))
	}
}

func TestParseRequest_Valid(t *testing.T) {
	reqBody := models.FlagDataRequest{Content: "test content"}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	parsedReq, err := parseRequest(req)

	if err != nil {
		t.Fatalf("parseRequest returned error: %v", err)
	}

	if parsedReq.Content != "test content" {
		t.Errorf("Expected content %q, got %q", "test content", parsedReq.Content)
	}
}

func TestParseRequest_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", strings.NewReader("invalid json"))
	_, err := parseRequest(req)

	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestParseRequest_MissingContent(t *testing.T) {
	reqBody := models.FlagDataRequest{Content: ""}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
	_, err := parseRequest(req)

	if err == nil {
		t.Error("Expected error for missing content, got nil")
	}
}

func TestSendJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := models.FlagDataResponse{
		Flags: map[string]models.SensitiveDataMatch{
			"test": {
				Offsets: []string{"0-5"},
				Text:    []string{"test"},
			},
		},
	}

	sendJSON(w, data, http.StatusOK)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response models.FlagDataResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
}

func TestSendError(t *testing.T) {
	tests := []struct {
		name       string
		message    string
		statusCode int
	}{
		{
			name:       "Bad Request",
			message:    "Invalid request",
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "Method Not Allowed",
			message:    "Method not allowed",
			statusCode: http.StatusMethodNotAllowed,
		},
		{
			name:       "Internal Server Error",
			message:    "Internal error",
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			sendError(w, tt.message, tt.statusCode)

			if w.Code != tt.statusCode {
				t.Errorf("Expected status %d, got %d", tt.statusCode, w.Code)
			}

			var errResp models.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("Failed to parse error response: %v", err)
			}

			if errResp.Error != tt.message {
				t.Errorf("Expected error message %q, got %q", tt.message, errResp.Error)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	err := &ValidationError{Message: "test error"}

	if err.Error() != "test error" {
		t.Errorf("Expected error message %q, got %q", "test error", err.Error())
	}
}

func TestFlagDataHandler_EdgeCases(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		expectedStatus int
	}{
		{
			name:           "Very long content within limits",
			content:        strings.Repeat("a", 100000),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Content with special characters",
			content:        "Special: !@#$%^&*()_+-=[]{}|;:',.<>?/~`",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Content with unicode",
			content:        "Unicode: 你好世界 🌍",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Content with newlines and tabs",
			content:        "Line1\nLine2\tTabbed",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody := models.FlagDataRequest{Content: tt.content}
			body, _ := json.Marshal(reqBody)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			FlagDataHandler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestFlagDataHandler_EmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader([]byte{}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for empty body, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestFlagDataHandler_NilBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	FlagDataHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for nil body, got %d", http.StatusBadRequest, w.Code)
	}
}

func BenchmarkFlagDataHandler(b *testing.B) {
	reqBody := models.FlagDataRequest{
		Content: "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com",
	}
	body, _ := json.Marshal(reqBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		FlagDataHandler(w, req)
	}
}

func TestParseRequest_BodyReadError(t *testing.T) {
	// Create a reader that always returns an error
	errorReader := &errorReader{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flagdata", errorReader)

	_, err := parseRequest(req)

	if err == nil {
		t.Error("Expected error when body read fails, got nil")
	}
}

// errorReader is a reader that always returns an error
type errorReader struct{}

func (e *errorReader) Read(p []byte) (n int, err error) {
	return 0, io.ErrUnexpectedEOF
}
