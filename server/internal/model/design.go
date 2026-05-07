package model

import (
	"encoding/json"
	"time"
)

type Design struct {
	ID             int64            `db:"id" json:"id"`
	UserID         int64            `db:"user_id" json:"user_id"`
	ConversationID int64            `db:"conversation_id" json:"conversation_id"`
	FloorPlanID    int64            `db:"floor_plan_id" json:"floor_plan_id"`
	Type           string           `db:"type" json:"type"`
	RoomName       string           `db:"room_name" json:"room_name,omitempty"`
	ImageURL       string           `db:"image_url" json:"image_url"`
	HasWatermark   bool             `db:"has_watermark" json:"has_watermark"`
	Status         string           `db:"status" json:"status"`
	RedoCount      int              `db:"redo_count" json:"redo_count"`
	Feedback       string           `db:"feedback" json:"feedback,omitempty"`
	Prompt         *string          `db:"prompt" json:"prompt,omitempty"`
	NegativePrompt *string          `db:"negative_prompt" json:"negative_prompt,omitempty"`
	Seed           *int64           `db:"seed" json:"seed,omitempty"`
	ParentID       *int64           `db:"parent_id" json:"parent_id,omitempty"`
	FeedbackStruct *json.RawMessage `db:"feedback_struct" json:"feedback_struct,omitempty"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
}

type Reference struct {
	ID             int64     `db:"id" json:"id"`
	UserID         int64     `db:"user_id" json:"user_id"`
	ConversationID int64     `db:"conversation_id" json:"conversation_id"`
	ImageURL       string    `db:"image_url" json:"image_url"`
	Description    string    `db:"description" json:"description,omitempty"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}
