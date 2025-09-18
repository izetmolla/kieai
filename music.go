package kieai

import (
	"fmt"
	"io"
)

// Suno API Methods

// GenerateSunoMusic generates music using Suno API
func (c *Client) GenerateSunoMusic(req *SunoGenerateRequest) (*SunoGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/suno/generate", req)
	if err != nil {
		return nil, err
	}

	var musicResp SunoGenerateResponse
	if err := c.parseResponse(resp, &musicResp); err != nil {
		return nil, err
	}

	return &musicResp, nil
}

// GetSunoMusicDetails retrieves detailed information about a Suno music track
func (c *Client) GetSunoMusicDetails(musicID string) (*SunoMusicDetails, error) {
	endpoint := fmt.Sprintf("/v1/suno/music/%s", musicID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var details SunoMusicDetails
	if err := c.parseResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// ListSunoMusicTracks lists all Suno music tracks for the account
func (c *Client) ListSunoMusicTracks(limit, offset int) ([]SunoMusicDetails, error) {
	endpoint := fmt.Sprintf("/v1/suno/music?limit=%d&offset=%d", limit, offset)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var tracks struct {
		Tracks []SunoMusicDetails `json:"tracks"`
		Total  int                `json:"total"`
	}

	if err := c.parseResponse(resp, &tracks); err != nil {
		return nil, err
	}

	return tracks.Tracks, nil
}

// ExtendSunoMusic extends an existing Suno music track
type SunoExtendRequest struct {
	MusicID     string `json:"music_id"`
	Duration    int    `json:"duration"` // Additional duration in seconds
	Style       string `json:"style,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
}

func (c *Client) ExtendSunoMusic(req *SunoExtendRequest) (*SunoGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/suno/extend", req)
	if err != nil {
		return nil, err
	}

	var musicResp SunoGenerateResponse
	if err := c.parseResponse(resp, &musicResp); err != nil {
		return nil, err
	}

	return &musicResp, nil
}

// RemixSunoMusic creates a remix of an existing Suno music track
type SunoRemixRequest struct {
	MusicID     string `json:"music_id"`
	Prompt      string `json:"prompt"`
	Style       string `json:"style,omitempty"`
	Mood        string `json:"mood,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
}

func (c *Client) RemixSunoMusic(req *SunoRemixRequest) (*SunoGenerateResponse, error) {
	resp, err := c.doPostRequest("/v1/suno/remix", req)
	if err != nil {
		return nil, err
	}

	var musicResp SunoGenerateResponse
	if err := c.parseResponse(resp, &musicResp); err != nil {
		return nil, err
	}

	return &musicResp, nil
}

// CancelSunoMusic cancels a pending Suno music generation
func (c *Client) CancelSunoMusic(musicID string) error {
	endpoint := fmt.Sprintf("/v1/suno/music/%s/cancel", musicID)
	resp, err := c.doPostRequest(endpoint, nil)
	if err != nil {
		return err
	}

	return c.parseResponse(resp, nil)
}

// DownloadSunoMusic downloads a Suno music track
func (c *Client) DownloadSunoMusic(musicID string) ([]byte, error) {
	endpoint := fmt.Sprintf("/v1/suno/music/%s/download", musicID)
	resp, err := c.doGetRequest(endpoint)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to download music: status %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
