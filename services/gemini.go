package services

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiService struct {
	apiKey string
	client *genai.Client
}

func NewGeminiService(apiKey string) (*GeminiService, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiService{
		apiKey: apiKey,
		client: client,
	}, nil
}

func (s *GeminiService) Close() {
	if s.client != nil {
		s.client.Close()
	}
}

// GenerateChannelContext generates a context summary based on video data
func (s *GeminiService) GenerateChannelContext(ctx context.Context, channelName string, videos []VideoData) (string, error) {
	model := s.client.GenerativeModel("gemini-2.5-flash")

	// Configure generation parameters
	model.SetTemperature(0.7)
	model.SetTopP(0.9)
	model.SetMaxOutputTokens(2048)

	// Build the prompt
	prompt := s.buildPrompt(channelName, videos)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content generated")
	}

	// Extract the text from the response
	var result string
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			result += string(text)
		}
	}

	return result, nil
}

type VideoData struct {
	Title     string
	Content   string
	ViewCount int64
}

func (s *GeminiService) buildPrompt(channelName string, videos []VideoData) string {
	prompt := fmt.Sprintf(`You are an AI assistant that creates concise channel summaries for YouTube channels.

Analyze the following information about the YouTube channel "%s" and its top 5 most popular videos.

Channel Name: %s

Top Videos:
`, channelName, channelName)

	for i, video := range videos {
		prompt += fmt.Sprintf("\n%d. Title: %s\n   Views: %d\n   Content: %s\n",
			i+1, video.Title, video.ViewCount, truncateText(video.Content, 3000))
	}

	prompt += `
Based on the above information, create a detailed, informative summary that describes:
1. What this YouTube channel is about
2. The main themes and topics covered across the videos
3. The type of content viewers can expect
4. Key insights or unique aspects of the content

Provide a comprehensive overview that gives viewers a clear understanding of the channel's value and content style. Aim for 5-8 sentences or 150-250 words.`

	return prompt
}

func truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}
	return text[:maxLength] + "..."
}
