package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"yt-channel-context-backend/config"
	"yt-channel-context-backend/database"
	"yt-channel-context-backend/handlers"
	"yt-channel-context-backend/middleware"
	"yt-channel-context-backend/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Validate API keys
	if cfg.YoutubeAPIKey == "" {
		log.Fatal("YOUTUBE_API_KEY is required")
	}
	if cfg.GeminiAPIKey == "" {
		log.Fatal("GEMINI_API_KEY is required")
	}
	// RapidAPIKey is optional - the service will work with fallbacks if not provided

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Initialize services
	var transcriptService *services.TranscriptService
	if cfg.RapidAPIKey != "" {
		transcriptService = services.NewTranscriptService(cfg.RapidAPIKey)
		log.Printf("RapidAPI transcript service initialized")
	} else {
		log.Printf("Warning: RAPIDAPI_KEY not set - using fallback transcript methods only")
	}

	youtubeService := services.NewYouTubeService(cfg.YoutubeAPIKey, transcriptService)
	geminiService, err := services.NewGeminiService(cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize Gemini service: %v", err)
	}
	defer geminiService.Close()

	// Initialize handlers
	channelHandler := handlers.NewChannelHandler(youtubeService, geminiService)

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router := gin.New()

	// Apply middleware
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "youtube-channel-context-backend",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		v1.POST("/generate-context", channelHandler.GenerateContext)
		v1.GET("/context/:channel_id", channelHandler.GetContext)
	}

	// Start server
	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	log.Printf("API endpoints:")
	log.Printf("  POST /api/v1/generate-context")
	log.Printf("  GET  /api/v1/context/:channel_id")
	log.Printf("  GET  /health")

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
