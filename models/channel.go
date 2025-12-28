package models

import "time"

type Channel struct {
	ID          int       `json:"id"`
	ChannelID   string    `json:"channel_id"`
	ChannelName string    `json:"channel_name"`
	Context     string    `json:"context"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type GenerateContextRequest struct {
	ChannelID string `json:"channel_id" binding:"required"`
}

type ContextResponse struct {
	ChannelID   string    `json:"channel_id"`
	ChannelName string    `json:"channel_name"`
	Context     string    `json:"context"`
	UpdatedAt   time.Time `json:"updated_at"`
}
