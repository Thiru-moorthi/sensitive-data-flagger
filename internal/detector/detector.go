package detector

import "sensitive-data-flagger/internal/models"

// Detector is an interface that all sensitive data detectors must implement
type Detector interface {
	// Detect finds instances of sensitive data in the content
	// Returns offsets (in "start-end" format) and matched text
	Detect(content string) ([]string, []string)

	// Type returns the identifier for this detector type (e.g., "ssn", "cc", "email")
	Type() string
}

// SSNDetector implements the Detector interface for Social Security Numbers
type SSNDetector struct{}

func (d SSNDetector) Detect(content string) ([]string, []string) {
	return DetectSSN(content)
}

func (d SSNDetector) Type() string {
	return "ssn"
}

// CreditCardDetector implements the Detector interface for credit cards
type CreditCardDetector struct{}

func (d CreditCardDetector) Detect(content string) ([]string, []string) {
	return DetectCreditCard(content)
}

func (d CreditCardDetector) Type() string {
	return "cc"
}

// EmailDetector implements the Detector interface for email addresses
type EmailDetector struct{}

func (d EmailDetector) Detect(content string) ([]string, []string) {
	return DetectEmail(content)
}

func (d EmailDetector) Type() string {
	return "email"
}

// DetectorRegistry manages all registered detectors
type DetectorRegistry struct {
	detectors []Detector
}

// NewDetectorRegistry creates a new registry with all default detectors
func NewDetectorRegistry() *DetectorRegistry {
	return &DetectorRegistry{
		detectors: []Detector{
			SSNDetector{},
			CreditCardDetector{},
			EmailDetector{},
		},
	}
}

// AddDetector registers a new detector
func (r *DetectorRegistry) AddDetector(detector Detector) {
	r.detectors = append(r.detectors, detector)
}

// DetectAll runs all registered detectors on the content
func (r *DetectorRegistry) DetectAll(content string) *models.FlagDataResponse {
	response := models.NewFlagDataResponse()

	for _, detector := range r.detectors {
		offsets, texts := detector.Detect(content)
		response.AddMatch(detector.Type(), offsets, texts)
	}

	return response
}

// DetectSensitiveData scans the given content for all types of sensitive data
// Returns a FlagDataResponse with all detected sensitive information
func DetectSensitiveData(content string) *models.FlagDataResponse {
	registry := NewDetectorRegistry()
	return registry.DetectAll(content)
}
