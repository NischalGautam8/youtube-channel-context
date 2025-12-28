package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"yt-channel-context-backend/database"
	"yt-channel-context-backend/models"
	"yt-channel-context-backend/services"
)

type ChannelHandler struct {
	youtubeService *services.YouTubeService
	geminiService  *services.GeminiService
}

func NewChannelHandler(youtubeService *services.YouTubeService, geminiService *services.GeminiService) *ChannelHandler {
	return &ChannelHandler{
		youtubeService: youtubeService,
		geminiService:  geminiService,
	}
}

// GenerateContext handles POST /api/v1/generate-context
func (h *ChannelHandler) GenerateContext(c *gin.Context) {
	var req models.GenerateContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	ctx := context.Background()

	// Step 0: Check if we have cached context less than 15 days old
	log.Printf("Checking for existing context for channel: %s", req.ChannelID)
	existingChannel, err := h.getChannelContext(req.ChannelID)
	if err == nil && existingChannel != nil {
		// Calculate age of the cached context
		age := time.Since(existingChannel.UpdatedAt)
		maxAge := 15 * 24 * time.Hour // 15 days

		if age < maxAge {
			log.Printf("Returning cached context for channel %s (age: %.1f days)", req.ChannelID, age.Hours()/24)
			response := models.ContextResponse{
				ChannelID:   existingChannel.ChannelID,
				ChannelName: existingChannel.ChannelName,
				Context:     existingChannel.Context,
				UpdatedAt:   existingChannel.UpdatedAt,
			}
			c.JSON(http.StatusOK, response)
			return
		}
		log.Printf("Cached context expired (age: %.1f days), regenerating...", age.Hours()/24)
	} else if err != sql.ErrNoRows {
		// Log error but continue to generate new context
		log.Printf("Warning: Error checking cached context: %v", err)
	}

	// Step 1: Get channel information
	log.Printf("Fetching channel info for: %s", req.ChannelID)
	channelInfo, err := h.youtubeService.GetChannelInfo(ctx, req.ChannelID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch channel info", "details": err.Error()})
		return
	}

	// Step 2: Get top 5 most popular videos
	log.Printf("Fetching top 5 videos for channel: %s", channelInfo.ChannelName)
	topVideos, err := h.youtubeService.GetTopVideos(ctx, req.ChannelID, 5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top videos", "details": err.Error()})
		return
	}

	if len(topVideos) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No videos found for this channel"})
		return
	}

	// Step 3: Fetch transcripts/descriptions for each video
	log.Printf("Fetching transcripts for %d videos", len(topVideos))
	var videosData []services.VideoData
	for _, video := range topVideos {
		// Try to get transcript using the fallback chain (RapidAPI -> timedtext -> description)
		transcript, err := h.youtubeService.GetVideoTranscriptWithFallback(ctx, video.VideoID)
		if err != nil {
			log.Printf("Warning: Failed to fetch any content for video %s: %v, using title", video.VideoID, err)
			transcript = video.Title // Use title as last resort
		}

		videosData = append(videosData, services.VideoData{
			Title:     video.Title,
			Content:   transcript,
			ViewCount: video.ViewCount,
		})
	}

	// Step 4: Generate context using Gemini
	log.Printf("Generating context using Gemini AI for channel: %s", channelInfo.ChannelName)
	generatedContext, err := h.geminiService.GenerateChannelContext(ctx, channelInfo.ChannelName, videosData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate context", "details": err.Error()})
		return
	}

	// Step 5: Store in database
	log.Printf("Storing context in database for channel: %s", channelInfo.ChannelName)
	channel, err := h.saveChannelContext(channelInfo.ChannelID, channelInfo.ChannelName, generatedContext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save context", "details": err.Error()})
		return
	}

	// Return response
	response := models.ContextResponse{
		ChannelID:   channel.ChannelID,
		ChannelName: channel.ChannelName,
		Context:     channel.Context,
		UpdatedAt:   channel.UpdatedAt,
	}

	c.JSON(http.StatusOK, response)
}

// GetContext handles GET /api/v1/context/:channel_id
func (h *ChannelHandler) GetContext(c *gin.Context) {
	channelID := c.Param("channel_id")
	if channelID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Channel ID is required"})
		return
	}

	channel, err := h.getChannelContext(channelID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Channel context not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch context", "details": err.Error()})
		return
	}

	response := models.ContextResponse{
		ChannelID:   channel.ChannelID,
		ChannelName: channel.ChannelName,
		Context:     channel.Context,
		UpdatedAt:   channel.UpdatedAt,
	}

	c.JSON(http.StatusOK, response)
}

// saveChannelContext saves or updates channel context in the database
func (h *ChannelHandler) saveChannelContext(channelID, channelName, context string) (*models.Channel, error) {
	query := `
		INSERT INTO channels (channel_id, channel_name, context, updated_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (channel_id)
		DO UPDATE SET
			channel_name = EXCLUDED.channel_name,
			context = EXCLUDED.context,
			updated_at = EXCLUDED.updated_at
		RETURNING id, channel_id, channel_name, context, updated_at, created_at
	`

	now := time.Now()
	var channel models.Channel

	err := database.DB.QueryRow(
		query,
		channelID,
		channelName,
		context,
		now,
		now,
	).Scan(
		&channel.ID,
		&channel.ChannelID,
		&channel.ChannelName,
		&channel.Context,
		&channel.UpdatedAt,
		&channel.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to save channel context: %w", err)
	}

	return &channel, nil
}

// getChannelContext retrieves channel context from the database
func (h *ChannelHandler) getChannelContext(channelID string) (*models.Channel, error) {
	query := `
		SELECT id, channel_id, channel_name, context, updated_at, created_at
		FROM channels
		WHERE channel_id = $1
	`

	var channel models.Channel
	err := database.DB.QueryRow(query, channelID).Scan(
		&channel.ID,
		&channel.ChannelID,
		&channel.ChannelName,
		&channel.Context,
		&channel.UpdatedAt,
		&channel.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &channel, nil
}
