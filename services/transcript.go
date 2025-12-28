package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type TranscriptService struct {
	rapidAPIKey  string
	rapidAPIHost string
}

type TranscriptResponse struct {
	TranscriptionAsText string `json:"transcriptionAsText"`
}

func NewTranscriptService(rapidAPIKey string) *TranscriptService {
	return &TranscriptService{
		rapidAPIKey:  rapidAPIKey,
		rapidAPIHost: "youtube-transcriptor.p.rapidapi.com",
	}
}

// GetVideoTranscript fetches transcript using RapidAPI YouTube Transcriptor
func (s *TranscriptService) GetVideoTranscript(ctx context.Context, videoID string) (string, error) {
	url := fmt.Sprintf("https://%s/transcript?video_id=%s&lang=en", s.rapidAPIHost, videoID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add required headers for RapidAPI
	req.Header.Add("x-rapidapi-host", s.rapidAPIHost)
	req.Header.Add("x-rapidapi-key", s.rapidAPIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch transcript: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("transcript API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var transcriptResp TranscriptResponse
	if err := json.Unmarshal(body, &transcriptResp); err != nil {
		return "", fmt.Errorf("failed to parse transcript response: %w", err)
	}

	if transcriptResp.TranscriptionAsText == "" {
		return "", fmt.Errorf("empty transcript received")
	}

	// Clean up the transcript text
	transcript := cleanTranscript(transcriptResp.TranscriptionAsText)

	return transcript, nil
}

// cleanTranscript removes extra whitespace and formatting artifacts
func cleanTranscript(text string) string {
	// Remove multiple spaces
	text = strings.Join(strings.Fields(text), " ")

	// Trim whitespace
	text = strings.TrimSpace(text)

	return text
}
