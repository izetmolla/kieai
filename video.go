package kieai

import (
	"fmt"
)

// Veo3 API Methods

// GenerateVeo3Video generates a video using Veo3 API
func (c *Client) GenerateVeo3Video(req *Veo3GenerateRequest) (*Veo3GenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/veo3/generate", req)
	if err != nil {
		return nil, err
	}

	var videoResp Veo3GenerateResponse
	if err := c.parseResponse(resp, &videoResp); err != nil {
		return nil, err
	}

	return &videoResp, nil
}

// GetVeo3VideoDetails retrieves detailed information about a Veo3 video
func (c *Client) GetVeo3VideoDetails(videoID string) (*Veo3VideoDetails, error) {
	endpoint := fmt.Sprintf("/v1/veo3/video/%s", videoID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details Veo3VideoDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// GetVeo3Video1080P retrieves the 1080p version of a Veo3 video
func (c *Client) GetVeo3Video1080P(videoID string) (*Veo3VideoDetails, error) {
	endpoint := fmt.Sprintf("/v1/veo3/video/%s/1080p", videoID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details Veo3VideoDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// ListVeo3Videos lists all Veo3 videos for the account
func (c *Client) ListVeo3Videos(limit, offset int) ([]Veo3VideoDetails, error) {
	endpoint := fmt.Sprintf("/v1/veo3/videos?limit=%d&offset=%d", limit, offset)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var videos struct {
		Videos []Veo3VideoDetails `json:"videos"`
		Total  int                `json:"total"`
	}

	if err := c.parseResponse(resp, &videos); err != nil {
		return nil, err
	}

	return videos.Videos, nil
}

// CancelVeo3Video cancels a pending Veo3 video generation
func (c *Client) CancelVeo3Video(videoID string) error {
	endpoint := fmt.Sprintf("/v1/veo3/video/%s/cancel", videoID)
	resp, err := c.doPostRequest(endpoint, nil)
	if err != nil {
		return err
	}

	return c.parseResponse(resp, nil)
}

// Runway API Methods

// GenerateRunwayVideo generates a video using Runway API
func (c *Client) GenerateRunwayVideo(req *Veo3GenerateRequest) (*Veo3GenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/runway/generate", req)
	if err != nil {
		return nil, err
	}

	var videoResp Veo3GenerateResponse
	if err := c.parseResponse(resp, &videoResp); err != nil {
		return nil, err
	}

	return &videoResp, nil
}

// GenerateRunwayAlephVideo generates a video using Runway Aleph API (video-to-video)
type RunwayAlephRequest struct {
	SourceVideo string  `json:"source_video"` // Video ID or URL
	Prompt      string  `json:"prompt"`
	Strength    float64 `json:"strength,omitempty"` // 0.0 to 1.0
	Style       string  `json:"style,omitempty"`
	Duration    int     `json:"duration,omitempty"`
	CallbackURL string  `json:"callback_url,omitempty"`
}

func (c *Client) GenerateRunwayAlephVideo(req *RunwayAlephRequest) (*Veo3GenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/runway/aleph", req)
	if err != nil {
		return nil, err
	}

	var videoResp Veo3GenerateResponse
	if err := c.parseResponse(resp, &videoResp); err != nil {
		return nil, err
	}

	return &videoResp, nil
}

// GetRunwayVideoDetails retrieves detailed information about a Runway video
func (c *Client) GetRunwayVideoDetails(videoID string) (*Veo3VideoDetails, error) {
	endpoint := fmt.Sprintf("/v1/runway/video/%s", videoID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details Veo3VideoDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// Luma API Methods

// GenerateLumaVideo generates a video using Luma API
func (c *Client) GenerateLumaVideo(req *Veo3GenerateRequest) (*Veo3GenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/luma/generate", req)
	if err != nil {
		return nil, err
	}

	var videoResp Veo3GenerateResponse
	if err := c.parseResponse(resp, &videoResp); err != nil {
		return nil, err
	}

	return &videoResp, nil
}

// GetLumaVideoDetails retrieves detailed information about a Luma video
func (c *Client) GetLumaVideoDetails(videoID string) (*Veo3VideoDetails, error) {
	endpoint := fmt.Sprintf("/v1/luma/video/%s", videoID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details Veo3VideoDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}
