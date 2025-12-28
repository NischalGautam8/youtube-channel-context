# YouTube Channel Context Backend

A Go backend service that generates contextual summaries of YouTube channels using AI.

## Features

- Generate context for YouTube channels by analyzing top 5 most popular videos
- Store channel context in PostgreSQL database
- REST API for context generation and retrieval
- Integration with YouTube Data API and Google Gemini AI

## Prerequisites

- Go 1.21 or higher
- PostgreSQL database
- YouTube Data API key
- Google Gemini API key

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and fill in your credentials:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Set up the database:
   ```bash
   # Create database
   createdb youtube_context_db

   # Run migrations
   psql -U postgres -d youtube_context_db -f database/migrations/001_create_channels_table.sql
   ```

5. Run the server:
   ```bash
   go run main.go
   ```

## API Endpoints

### Generate Context
```
POST /api/v1/generate-context
Content-Type: application/json

{
  "channel_id": "UCxxxxxxxxxxxxx"
}
```

Response:
```json
{
  "channel_id": "UCxxxxxxxxxxxxx",
  "channel_name": "Channel Name",
  "context": "This channel focuses on...",
  "updated_at": "2025-12-28T10:30:00Z"
}
```

### Get Context
```
GET /api/v1/context/{channel_id}
```

Response:
```json
{
  "channel_id": "UCxxxxxxxxxxxxx",
  "channel_name": "Channel Name",
  "context": "This channel focuses on...",
  "updated_at": "2025-12-28T10:30:00Z"
}
```

## Project Structure

```
.
├── main.go                 # Application entry point
├── config/                 # Configuration management
├── database/
│   ├── migrations/        # Database migrations
│   └── db.go             # Database connection
├── models/                # Data models
├── handlers/              # HTTP request handlers
├── services/              # Business logic
│   ├── youtube.go        # YouTube API integration
│   └── gemini.go         # Gemini AI integration
└── middleware/            # HTTP middleware
```

## License

MIT
