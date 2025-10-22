package detector

import (
	"testing"
)

func TestDetectSensitiveData(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantSSN   bool
		wantCC    bool
		wantEmail bool
	}{
		{
			name:      "Content with all three types",
			content:   "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com",
			wantSSN:   true,
			wantCC:    true,
			wantEmail: true,
		},
		{
			name:      "Content with only SSN",
			content:   "My SSN is 123-45-6789",
			wantSSN:   true,
			wantCC:    false,
			wantEmail: false,
		},
		{
			name:      "Content with only credit card",
			content:   "Card number: 4532015112830366",
			wantSSN:   false,
			wantCC:    true,
			wantEmail: false,
		},
		{
			name:      "Content with only email",
			content:   "Contact: user@example.com",
			wantSSN:   false,
			wantCC:    false,
			wantEmail: true,
		},
		{
			name:      "Content with SSN and email",
			content:   "SSN: 987654321 Email: admin@test.org",
			wantSSN:   true,
			wantCC:    false,
			wantEmail: true,
		},
		{
			name:      "Content with credit card and email",
			content:   "Card: 5425233430109903 Email: support@company.com",
			wantSSN:   false,
			wantCC:    true,
			wantEmail: true,
		},
		{
			name:      "Content with no sensitive data",
			content:   "This is just regular text without any sensitive information.",
			wantSSN:   false,
			wantCC:    false,
			wantEmail: false,
		},
		{
			name:      "Empty content",
			content:   "",
			wantSSN:   false,
			wantCC:    false,
			wantEmail: false,
		},
		{
			name:      "Multiple instances of each type",
			content:   "SSN1: 123-45-6789, SSN2: 987654321, Card1: 4532015112830366, Card2: 5425233430109903, Email1: user@test.com, Email2: admin@example.org",
			wantSSN:   true,
			wantCC:    true,
			wantEmail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := DetectSensitiveData(tt.content)

			// Check SSN
			_, hasSSN := response.Flags["ssn"]
			if hasSSN != tt.wantSSN {
				t.Errorf("SSN detection: got %v, want %v", hasSSN, tt.wantSSN)
			}

			// Check credit card
			_, hasCC := response.Flags["cc"]
			if hasCC != tt.wantCC {
				t.Errorf("Credit card detection: got %v, want %v", hasCC, tt.wantCC)
			}

			// Check email
			_, hasEmail := response.Flags["email"]
			if hasEmail != tt.wantEmail {
				t.Errorf("Email detection: got %v, want %v", hasEmail, tt.wantEmail)
			}
		})
	}
}

func TestDetectSensitiveData_ResponseStructure(t *testing.T) {
	content := "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com"
	response := DetectSensitiveData(content)

	// Verify response is not nil
	if response == nil {
		t.Fatal("DetectSensitiveData returned nil response")
	}

	// Verify flags map is not nil
	if response.Flags == nil {
		t.Fatal("Response.Flags is nil")
	}

	// Verify SSN structure
	if ssn, ok := response.Flags["ssn"]; ok {
		if len(ssn.Offsets) == 0 {
			t.Error("SSN offsets array is empty")
		}
		if len(ssn.Text) == 0 {
			t.Error("SSN text array is empty")
		}
		if len(ssn.Offsets) != len(ssn.Text) {
			t.Errorf("SSN offsets and text arrays have different lengths: %d vs %d", len(ssn.Offsets), len(ssn.Text))
		}
	}

	// Verify credit card structure
	if cc, ok := response.Flags["cc"]; ok {
		if len(cc.Offsets) == 0 {
			t.Error("Credit card offsets array is empty")
		}
		if len(cc.Text) == 0 {
			t.Error("Credit card text array is empty")
		}
		if len(cc.Offsets) != len(cc.Text) {
			t.Errorf("Credit card offsets and text arrays have different lengths: %d vs %d", len(cc.Offsets), len(cc.Text))
		}
	}

	// Verify email structure
	if email, ok := response.Flags["email"]; ok {
		if len(email.Offsets) == 0 {
			t.Error("Email offsets array is empty")
		}
		if len(email.Text) == 0 {
			t.Error("Email text array is empty")
		}
		if len(email.Offsets) != len(email.Text) {
			t.Errorf("Email offsets and text arrays have different lengths: %d vs %d", len(email.Offsets), len(email.Text))
		}
	}
}

func TestDetectSensitiveData_EmptyResponse(t *testing.T) {
	content := "No sensitive data here"
	response := DetectSensitiveData(content)

	if response == nil {
		t.Fatal("DetectSensitiveData returned nil response")
	}

	if len(response.Flags) != 0 {
		t.Errorf("Expected empty flags map for content with no sensitive data, got %d entries", len(response.Flags))
	}
}

func TestDetectorRegistry_NewDetectorRegistry(t *testing.T) {
	registry := NewDetectorRegistry()

	if registry == nil {
		t.Fatal("NewDetectorRegistry returned nil")
	}

	if len(registry.detectors) != 3 {
		t.Errorf("Expected 3 default detectors, got %d", len(registry.detectors))
	}
}

func TestDetectorRegistry_AddDetector(t *testing.T) {
	registry := NewDetectorRegistry()
	initialCount := len(registry.detectors)

	// Create a mock detector
	mockDetector := &MockDetector{
		typeID: "mock",
	}

	registry.AddDetector(mockDetector)

	if len(registry.detectors) != initialCount+1 {
		t.Errorf("Expected %d detectors after adding one, got %d", initialCount+1, len(registry.detectors))
	}
}

func TestDetectorRegistry_DetectAll(t *testing.T) {
	registry := NewDetectorRegistry()
	content := "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com"

	response := registry.DetectAll(content)

	if response == nil {
		t.Fatal("DetectAll returned nil response")
	}

	// Should detect all three types
	if _, ok := response.Flags["ssn"]; !ok {
		t.Error("DetectAll did not detect SSN")
	}
	if _, ok := response.Flags["cc"]; !ok {
		t.Error("DetectAll did not detect credit card")
	}
	if _, ok := response.Flags["email"]; !ok {
		t.Error("DetectAll did not detect email")
	}
}

func TestDetectorInterface(t *testing.T) {
	// Test that all detector types implement the Detector interface
	var _ Detector = SSNDetector{}
	var _ Detector = CreditCardDetector{}
	var _ Detector = EmailDetector{}
}

func TestSSNDetector_Type(t *testing.T) {
	detector := SSNDetector{}
	if detector.Type() != "ssn" {
		t.Errorf("SSNDetector.Type() = %q, want %q", detector.Type(), "ssn")
	}
}

func TestCreditCardDetector_Type(t *testing.T) {
	detector := CreditCardDetector{}
	if detector.Type() != "cc" {
		t.Errorf("CreditCardDetector.Type() = %q, want %q", detector.Type(), "cc")
	}
}

func TestEmailDetector_Type(t *testing.T) {
	detector := EmailDetector{}
	if detector.Type() != "email" {
		t.Errorf("EmailDetector.Type() = %q, want %q", detector.Type(), "email")
	}
}

func TestDetectors_DetectMethod(t *testing.T) {
	tests := []struct {
		name     string
		detector Detector
		content  string
		wantHit  bool
	}{
		{
			name:     "SSNDetector detects SSN",
			detector: SSNDetector{},
			content:  "SSN: 123-45-6789",
			wantHit:  true,
		},
		{
			name:     "CreditCardDetector detects card",
			detector: CreditCardDetector{},
			content:  "Card: 4532015112830366",
			wantHit:  true,
		},
		{
			name:     "EmailDetector detects email",
			detector: EmailDetector{},
			content:  "Email: user@example.com",
			wantHit:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, texts := tt.detector.Detect(tt.content)
			hasHit := len(offsets) > 0 && len(texts) > 0

			if hasHit != tt.wantHit {
				t.Errorf("Detector.Detect() detected=%v, want=%v", hasHit, tt.wantHit)
			}
		})
	}
}

// MockDetector is a mock implementation of the Detector interface for testing
type MockDetector struct {
	typeID string
}

func (m *MockDetector) Detect(content string) ([]string, []string) {
	return []string{"0-5"}, []string{"mock"}
}

func (m *MockDetector) Type() string {
	return m.typeID
}

func TestDetectorRegistry_CustomDetector(t *testing.T) {
	registry := NewDetectorRegistry()

	// Add a custom detector
	mockDetector := &MockDetector{typeID: "custom"}
	registry.AddDetector(mockDetector)

	response := registry.DetectAll("some content")

	// Verify custom detector was called
	if _, ok := response.Flags["custom"]; !ok {
		t.Error("Custom detector was not executed")
	}
}

func BenchmarkDetectSensitiveData(b *testing.B) {
	content := "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com, more text here"
	for i := 0; i < b.N; i++ {
		DetectSensitiveData(content)
	}
}

func BenchmarkDetectorRegistry_DetectAll(b *testing.B) {
	registry := NewDetectorRegistry()
	content := "SSN: 123-45-6789, Card: 4532015112830366, Email: user@example.com"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry.DetectAll(content)
	}
}
