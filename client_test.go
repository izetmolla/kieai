package kieai

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient("test-api-key")
	if client == nil {
		t.Fatal("NewClient returned nil")
	}
	if client.APIKey != "test-api-key" {
		t.Errorf("Expected API key 'test-api-key', got '%s'", client.APIKey)
	}
	if client.BaseURL != "https://api.kie.ai" {
		t.Errorf("Expected base URL 'https://api.kie.ai', got '%s'", client.BaseURL)
	}
}

func TestNewClientWithBaseURL(t *testing.T) {
	customURL := "https://custom.kie.ai"
	client := NewClientWithBaseURL("test-api-key", customURL)
	if client == nil {
		t.Fatal("NewClientWithBaseURL returned nil")
	}
	if client.BaseURL != customURL {
		t.Errorf("Expected base URL '%s', got '%s'", customURL, client.BaseURL)
	}
}

func TestValidateAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		wantErr bool
	}{
		{"valid key", "valid-api-key-12345", false},
		{"empty key", "", true},
		{"short key", "short", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAPIKey(tt.apiKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAPIKey() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePrompt(t *testing.T) {
	tests := []struct {
		name    string
		prompt  string
		wantErr bool
	}{
		{"valid prompt", "A beautiful sunset", false},
		{"empty prompt", "", true},
		{"whitespace only", "   ", true},
		{"too long", string(make([]byte, 10001)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePrompt(tt.prompt)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePrompt() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration int
		wantErr  bool
	}{
		{"valid duration", 30, false},
		{"minimum duration", 1, false},
		{"maximum duration", 300, false},
		{"zero duration", 0, true},
		{"negative duration", -1, true},
		{"too long duration", 301, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDuration(tt.duration)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDuration() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateResolution(t *testing.T) {
	tests := []struct {
		name       string
		resolution VideoResolution
		wantErr    bool
	}{
		{"720p", Resolution720P, false},
		{"1080p", Resolution1080P, false},
		{"1440p", Resolution1440P, false},
		{"4k", Resolution4K, false},
		{"8k", Resolution8K, false},
		{"invalid", VideoResolution("480p"), true},
		{"empty", VideoResolution(""), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateResolution(tt.resolution)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateResolution() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateStrength(t *testing.T) {
	tests := []struct {
		name     string
		strength float64
		wantErr  bool
	}{
		{"valid strength", 0.5, false},
		{"minimum strength", 0.0, false},
		{"maximum strength", 1.0, false},
		{"negative strength", -0.1, true},
		{"too high strength", 1.1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStrength(tt.strength)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateStrength() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestErrorTypes(t *testing.T) {
	// Test APIError
	apiErr := &APIError{
		StatusCode: 400,
		ErrorType:  "bad_request",
		Message:    "Invalid request",
	}
	if apiErr.Error() == "" {
		t.Error("APIError.Error() returned empty string")
	}

	// Test ValidationError
	valErr := &ValidationError{
		Field:   "prompt",
		Message: "Cannot be empty",
	}
	if valErr.Error() == "" {
		t.Error("ValidationError.Error() returned empty string")
	}

	// Test RateLimitError
	rateErr := &RateLimitError{
		RetryAfter: 60,
		Limit:      100,
		Remaining:  0,
	}
	if rateErr.Error() == "" {
		t.Error("RateLimitError.Error() returned empty string")
	}
}

func TestErrorChecking(t *testing.T) {
	apiErr := &APIError{StatusCode: 400}
	valErr := &ValidationError{Field: "test"}
	rateErr := &RateLimitError{RetryAfter: 60}

	if !IsAPIError(apiErr) {
		t.Error("IsAPIError should return true for APIError")
	}
	if IsAPIError(valErr) {
		t.Error("IsAPIError should return false for ValidationError")
	}

	if !IsValidationError(valErr) {
		t.Error("IsValidationError should return true for ValidationError")
	}
	if IsValidationError(apiErr) {
		t.Error("IsValidationError should return false for APIError")
	}

	if !IsRateLimitError(rateErr) {
		t.Error("IsRateLimitError should return true for RateLimitError")
	}
	if IsRateLimitError(apiErr) {
		t.Error("IsRateLimitError should return false for APIError")
	}
}
