-- Create channels table
CREATE TABLE IF NOT EXISTS channels (
    id SERIAL PRIMARY KEY,
    channel_id VARCHAR(255) UNIQUE NOT NULL,
    channel_name VARCHAR(255) NOT NULL,
    context TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on channel_id for faster lookups
CREATE INDEX IF NOT EXISTS idx_channel_id ON channels(channel_id);

-- Create index on updated_at for sorting
CREATE INDEX IF NOT EXISTS idx_updated_at ON channels(updated_at);
