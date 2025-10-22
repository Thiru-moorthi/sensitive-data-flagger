package models

// FlagDataRequest represents the incoming request to flag sensitive data
type FlagDataRequest struct {
	Content string `json:"content"`
}

// SensitiveDataMatch contains the detected instances of a specific data type
type SensitiveDataMatch struct {
	Offsets []string `json:"offsets"`
	Text    []string `json:"text"`
}

// FlagDataResponse represents the response containing all detected sensitive data
type FlagDataResponse struct {
	Flags map[string]SensitiveDataMatch `json:"flags"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// NewFlagDataResponse creates a new response with an initialized flags map
func NewFlagDataResponse() *FlagDataResponse {
	return &FlagDataResponse{
		Flags: make(map[string]SensitiveDataMatch),
	}
}

// AddMatch adds a sensitive data match to the response
func (r *FlagDataResponse) AddMatch(dataType string, offsets []string, text []string) {
	if len(offsets) > 0 && len(text) > 0 {
		r.Flags[dataType] = SensitiveDataMatch{
			Offsets: offsets,
			Text:    text,
		}
	}
}
