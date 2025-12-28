package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type YouTubeService struct {
	apiKey             string
	transcriptService  *TranscriptService
}

type VideoInfo struct {
	VideoID  string
	Title    string
	ViewCount int64
}

type ChannelInfo struct {
	ChannelID   string
	ChannelName string
}

func NewYouTubeService(apiKey string, transcriptService *TranscriptService) *YouTubeService {
	return &YouTubeService{
		apiKey:            apiKey,
		transcriptService: transcriptService,
	}
}

// GetChannelInfo fetches channel information using channel ID
func (s *YouTubeService) GetChannelInfo(ctx context.Context, channelID string) (*ChannelInfo, error) {
	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/channels?part=snippet&id=%s&key=%s",
		channelID, s.apiKey,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch channel info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title string `json:"title"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("channel not found")
	}

	return &ChannelInfo{
		ChannelID:   result.Items[0].ID,
		ChannelName: result.Items[0].Snippet.Title,
	}, nil
}

// GetTopVideos fetches the top N most popular videos from a channel
func (s *YouTubeService) GetTopVideos(ctx context.Context, channelID string, maxResults int) ([]VideoInfo, error) {
	// First, get the uploads playlist ID
	channelURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/channels?part=contentDetails&id=%s&key=%s",
		channelID, s.apiKey,
	)

	resp, err := http.Get(channelURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch channel details: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var channelResult struct {
		Items []struct {
			ContentDetails struct {
				RelatedPlaylists struct {
					Uploads string `json:"uploads"`
				} `json:"relatedPlaylists"`
			} `json:"contentDetails"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &channelResult); err != nil {
		return nil, fmt.Errorf("failed to parse channel response: %w", err)
	}

	if len(channelResult.Items) == 0 {
		return nil, fmt.Errorf("channel not found")
	}

	uploadsPlaylistID := channelResult.Items[0].ContentDetails.RelatedPlaylists.Uploads

	// Fetch videos from the uploads playlist
	playlistURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/playlistItems?part=snippet&playlistId=%s&maxResults=50&key=%s",
		uploadsPlaylistID, s.apiKey,
	)

	resp, err = http.Get(playlistURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlist items: %w", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read playlist response: %w", err)
	}

	var playlistResult struct {
		Items []struct {
			Snippet struct {
				ResourceID struct {
					VideoID string `json:"videoId"`
				} `json:"resourceId"`
				Title string `json:"title"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &playlistResult); err != nil {
		return nil, fmt.Errorf("failed to parse playlist response: %w", err)
	}

	// Extract video IDs
	var videoIDs []string
	for _, item := range playlistResult.Items {
		videoIDs = append(videoIDs, item.Snippet.ResourceID.VideoID)
	}

	if len(videoIDs) == 0 {
		return nil, fmt.Errorf("no videos found in channel")
	}

	// Get video statistics to sort by view count
	videoIDsStr := strings.Join(videoIDs, ",")
	videosURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics&id=%s&key=%s",
		videoIDsStr, s.apiKey,
	)

	resp, err = http.Get(videosURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video details: %w", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read videos response: %w", err)
	}

	var videosResult struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title string `json:"title"`
			} `json:"snippet"`
			Statistics struct {
				ViewCount string `json:"viewCount"`
			} `json:"statistics"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &videosResult); err != nil {
		return nil, fmt.Errorf("failed to parse videos response: %w", err)
	}

	// Convert to VideoInfo and sort by view count
	var videos []VideoInfo
	for _, item := range videosResult.Items {
		var viewCount int64
		fmt.Sscanf(item.Statistics.ViewCount, "%d", &viewCount)
		videos = append(videos, VideoInfo{
			VideoID:   item.ID,
			Title:     item.Snippet.Title,
			ViewCount: viewCount,
		})
	}

	// Sort by view count (descending)
	for i := 0; i < len(videos)-1; i++ {
		for j := i + 1; j < len(videos); j++ {
			if videos[j].ViewCount > videos[i].ViewCount {
				videos[i], videos[j] = videos[j], videos[i]
			}
		}
	}

	// Return top N videos
	if len(videos) > maxResults {
		videos = videos[:maxResults]
	}

	return videos, nil
}

// GetVideoTranscript fetches the transcript/captions for a video
func (s *YouTubeService) GetVideoTranscript(ctx context.Context, videoID string) (string, error) {
	// First, get available captions
	captionsURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/captions?part=snippet&videoId=%s&key=%s",
		videoID, s.apiKey,
	)

	resp, err := http.Get(captionsURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch captions list: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read captions response: %w", err)
	}

	var captionsResult struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Language string `json:"language"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &captionsResult); err != nil {
		return "", fmt.Errorf("failed to parse captions response: %w", err)
	}

	if len(captionsResult.Items) == 0 {
		return "", fmt.Errorf("no captions available for this video")
	}

	// For now, we'll return a note that transcript fetching requires additional setup
	// The YouTube Data API v3 requires OAuth 2.0 for caption downloads
	// An alternative approach would be to use youtube-transcript-api or similar
	return fmt.Sprintf("Video ID: %s (Captions available but require OAuth 2.0 for download)", videoID), nil
}

// GetVideoTranscriptAlternative uses the public transcript endpoint (if available)
func (s *YouTubeService) GetVideoTranscriptAlternative(ctx context.Context, videoID string) (string, error) {
	// Try to fetch from the public timedtext endpoint
	transcriptURL := fmt.Sprintf(
		"https://www.youtube.com/api/timedtext?v=%s&lang=en",
		videoID,
	)

	resp, err := http.Get(transcriptURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch transcript: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// If transcript is not available, return video description instead
		return s.getVideoDescription(ctx, videoID)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read transcript: %w", err)
	}

	// Parse the XML response to extract text
	transcript := string(body)

	// Remove XML tags (simple approach)
	transcript = strings.ReplaceAll(transcript, "<text", "\n<text")
	lines := strings.Split(transcript, "\n")
	var textLines []string
	for _, line := range lines {
		if strings.Contains(line, "<text") {
			start := strings.Index(line, ">")
			end := strings.Index(line, "</text>")
			if start != -1 && end != -1 && end > start {
				text := line[start+1 : end]
				// Decode HTML entities
				text = decodeHTMLEntities(text)
				textLines = append(textLines, text)
			}
		}
	}

	if len(textLines) == 0 {
		return s.getVideoDescription(ctx, videoID)
	}

	return strings.Join(textLines, " "), nil
}

// GetVideoTranscriptWithFallback tries multiple methods to get transcript
// Priority: 1. RapidAPI, 2. Public timedtext, 3. Video description
func (s *YouTubeService) GetVideoTranscriptWithFallback(ctx context.Context, videoID string) (string, error) {
	// First, try the RapidAPI transcript service if available
	if s.transcriptService != nil {
		transcript, err := s.transcriptService.GetVideoTranscript(ctx, videoID)
		if err == nil && transcript != "" {
			return transcript, nil
		}
		// Log the error but continue to fallback
		fmt.Printf("RapidAPI transcript failed for video %s: %v, trying fallback\n", videoID, err)
	}

	// Fallback 1: Try public timedtext endpoint
	transcript, err := s.GetVideoTranscriptAlternative(ctx, videoID)
	if err == nil && transcript != "" {
		return transcript, nil
	}

	// Fallback 2: Return video description
	return s.getVideoDescription(ctx, videoID)
}

// getVideoDescription fetches video description as fallback
func (s *YouTubeService) getVideoDescription(ctx context.Context, videoID string) (string, error) {
	videoURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/videos?part=snippet&id=%s&key=%s",
		videoID, s.apiKey,
	)

	resp, err := http.Get(videoURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch video details: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read video response: %w", err)
	}

	var result struct {
		Items []struct {
			Snippet struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse video response: %w", err)
	}

	if len(result.Items) == 0 {
		return "", fmt.Errorf("video not found")
	}

	return fmt.Sprintf("Title: %s\n\nDescription: %s",
		result.Items[0].Snippet.Title,
		result.Items[0].Snippet.Description), nil
}

func decodeHTMLEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")

	// Decode URL encoded characters
	decoded, err := url.QueryUnescape(s)
	if err == nil {
		return decoded
	}
	return s
}
