package model

import (
	"encoding/json"
	"time"
)

type Conversation struct {
	ID               int64            `db:"id" json:"id"`
	UserID           int64            `db:"user_id" json:"user_id"`
	FloorPlanID      int64            `db:"floor_plan_id" json:"floor_plan_id"`
	Status           string           `db:"status" json:"status"`
	AIAnalysis       *json.RawMessage `db:"ai_analysis" json:"ai_analysis"`
	RequirementSlots *json.RawMessage `db:"requirement_slots" json:"requirement_slots,omitempty"`
	DesignBrief      *json.RawMessage `db:"design_brief" json:"design_brief,omitempty"`
	BriefStatus      string           `db:"brief_status" json:"brief_status"`
	CreatedAt        time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time        `db:"updated_at" json:"updated_at"`
}

type Message struct {
	ID             int64           `db:"id" json:"id"`
	ConversationID int64           `db:"conversation_id" json:"conversation_id"`
	Role           string          `db:"role" json:"role"`
	Content        string          `db:"content" json:"content"`
	Images         json.RawMessage `db:"images" json:"images"`
	Action         string          `db:"-" json:"action,omitempty"`
	CreatedAt      time.Time       `db:"created_at" json:"created_at"`
}
