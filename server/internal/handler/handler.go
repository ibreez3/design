package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/studio/design-server/internal/config"
	"github.com/studio/design-server/internal/repository"
	"github.com/studio/design-server/internal/service"
	"github.com/studio/design-server/pkg/sms"
	"github.com/studio/design-server/pkg/storage"
)

type Deps struct {
	FloorPlanSvc *service.FloorPlanService
	ConvSvc      *service.ConversationService
	DesignSvc    *service.DesignService
	ReportSvc    *service.ReportService
	UserRepo     *repository.UserRepo
	DesignRepo   *repository.DesignRepo
	Storage      *storage.LocalStorage
	SMS          *sms.Provider
	Config       *config.Config
}

type Handler struct {
	deps Deps
}

func New(deps Deps) *Handler {
	return &Handler{deps: deps}
}

func getUserID(c *gin.Context) (int64, bool) {
	id, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	switch v := id.(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	default:
		return 0, false
	}
}

func getID(c *gin.Context, param string) (int64, bool) {
	s := c.Param(param)
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

// --- Auth ---

func (h *Handler) SendCode(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone is required"})
		return
	}
	if err := h.deps.SMS.SendCode(req.Phone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "send code failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "code sent"})
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Code  string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone and code required"})
		return
	}
	if !h.deps.SMS.VerifyCode(req.Phone, req.Code) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid code"})
		return
	}

	ctx := c.Request.Context()
	user, err := h.deps.UserRepo.GetByPhone(ctx, req.Phone)
	if err != nil {
		user, err = h.deps.UserRepo.Create(ctx, req.Phone)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "create user failed"})
			return
		}
	}

	token, err := generateToken(user.ID, user.Role, h.deps.Config.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate token failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"phone":    user.Phone,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
			"role":     user.Role,
		},
	})
}

// --- Floor Plans ---

func (h *Handler) UploadFloorPlan(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	defer file.Close()

	fp, err := h.deps.FloorPlanSvc.Upload(c.Request.Context(), userID, file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": fp})
}

func (h *Handler) GetFloorPlan(c *gin.Context) {
	id, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	fp, err := h.deps.FloorPlanSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": fp})
}

func (h *Handler) UpdateFloorPlan(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		ParsedData json.RawMessage `json:"parsed_data" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "parsed_data required"})
		return
	}

	if err := h.deps.FloorPlanSvc.UpdateParsedData(c.Request.Context(), userID, id, req.ParsedData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

// --- Conversations ---

func (h *Handler) CreateConversation(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		FloorPlanID int64 `json:"floor_plan_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "floor_plan_id required"})
		return
	}

	conv, err := h.deps.ConvSvc.Create(c.Request.Context(), userID, req.FloorPlanID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": conv})
}

func (h *Handler) GetConversation(c *gin.Context) {
	id, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	conv, msgs, err := h.deps.ConvSvc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id":                conv.ID,
		"user_id":           conv.UserID,
		"floor_plan_id":     conv.FloorPlanID,
		"status":            conv.Status,
		"ai_analysis":       conv.AIAnalysis,
		"requirement_slots": conv.RequirementSlots,
		"design_brief":      conv.DesignBrief,
		"brief_status":      conv.BriefStatus,
		"created_at":        conv.CreatedAt,
		"updated_at":        conv.UpdatedAt,
		"messages":          msgs,
	}})
}

func (h *Handler) SendMessage(c *gin.Context) {
	convID, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Content string   `json:"content" binding:"required"`
		Images  []string `json:"images"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content required"})
		return
	}

	msg, err := h.deps.ConvSvc.SendMessage(c.Request.Context(), convID, req.Content, req.Images)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": msg})
}

func (h *Handler) GetAnalysis(c *gin.Context) {
	convID, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	analysis, err := h.deps.ConvSvc.GetAnalysis(c.Request.Context(), convID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": analysis})
}

// --- Designs ---

func (h *Handler) GenerateDesign(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		ConversationID int64  `json:"conversation_id" binding:"required"`
		Type           string `json:"type" binding:"required"`
		RoomName       string `json:"room_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "conversation_id and type required"})
		return
	}

	d, err := h.deps.DesignSvc.Generate(c.Request.Context(), userID, req.ConversationID, req.Type, req.RoomName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *Handler) RegenerateDesign(c *gin.Context) {
	id, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Feedback string `json:"feedback" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "feedback required"})
		return
	}

	d, err := h.deps.DesignSvc.Regenerate(c.Request.Context(), id, req.Feedback)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *Handler) GetDesign(c *gin.Context) {
	id, ok := getID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	d, err := h.deps.DesignSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *Handler) ListDesigns(c *gin.Context) {
	fpIDStr := c.Query("floor_plan_id")
	if fpIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "floor_plan_id required"})
		return
	}
	fpID, err := strconv.ParseInt(fpIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid floor_plan_id"})
		return
	}

	designs, err := h.deps.DesignSvc.ListByFloorPlan(c.Request.Context(), fpID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": designs})
}

// --- Designers ---

func (h *Handler) ListDesigners(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
}

func (h *Handler) GetDesigner(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": nil})
}

// --- Reports ---

func (h *Handler) GenerateReport(c *gin.Context) {
	convIDStr := c.Param("conversation_id")
	convID, err := strconv.ParseInt(convIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	report, err := h.deps.ReportSvc.Generate(c.Request.Context(), convID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"report": report}})
}
