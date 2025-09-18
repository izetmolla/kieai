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

// Common API Methods

// GetAccountInfo retrieves account information
func (c *Client) GetAccountInfo() (*AccountInfo, error) {
	resp, err := c.doGetRequest("/v1/account")
	if err != nil {
		return nil, err
	}

	var account AccountInfo
	if err := c.parseResponse(resp, &account); err != nil {
		return nil, err
	}

	return &account, nil
}

// GetSystemInfo retrieves system information
func (c *Client) GetSystemInfo() (*SystemInfo, error) {
	resp, err := c.doGetRequest("/v1/system")
	if err != nil {
		return nil, err
	}

	var system SystemInfo
	if err := c.parseResponse(resp, &system); err != nil {
		return nil, err
	}

	return &system, nil
}

// GetCredits retrieves current credit balance
func (c *Client) GetCredits() (int, error) {
	resp, err := c.doGetRequest("/v1/credits")
	if err != nil {
		return 0, err
	}

	var credits struct {
		Credits int `json:"credits"`
	}

	if err := c.parseResponse(resp, &credits); err != nil {
		return 0, err
	}

	return credits.Credits, nil
}

// GetUsageStats retrieves usage statistics
type UsageStats struct {
	TotalRequests      int    `json:"total_requests"`
	SuccessfulRequests int    `json:"successful_requests"`
	FailedRequests     int    `json:"failed_requests"`
	CreditsUsed        int    `json:"credits_used"`
	CreditsRemaining   int    `json:"credits_remaining"`
	Period             string `json:"period"`
}

func (c *Client) GetUsageStats(period string) (*UsageStats, error) {
	endpoint := fmt.Sprintf("/v1/usage?period=%s", period)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var stats UsageStats
	if err := c.parseResponse(resp, &stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

// File Upload API Methods

// UploadFileFromPath uploads a file from a local path
func (c *Client) UploadFileFromPath(filePath string) (*FileUploadResponse, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	return c.UploadFileFromReader(file, filepath.Base(filePath))
}

// UploadFileFromReader uploads a file from an io.Reader
func (c *Client) UploadFileFromReader(reader io.Reader, filename string) (*FileUploadResponse, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = io.Copy(part, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to copy file: %w", err)
	}

	writer.Close()

	req, err := http.NewRequest("POST", c.BaseURL+"/v1/upload", &buf)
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

// UploadFileFromBytes uploads a file from byte data
func (c *Client) UploadFileFromBytes(data []byte, filename string) (*FileUploadResponse, error) {
	reader := bytes.NewReader(data)
	return c.UploadFileFromReader(reader, filename)
}

// GetFileInfo retrieves information about an uploaded file
func (c *Client) GetFileInfo(fileID string) (*FileUploadResponse, error) {
	endpoint := fmt.Sprintf("/v1/files/%s", fileID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var fileInfo FileUploadResponse
	if err := c.parseResponse(resp, &fileInfo); err != nil {
		return nil, err
	}

	return &fileInfo, nil
}

// ListFiles lists all uploaded files
func (c *Client) ListFiles(limit, offset int) ([]FileUploadResponse, error) {
	endpoint := fmt.Sprintf("/v1/files?limit=%d&offset=%d", limit, offset)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var files struct {
		Files []FileUploadResponse `json:"files"`
		Total int                  `json:"total"`
	}

	if err := c.parseResponse(resp, &files); err != nil {
		return nil, err
	}

	return files.Files, nil
}

// DeleteFile deletes an uploaded file
func (c *Client) DeleteFile(fileID string) error {
	endpoint := fmt.Sprintf("/v1/files/%s", fileID)
	resp, err := c.doPostRequest(endpoint, map[string]string{"action": "delete"})
	if err != nil {
		return err
	}

	return c.parseResponse(resp, nil)
}

// DownloadFile downloads an uploaded file
func (c *Client) DownloadFile(fileID string) ([]byte, error) {
	endpoint := fmt.Sprintf("/v1/files/%s/download", fileID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to download file: status %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// Health Check Methods

// HealthCheck performs a health check on the API
func (c *Client) HealthCheck() error {
	resp, err := c.doGetRequest("/v1/health")
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: status %d", resp.StatusCode)
	}

	return c.parseResponse(resp, nil)
}

// Ping performs a simple ping to test connectivity
func (c *Client) Ping() error {
	resp, err := c.doGetRequest("/v1/ping")
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ping failed: status %d", resp.StatusCode)
	}

	return c.parseResponse(resp, nil)
}
