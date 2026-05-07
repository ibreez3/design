package ai

import "context"

// --- Types ---

type FloorPlanAnalysis struct {
	Rooms         []RoomInfo `json:"rooms"`
	TotalArea     float64    `json:"total_area"`
	Floors        int        `json:"floors"`
	Type          string     `json:"type"`
	Uncertainties []string   `json:"uncertainties,omitempty"`
}

type RoomInfo struct {
	Name       string  `json:"name"`
	Area       float64 `json:"area"`
	Shape      string  `json:"shape"`
	Position   string  `json:"position"`
	Confidence float64 `json:"confidence,omitempty"`
}

// TwoPassResult holds both the raw description and parsed JSON from two-pass analysis.
type TwoPassResult struct {
	Analysis    *FloorPlanAnalysis `json:"analysis"`
	RawResponse string             `json:"raw_response"`
	Confidence  float64            `json:"confidence"`
}

// DesignBrief is the structured design plan — the single source of truth for image generation.
type DesignBrief struct {
	Overall DesignOverallBrief  `json:"overall"`
	Rooms   []RoomDesignBrief   `json:"rooms"`
}

type DesignOverallBrief struct {
	Style     string   `json:"style"`
	Palette   []string `json:"palette"`
	Materials []string `json:"materials"`
	Lighting  string   `json:"lighting"`
	Mood      string   `json:"mood"`
	MustHave  []string `json:"must_have,omitempty"`
	MustAvoid []string `json:"must_avoid,omitempty"`
	Summary   string   `json:"summary"`
}

type RoomDesignBrief struct {
	Name         string   `json:"name"`
	Function     string   `json:"function"`
	KeyFurniture []string `json:"key_furniture"`
	StyleNotes   string   `json:"style_notes"`
	Lighting     string   `json:"lighting"`
	ColorFocus   string   `json:"color_focus"`
}

// ImagePrompt is the resolved prompt pair sent to the image generator.
type ImagePrompt struct {
	Prompt   string `json:"prompt"`
	Negative string `json:"negative"`
}

type ChatMessage struct {
	Role    string   `json:"role"`
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

type NeedAnalysis struct {
	Style         string   `json:"style"`
	Colors        []string `json:"colors"`
	Budget        string   `json:"budget"`
	HouseholdInfo string   `json:"household_info"`
	SpecialNeeds  []string `json:"special_needs"`
	Summary       string   `json:"summary"`
}

// --- Chat/Vision Provider (DeepSeek-VL2 / Qwen-VL-Max) ---

type ChatProvider interface {
	Chat(ctx context.Context, messages []ChatMessage, systemPrompt string) (string, error)
	AnalyzeFloorPlan(ctx context.Context, imageURL string) (*FloorPlanAnalysis, error)
	GenerateReport(ctx context.Context, messages []ChatMessage) (string, error)
}

// --- Image Generation Provider (通义万相 / 即梦 / GPT) ---

type ImageProvider interface {
	Generate(ctx context.Context, req ImageGenRequest) (*ImageGenResult, error)
}

type ImageGenRequest struct {
	Prompt        string   `json:"prompt"`
	Negative      string   `json:"negative,omitempty"`
	Width         int      `json:"width,omitempty"`
	Height        int      `json:"height,omitempty"`
	Style         string   `json:"style,omitempty"`
	ReferenceURLs []string `json:"reference_urls,omitempty"`
}

type ImageGenResult struct {
	URLs   []string `json:"urls"`
	Status string   `json:"status"`
}
