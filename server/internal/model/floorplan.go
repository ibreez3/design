package model

import (
	"encoding/json"
	"time"
)

type FloorPlan struct {
	ID               int64            `db:"id" json:"id"`
	UserID           int64            `db:"user_id" json:"user_id"`
	ImageURL         string           `db:"image_url" json:"image_url"`
	OriginalFilename string           `db:"original_filename" json:"original_filename"`
	ParseStatus      string           `db:"parse_status" json:"parse_status"`
	ParsedData       *json.RawMessage `db:"parsed_data" json:"parsed_data"`
	RawResponse      *string          `db:"raw_response" json:"raw_response,omitempty"`
	Confidence       *float64         `db:"confidence" json:"confidence,omitempty"`
	ParseVersion     int              `db:"parse_version" json:"parse_version"`
	CreatedAt        time.Time        `db:"created_at" json:"created_at"`
}

type ParsedRoom struct {
	Name     string  `json:"name"`
	Area     float64 `json:"area"`
	Shape    string  `json:"shape"`
	Position string  `json:"position"`
}
