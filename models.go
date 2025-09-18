package kieai

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// Common API Models

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// AccountInfo represents account information
type AccountInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Credits int    `json:"credits"`
	Plan    string `json:"plan"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// SystemInfo represents system information
type SystemInfo struct {
	Version     string `json:"version"`
	Status      string `json:"status"`
	Maintenance bool   `json:"maintenance"`
	Uptime      string `json:"uptime"`
}

// FileUploadResponse represents file upload response
type FileUploadResponse struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	URL      string `json:"url"`
	Type     string `json:"type"`
}

// Video Generation Models (Veo3 API)

// Veo3GenerateRequest represents a Veo3 video generation request
type Veo3GenerateRequest struct {
	Prompt      string          `json:"prompt"`
	Duration    int             `json:"duration,omitempty"`     // Duration in seconds
	Resolution  VideoResolution `json:"resolution,omitempty"`   // Video resolution
	Style       VideoStyle      `json:"style,omitempty"`        // Video style
	Quality     VideoQuality    `json:"quality,omitempty"`      // Video quality
	CallbackURL string          `json:"callback_url,omitempty"` // Webhook URL for completion
	Seed        int             `json:"seed,omitempty"`         // Random seed for reproducibility
}

// Veo3GenerateResponse represents a Veo3 video generation response
type Veo3GenerateResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	VideoURL      string `json:"video_url,omitempty"`
	ThumbnailURL  string `json:"thumbnail_url,omitempty"`
	Duration      int    `json:"duration"`
	Resolution    string `json:"resolution"`
	Created       string `json:"created"`
	EstimatedTime int    `json:"estimated_time,omitempty"` // Estimated completion time in seconds
}

// Veo3VideoDetails represents detailed video information
type Veo3VideoDetails struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	VideoURL     string `json:"video_url,omitempty"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	Duration     int    `json:"duration"`
	Resolution   string `json:"resolution"`
	Size         int64  `json:"size"`
	Format       string `json:"format"`
	Created      string `json:"created"`
	Completed    string `json:"completed,omitempty"`
	Prompt       string `json:"prompt"`
	Style        string `json:"style"`
	Quality      string `json:"quality"`
}

// Veo3Callback represents webhook callback data
type Veo3Callback struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	VideoURL     string `json:"video_url,omitempty"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	Error        string `json:"error,omitempty"`
	CompletedAt  string `json:"completed_at,omitempty"`
}

// Music Generation Models (Suno API)

// SunoGenerateRequest represents a Suno music generation request
type SunoGenerateRequest struct {
	Prompt      string          `json:"prompt"`
	Duration    int             `json:"duration,omitempty"`     // Duration in seconds
	Style       MusicStyle      `json:"style,omitempty"`        // Music style/genre
	Mood        MusicMood       `json:"mood,omitempty"`         // Music mood
	Instrument  MusicInstrument `json:"instrument,omitempty"`   // Primary instrument
	Language    Language        `json:"language,omitempty"`     // Language for lyrics
	Lyrics      string          `json:"lyrics,omitempty"`       // Custom lyrics
	CallbackURL string          `json:"callback_url,omitempty"` // Webhook URL
	Seed        int             `json:"seed,omitempty"`         // Random seed
}

// SunoGenerateResponse represents a Suno music generation response
type SunoGenerateResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	AudioURL      string `json:"audio_url,omitempty"`
	WaveformURL   string `json:"waveform_url,omitempty"`
	Duration      int    `json:"duration"`
	Style         string `json:"style"`
	Created       string `json:"created"`
	EstimatedTime int    `json:"estimated_time,omitempty"`
}

// SunoMusicDetails represents detailed music information
type SunoMusicDetails struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	AudioURL    string `json:"audio_url,omitempty"`
	WaveformURL string `json:"waveform_url,omitempty"`
	Duration    int    `json:"duration"`
	Size        int64  `json:"size"`
	Format      string `json:"format"`
	Style       string `json:"style"`
	Mood        string `json:"mood"`
	Instrument  string `json:"instrument"`
	Language    string `json:"language"`
	Lyrics      string `json:"lyrics"`
	Created     string `json:"created"`
	Completed   string `json:"completed,omitempty"`
	Prompt      string `json:"prompt"`
}

// Image Generation Models

// ImageGenerateRequest represents a generic image generation request
type ImageGenerateRequest struct {
	Prompt      string       `json:"prompt"`
	Width       int          `json:"width,omitempty"`
	Height      int          `json:"height,omitempty"`
	Style       ImageStyle   `json:"style,omitempty"`
	Quality     ImageQuality `json:"quality,omitempty"`
	Format      ImageFormat  `json:"format,omitempty"`
	Seed        int          `json:"seed,omitempty"`
	CallbackURL string       `json:"callback_url,omitempty"`
}

// ImageGenerateResponse represents a generic image generation response
type ImageGenerateResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	ImageURL      string `json:"image_url,omitempty"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	Format        string `json:"format"`
	Created       string `json:"created"`
	EstimatedTime int    `json:"estimated_time,omitempty"`
}

// ImageDetails represents detailed image information
type ImageDetails struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	ImageURL  string `json:"image_url,omitempty"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Size      int64  `json:"size"`
	Format    string `json:"format"`
	Style     string `json:"style"`
	Quality   string `json:"quality"`
	Created   string `json:"created"`
	Completed string `json:"completed,omitempty"`
	Prompt    string `json:"prompt"`
}

// Flux Kontext specific models
type FluxKontextRequest struct {
	ImageGenerateRequest
	ContextImage string  `json:"context_image,omitempty"` // Base64 encoded image
	Strength     float64 `json:"strength,omitempty"`      // 0.0 to 1.0
}

// Midjourney specific models
type MidjourneyRequest struct {
	ImageGenerateRequest
	Model      MidjourneyModel `json:"model,omitempty"`      // MJ model version
	Upscale    bool            `json:"upscale,omitempty"`    // Enable upscaling
	Variations int             `json:"variations,omitempty"` // Number of variations
	Chaos      int             `json:"chaos,omitempty"`      // Chaos level 0-100
	Stylize    int             `json:"stylize,omitempty"`    // Style level 0-1000
}

// Nano Banana specific models

// NanoBananaGenerateRequest represents a Nano Banana image generation request
type NanoBananaGenerateRequest struct {
	Prompt       string               `json:"prompt"`
	OutputFormat ImageFormat          `json:"output_format,omitempty"` // PNG or JPEG
	ImageSize    NanoBananaImageSize  `json:"image_size,omitempty"`    // Aspect ratio
	Resolution   NanoBananaResolution `json:"resolution,omitempty"`    // Native or HD
	CallbackURL  string               `json:"callback_url,omitempty"`
}

// NanoBananaEditRequest represents a Nano Banana image editing request
type NanoBananaEditRequest struct {
	Prompt       string              `json:"prompt"`
	ImageURLs    []string            `json:"image_urls"`              // Up to 5 images
	OutputFormat ImageFormat         `json:"output_format,omitempty"` // PNG or JPEG
	ImageSize    NanoBananaImageSize `json:"image_size,omitempty"`    // Aspect ratio
	CallbackURL  string              `json:"callback_url,omitempty"`
}

// NanoBananaUpscaleRequest represents a Nano Banana image upscaling request
type NanoBananaUpscaleRequest struct {
	Image       string `json:"image"`                  // Base64 encoded image or file path
	Scale       int    `json:"scale,omitempty"`        // Scale factor (default: 2)
	FaceEnhance bool   `json:"face_enhance,omitempty"` // Enable GFPGAN face enhancement
	CallbackURL string `json:"callback_url,omitempty"`
}

// NanoBananaResponse represents a Nano Banana API response
type NanoBananaResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	ImageURL      string `json:"image_url,omitempty"`
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
	Format        string `json:"format,omitempty"`
	Created       string `json:"created"`
	EstimatedTime int    `json:"estimated_time,omitempty"`
}

// Utility functions

// UploadFile uploads a file and returns the upload response
func (c *Client) UploadFile(filePath string) (*FileUploadResponse, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, fmt.Errorf("failed to copy file: %w", err)
	}

	writer.Close()

	req, err := http.NewRequest("POST", c.BaseURL+"/upload", &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	var uploadResp FileUploadResponse
	if err := c.parseResponse(resp, &uploadResp); err != nil {
		return nil, err
	}

	return &uploadResp, nil
}
