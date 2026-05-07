package dto

type SendCodeRequest struct {
	Phone string `json:"phone" binding:"required"`
}

type LoginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  UserDTO `json:"user"`
}

type UserDTO struct {
	ID       int64  `json:"id"`
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

type CreateConversationRequest struct {
	FloorPlanID int64 `json:"floor_plan_id" binding:"required"`
}

type SendMessageRequest struct {
	Content string   `json:"content" binding:"required"`
	Images  []string `json:"images"`
}

type GenerateDesignRequest struct {
	ConversationID int64  `json:"conversation_id" binding:"required"`
	Type           string `json:"type" binding:"required"`
	RoomName       string `json:"room_name"`
}

type RegenerateDesignRequest struct {
	Feedback string `json:"feedback" binding:"required"`
}
