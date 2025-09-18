package kieai

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Custom error types for better error handling

// APIError represents an API-specific error
type APIError struct {
	StatusCode int    `json:"status_code"`
	ErrorType  string `json:"error"`
	Message    string `json:"message"`
	Code       int    `json:"code"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("API error %d: %s - %s", e.StatusCode, e.ErrorType, e.Message)
	}
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.ErrorType)
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// RateLimitError represents a rate limit error
type RateLimitError struct {
	RetryAfter int `json:"retry_after"`
	Limit      int `json:"limit"`
	Remaining  int `json:"remaining"`
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded: %d requests remaining, retry after %d seconds", e.Remaining, e.RetryAfter)
}

// Validation functions

// ValidateAPIKey validates the API key format
func ValidateAPIKey(apiKey string) error {
	if apiKey == "" {
		return &ValidationError{Field: "api_key", Message: "API key is required"}
	}
	if len(apiKey) < 10 {
		return &ValidationError{Field: "api_key", Message: "API key appears to be too short"}
	}
	return nil
}

// ValidatePrompt validates a prompt for generation requests
func ValidatePrompt(prompt string) error {
	if strings.TrimSpace(prompt) == "" {
		return &ValidationError{Field: "prompt", Message: "Prompt cannot be empty"}
	}
	if len(prompt) > 10000 {
		return &ValidationError{Field: "prompt", Message: "Prompt is too long (max 10000 characters)"}
	}
	return nil
}

// ValidateDuration validates duration parameters
func ValidateDuration(duration int) error {
	if duration < 1 {
		return &ValidationError{Field: "duration", Message: "Duration must be at least 1 second"}
	}
	if duration > 300 {
		return &ValidationError{Field: "duration", Message: "Duration cannot exceed 300 seconds"}
	}
	return nil
}

// ValidateImageDimensions validates image width and height
func ValidateImageDimensions(width, height int) error {
	if width < 64 || width > 4096 {
		return &ValidationError{Field: "width", Message: "Width must be between 64 and 4096 pixels"}
	}
	if height < 64 || height > 4096 {
		return &ValidationError{Field: "height", Message: "Height must be between 64 and 4096 pixels"}
	}
	return nil
}

// ValidateResolution validates video resolution
func ValidateResolution(resolution VideoResolution) error {
	validResolutions := []VideoResolution{Resolution720P, Resolution1080P, Resolution1440P, Resolution4K, Resolution8K}
	for _, valid := range validResolutions {
		if resolution == valid {
			return nil
		}
	}
	return &ValidationError{Field: "resolution", Message: fmt.Sprintf("Invalid resolution. Must be one of: %v", validResolutions)}
}

// ValidateQuality validates quality parameters
func ValidateQuality(quality VideoQuality) error {
	validQualities := []VideoQuality{QualityFast, QualityStandard, QualityHD, QualityQuality, QualityUltra}
	for _, valid := range validQualities {
		if quality == valid {
			return nil
		}
	}
	return &ValidationError{Field: "quality", Message: fmt.Sprintf("Invalid quality. Must be one of: %v", validQualities)}
}

// ValidateFormat validates file format parameters
func ValidateFormat(format ImageFormat) error {
	validFormats := []ImageFormat{FormatPNG, FormatJPG, FormatJPEG, FormatWEBP, FormatGIF, FormatBMP, FormatTIFF}
	for _, valid := range validFormats {
		if format == valid {
			return nil
		}
	}
	return &ValidationError{Field: "format", Message: fmt.Sprintf("Invalid format. Must be one of: %v", validFormats)}
}

// ValidateStrength validates strength parameters (0.0 to 1.0)
func ValidateStrength(strength float64) error {
	if strength < 0.0 || strength > 1.0 {
		return &ValidationError{Field: "strength", Message: "Strength must be between 0.0 and 1.0"}
	}
	return nil
}

// Enhanced error handling in client methods

// parseResponseWithErrorHandling parses response with enhanced error handling
func (c *Client) parseResponseWithErrorHandling(resp *http.Response, target interface{}) error {
	defer resp.Body.Close()

	// Handle rate limiting
	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := 60 // default
		if retryAfterStr := resp.Header.Get("Retry-After"); retryAfterStr != "" {
			if retryAfterInt, err := fmt.Sscanf(retryAfterStr, "%d", &retryAfter); err == nil && retryAfterInt == 1 {
				// parsed successfully
			}
		}

		limitStr := resp.Header.Get("X-RateLimit-Limit")
		remainingStr := resp.Header.Get("X-RateLimit-Remaining")

		limit := 0
		remaining := 0
		fmt.Sscanf(limitStr, "%d", &limit)
		fmt.Sscanf(remainingStr, "%d", &remaining)

		return &RateLimitError{
			RetryAfter: retryAfter,
			Limit:      limit,
			Remaining:  remaining,
		}
	}

	// Handle other HTTP errors
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)

		// Try to parse as API error
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err == nil {
			apiErr.StatusCode = resp.StatusCode
			return &apiErr
		}

		// Fallback to generic error
		return fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(body))
	}

	// Parse successful response
	if target == nil {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

// Validation helpers for request structs

// ValidateVeo3GenerateRequest validates Veo3 generation request
func ValidateVeo3GenerateRequest(req *Veo3GenerateRequest) error {
	if err := ValidatePrompt(req.Prompt); err != nil {
		return err
	}
	if req.Duration > 0 {
		if err := ValidateDuration(req.Duration); err != nil {
			return err
		}
	}
	if req.Resolution != "" {
		if err := ValidateResolution(req.Resolution); err != nil {
			return err
		}
	}
	if req.Quality != "" {
		if err := ValidateQuality(req.Quality); err != nil {
			return err
		}
	}
	return nil
}

// ValidateSunoGenerateRequest validates Suno generation request
func ValidateSunoGenerateRequest(req *SunoGenerateRequest) error {
	if err := ValidatePrompt(req.Prompt); err != nil {
		return err
	}
	if req.Duration > 0 {
		if err := ValidateDuration(req.Duration); err != nil {
			return err
		}
	}
	return nil
}

// ValidateImageQuality validates image quality parameters
func ValidateImageQuality(quality ImageQuality) error {
	validQualities := []ImageQuality{ImageQualityStandard, ImageQualityHD, ImageQualityUltra, ImageQualityMax}
	for _, valid := range validQualities {
		if quality == valid {
			return nil
		}
	}
	return &ValidationError{Field: "quality", Message: fmt.Sprintf("Invalid image quality. Must be one of: %v", validQualities)}
}

// ValidateImageGenerateRequest validates image generation request
func ValidateImageGenerateRequest(req *ImageGenerateRequest) error {
	if err := ValidatePrompt(req.Prompt); err != nil {
		return err
	}
	if req.Width > 0 && req.Height > 0 {
		if err := ValidateImageDimensions(req.Width, req.Height); err != nil {
			return err
		}
	}
	if req.Quality != "" {
		if err := ValidateImageQuality(req.Quality); err != nil {
			return err
		}
	}
	if req.Format != "" {
		if err := ValidateFormat(req.Format); err != nil {
			return err
		}
	}
	return nil
}

// ValidateFluxKontextRequest validates Flux Kontext request
func ValidateFluxKontextRequest(req *FluxKontextRequest) error {
	if err := ValidateImageGenerateRequest(&req.ImageGenerateRequest); err != nil {
		return err
	}
	if req.Strength > 0 {
		if err := ValidateStrength(req.Strength); err != nil {
			return err
		}
	}
	return nil
}

// ValidateMidjourneyRequest validates Midjourney request
func ValidateMidjourneyRequest(req *MidjourneyRequest) error {
	if err := ValidateImageGenerateRequest(&req.ImageGenerateRequest); err != nil {
		return err
	}
	if req.Chaos < 0 || req.Chaos > 100 {
		return &ValidationError{Field: "chaos", Message: "Chaos must be between 0 and 100"}
	}
	if req.Stylize < 0 || req.Stylize > 1000 {
		return &ValidationError{Field: "stylize", Message: "Stylize must be between 0 and 1000"}
	}
	return nil
}

// ValidateNanoBananaImageSize validates Nano Banana image size
func ValidateNanoBananaImageSize(size NanoBananaImageSize) error {
	validSizes := []NanoBananaImageSize{
		NanoBananaSizeAuto,
		NanoBananaSizeSquare,
		NanoBananaSizePortrait3_4,
		NanoBananaSizePortrait9_16,
		NanoBananaSizeLandscape4_3,
		NanoBananaSizeLandscape16_9,
	}
	for _, valid := range validSizes {
		if size == valid {
			return nil
		}
	}
	return &ValidationError{Field: "image_size", Message: fmt.Sprintf("Invalid image size. Must be one of: %v", validSizes)}
}

// ValidateNanoBananaResolution validates Nano Banana resolution
func ValidateNanoBananaResolution(resolution NanoBananaResolution) error {
	validResolutions := []NanoBananaResolution{NanoBananaResolutionNative, NanoBananaResolutionHD}
	for _, valid := range validResolutions {
		if resolution == valid {
			return nil
		}
	}
	return &ValidationError{Field: "resolution", Message: fmt.Sprintf("Invalid resolution. Must be one of: %v", validResolutions)}
}

// ValidateNanoBananaGenerateRequest validates Nano Banana generation request
func ValidateNanoBananaGenerateRequest(req *NanoBananaGenerateRequest) error {
	if err := ValidatePrompt(req.Prompt); err != nil {
		return err
	}
	if req.ImageSize != "" {
		if err := ValidateNanoBananaImageSize(req.ImageSize); err != nil {
			return err
		}
	}
	if req.Resolution != "" {
		if err := ValidateNanoBananaResolution(req.Resolution); err != nil {
			return err
		}
	}
	if req.OutputFormat != "" {
		if err := ValidateFormat(req.OutputFormat); err != nil {
			return err
		}
	}
	return nil
}

// ValidateNanoBananaEditRequest validates Nano Banana edit request
func ValidateNanoBananaEditRequest(req *NanoBananaEditRequest) error {
	if err := ValidatePrompt(req.Prompt); err != nil {
		return err
	}
	if len(req.ImageURLs) == 0 {
		return &ValidationError{Field: "image_urls", Message: "At least one image URL is required"}
	}
	if len(req.ImageURLs) > 5 {
		return &ValidationError{Field: "image_urls", Message: "Maximum 5 images allowed"}
	}
	if req.ImageSize != "" {
		if err := ValidateNanoBananaImageSize(req.ImageSize); err != nil {
			return err
		}
	}
	if req.OutputFormat != "" {
		if err := ValidateFormat(req.OutputFormat); err != nil {
			return err
		}
	}
	return nil
}

// ValidateNanoBananaUpscaleRequest validates Nano Banana upscale request
func ValidateNanoBananaUpscaleRequest(req *NanoBananaUpscaleRequest) error {
	if req.Image == "" {
		return &ValidationError{Field: "image", Message: "Image is required"}
	}
	if req.Scale < 1 || req.Scale > 8 {
		return &ValidationError{Field: "scale", Message: "Scale must be between 1 and 8"}
	}
	return nil
}

// Utility functions for error checking

// IsAPIError checks if an error is an API error
func IsAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr)
}

// IsValidationError checks if an error is a validation error
func IsValidationError(err error) bool {
	var valErr *ValidationError
	return errors.As(err, &valErr)
}

// IsRateLimitError checks if an error is a rate limit error
func IsRateLimitError(err error) bool {
	var rateErr *RateLimitError
	return errors.As(err, &rateErr)
}

// GetAPIError extracts API error details
func GetAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// GetValidationError extracts validation error details
func GetValidationError(err error) (*ValidationError, bool) {
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		return valErr, true
	}
	return nil, false
}

// GetRateLimitError extracts rate limit error details
func GetRateLimitError(err error) (*RateLimitError, bool) {
	var rateErr *RateLimitError
	if errors.As(err, &rateErr) {
		return rateErr, true
	}
	return nil, false
}
