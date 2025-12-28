# Setup Guide

## Prerequisites

1. **Go 1.21 or higher**
   - Download from: https://go.dev/dl/

2. **PostgreSQL**
   - Download from: https://www.postgresql.org/download/
   - Or use Docker: `docker run --name postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:15`

3. **API Keys**
   - YouTube Data API Key: https://console.cloud.google.com/apis/credentials
   - Google Gemini API Key: https://makersuite.google.com/app/apikey

---

## Getting API Keys

### YouTube Data API Key

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the **YouTube Data API v3**
4. Go to **Credentials** and create an **API Key**
5. Copy the API key

### Google Gemini API Key

1. Go to [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Sign in with your Google account
3. Click **Create API Key**
4. Copy the API key

---

## Installation Steps

### 1. Clone and Setup

```bash
cd yt-channel-context-backend
cp .env.example .env
```

### 2. Configure Environment Variables

Edit `.env` file:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=youtube_context_db
DB_SSLMODE=disable

YOUTUBE_API_KEY=your_youtube_api_key_here
GEMINI_API_KEY=your_gemini_api_key_here

SERVER_PORT=8080
```

### 3. Install Dependencies

```bash
go mod download
```

### 4. Setup Database

**Option A: Using local PostgreSQL**
```bash
# Create database
createdb youtube_context_db

# Run migrations
psql -U postgres -d youtube_context_db -f database/migrations/001_create_channels_table.sql
```

**Option B: Using Docker**
```bash
# Start PostgreSQL container
docker run --name youtube-context-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=youtube_context_db \
  -p 5432:5432 -d postgres:15

# Wait a few seconds for PostgreSQL to start, then run migrations
docker exec -i youtube-context-postgres psql -U postgres -d youtube_context_db < database/migrations/001_create_channels_table.sql
```

**Option C: Using Make commands**
```bash
make db-setup
make db-migrate
```

### 5. Run the Application

```bash
go run main.go
```

Or using Make:
```bash
make run
```

The server will start on `http://localhost:8080`

---

## Using Docker Compose (Easiest Method)

1. Make sure Docker and Docker Compose are installed
2. Create `.env` file with your API keys:
   ```bash
   cp .env.example .env
   # Edit .env and add your API keys
   ```

3. Start everything:
   ```bash
   docker-compose up -d
   ```

4. Check logs:
   ```bash
   docker-compose logs -f backend
   ```

5. Stop everything:
   ```bash
   docker-compose down
   ```

---

## Testing the API

### 1. Health Check

```bash
curl http://localhost:8080/health
```

### 2. Generate Context for a Channel

```bash
curl -X POST http://localhost:8080/api/v1/generate-context \
  -H "Content-Type: application/json" \
  -d '{"channel_id": "UCXgGY0wkgOzynnHvSEVmE3A"}'
```

Example channels:
- Fireship: `UCXgGY0wkgOzynnHvSEVmE3A`
- Traversy Media: `UC29ju8bIPH5as8OGnQzwJyA`
- freeCodeCamp: `UC8butISFwT-Wl7EV0hUK0BQ`

### 3. Get Stored Context

```bash
curl http://localhost:8080/api/v1/context/UCXgGY0wkgOzynnHvSEVmE3A
```

---

## Troubleshooting

### Database Connection Issues

If you get database connection errors:

1. Check PostgreSQL is running:
   ```bash
   psql -U postgres -c "SELECT version();"
   ```

2. Verify database exists:
   ```bash
   psql -U postgres -l | grep youtube_context_db
   ```

3. Test connection:
   ```bash
   psql -U postgres -d youtube_context_db -c "SELECT 1;"
   ```

### API Key Issues

1. Verify YouTube API key is valid and has YouTube Data API v3 enabled
2. Verify Gemini API key is valid
3. Check for rate limits on the APIs

### Transcript Fetching Issues

YouTube transcripts require special handling. The app will:
1. Try to fetch automatic captions
2. Fall back to video descriptions if captions aren't available
3. Use video titles as a last resort

Most public videos should work, but some videos may not have transcripts available.

---

## Next Steps

For Phase 2 (Chatbot CLI), you'll want to:

1. Store video transcripts separately in the database
2. Implement vector embeddings for semantic search
3. Create a CLI tool that:
   - Connects to the backend
   - Implements conversational AI using chat history
   - Retrieves relevant context from stored transcripts
   - Uses Gemini for generating responses

Let me know when you're ready to implement Phase 2!
