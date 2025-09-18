package kieai

import (
	"fmt"
	"io"
)

// Image Generation API Methods

// Generate4OImage generates an image using 4O Image API
func (c *Client) Generate4OImage(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/4o/image/generate", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// Get4OImageDetails retrieves detailed information about a 4O image
func (c *Client) Get4OImageDetails(imageID string) (*ImageDetails, error) {
	endpoint := fmt.Sprintf("/v1/4o/image/%s", imageID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details ImageDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// Edit4OImage edits an existing image using 4O Image API
type ImageEditRequest struct {
	ImageID     string  `json:"image_id"`
	Prompt      string  `json:"prompt"`
	Mask        string  `json:"mask,omitempty"`     // Base64 encoded mask
	Strength    float64 `json:"strength,omitempty"` // 0.0 to 1.0
	Style       string  `json:"style,omitempty"`
	CallbackURL string  `json:"callback_url,omitempty"`
}

func (c *Client) Edit4OImage(req *ImageEditRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/4o/image/edit", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// Flux Kontext API Methods

// GenerateFluxKontextImage generates an image using Flux Kontext API
func (c *Client) GenerateFluxKontextImage(req *FluxKontextRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/flux/kontext/generate", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// GetFluxKontextImageDetails retrieves detailed information about a Flux Kontext image
func (c *Client) GetFluxKontextImageDetails(imageID string) (*ImageDetails, error) {
	endpoint := fmt.Sprintf("/v1/flux/kontext/image/%s", imageID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details ImageDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// UpscaleFluxKontextImage upscales a Flux Kontext image
type ImageUpscaleRequest struct {
	ImageID     string `json:"image_id"`
	Scale       int    `json:"scale,omitempty"`   // 2x, 4x, 8x
	Quality     string `json:"quality,omitempty"` // "standard", "high"
	CallbackURL string `json:"callback_url,omitempty"`
}

func (c *Client) UpscaleFluxKontextImage(req *ImageUpscaleRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/flux/kontext/upscale", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// Midjourney API Methods

// GenerateMidjourneyImage generates an image using Midjourney API
func (c *Client) GenerateMidjourneyImage(req *MidjourneyRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/midjourney/generate", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// GetMidjourneyImageDetails retrieves detailed information about a Midjourney image
func (c *Client) GetMidjourneyImageDetails(imageID string) (*ImageDetails, error) {
	endpoint := fmt.Sprintf("/v1/midjourney/image/%s", imageID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details ImageDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// UpscaleMidjourneyImage upscales a Midjourney image
func (c *Client) UpscaleMidjourneyImage(req *ImageUpscaleRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/midjourney/upscale", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// CreateMidjourneyVariations creates variations of a Midjourney image
type MidjourneyVariationsRequest struct {
	ImageID     string `json:"image_id"`
	Variations  int    `json:"variations,omitempty"` // Number of variations (1-4)
	Style       string `json:"style,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
}

func (c *Client) CreateMidjourneyVariations(req *MidjourneyVariationsRequest) (*ImageGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/midjourney/variations", req)
	if err != nil {
		return nil, err
	}

	var imageResp ImageGenerateResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// Common Image API Methods

// ListImages lists all images for the account across all providers
func (c *Client) ListImages(provider string, limit, offset int) ([]ImageDetails, error) {
	endpoint := fmt.Sprintf("/v1/images?provider=%s&limit=%d&offset=%d", provider, limit, offset)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var images struct {
		Images []ImageDetails `json:"images"`
		Total  int            `json:"total"`
	}

	if err := c.parseResponse(resp, &images); err != nil {
		return nil, err
	}

	return images.Images, nil
}

// DownloadImage downloads an image
func (c *Client) DownloadImage(imageID string) ([]byte, error) {
	endpoint := fmt.Sprintf("/v1/images/%s/download", imageID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to download image: status %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// CancelImageGeneration cancels a pending image generation
func (c *Client) CancelImageGeneration(imageID string) error {
	endpoint := fmt.Sprintf("/v1/images/%s/cancel", imageID)
	resp, err := c.doPostRequest(endpoint, nil)
	if err != nil {
		return err
	}

	return c.parseResponse(resp, nil)
}

// Nano Banana API Methods

// GenerateNanoBananaImage generates an image using Nano Banana API
func (c *Client) GenerateNanoBananaImage(req *NanoBananaGenerateRequest) (*NanoBananaResponse, error) {
	resp, err := c.doPostRequest("/v1/nano-banana/generate", req)
	if err != nil {
		return nil, err
	}

	var imageResp NanoBananaResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// EditNanoBananaImage edits images using Nano Banana API
func (c *Client) EditNanoBananaImage(req *NanoBananaEditRequest) (*NanoBananaResponse, error) {
	resp, err := c.doPostRequest("/v1/nano-banana/edit", req)
	if err != nil {
		return nil, err
	}

	var imageResp NanoBananaResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// UpscaleNanoBananaImage upscales an image using Nano Banana API
func (c *Client) UpscaleNanoBananaImage(req *NanoBananaUpscaleRequest) (*NanoBananaResponse, error) {
	resp, err := c.doPostRequest("/v1/nano-banana/upscale", req)
	if err != nil {
		return nil, err
	}

	var imageResp NanoBananaResponse
	if err := c.parseResponse(resp, &imageResp); err != nil {
		return nil, err
	}

	return &imageResp, nil
}

// GetNanoBananaImageDetails retrieves detailed information about a Nano Banana image
func (c *Client) GetNanoBananaImageDetails(imageID string) (*ImageDetails, error) {
	endpoint := fmt.Sprintf("/v1/nano-banana/image/%s", imageID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details ImageDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}
