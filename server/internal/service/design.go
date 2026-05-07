package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/studio/design-server/internal/model"
	"github.com/studio/design-server/internal/repository"
	"github.com/studio/design-server/pkg/ai"
)

type DesignService struct {
	designRepo    *repository.DesignRepo
	convRepo      *repository.ConversationRepo
	floorPlanRepo *repository.FloorPlanRepo
	msgRepo       *repository.MessageRepo
	imageProvider ai.ImageProvider
}

type generateDesignOptions struct {
	Feedback       string
	ParentID       *int64
	FeedbackStruct *json.RawMessage
}

func NewDesignService(
	designRepo *repository.DesignRepo,
	convRepo *repository.ConversationRepo,
	floorPlanRepo *repository.FloorPlanRepo,
	msgRepo *repository.MessageRepo,
	imageProvider ai.ImageProvider,
) *DesignService {
	return &DesignService{
		designRepo:    designRepo,
		convRepo:      convRepo,
		floorPlanRepo: floorPlanRepo,
		msgRepo:       msgRepo,
		imageProvider: imageProvider,
	}
}

func (s *DesignService) Generate(ctx context.Context, userID, convID int64, designType, roomName string) (*model.Design, error) {
	return s.generate(ctx, userID, convID, designType, roomName, generateDesignOptions{})
}

func (s *DesignService) generate(ctx context.Context, userID, convID int64, designType, roomName string, opts generateDesignOptions) (*model.Design, error) {
	conv, err := s.convRepo.GetByID(ctx, convID)
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}

	chatSummary := ""
	floorPlanContext := ""
	var msgs []model.Message
	if s.msgRepo != nil {
		msgs, _ = s.msgRepo.ListByConversation(ctx, convID)
		var userReqs []string
		for _, m := range msgs {
			if m.Role == "user" {
				userReqs = append(userReqs, m.Content)
			}
		}
		if len(userReqs) > 0 {
			chatSummary = strings.Join(userReqs, "；")
		}
	}

	var fp *model.FloorPlan
	if gotFP, err := s.floorPlanRepo.GetByID(ctx, conv.FloorPlanID); err == nil {
		fp = gotFP
		if fp.ParsedData != nil {
			floorPlanContext = string(*fp.ParsedData)
		}
	}

	var analysis ai.NeedAnalysis
	if conv.AIAnalysis != nil {
		_ = json.Unmarshal(*conv.AIAnalysis, &analysis)
	}

	if chatSummary == "" {
		chatSummary = firstNonEmpty(analysis.Summary, analysis.Style+"风格", "现代简约风格")
	}

	brief := buildDesignBrief(conv, analysis, msgs, floorPlanContext, chatSummary)
	imagePrompt := ai.BuildStructuredImagePrompt(designType, roomName, brief, floorPlanContext, opts.Feedback)
	style := firstNonEmpty(brief.Overall.Style, analysis.Style, "现代简约")

	var imageURL string
	seed := time.Now().UnixNano()
	status := "failed"

	if s.imageProvider != nil {
		var refURLs []string
		if designType == "preview" && fp != nil && fp.ImageURL != "" {
			if resolved, err := resolveLocalImage(fp.ImageURL); err == nil {
				refURLs = []string{resolved}
			}
		}

		result, err := s.imageProvider.Generate(ctx, ai.ImageGenRequest{
			Prompt:        imagePrompt.Prompt,
			Negative:      imagePrompt.Negative,
			Width:         1024,
			Height:        1024,
			Style:         style,
			ReferenceURLs: refURLs,
		})
		if err == nil && len(result.URLs) > 0 {
			imageURL = result.URLs[0]
			status = "completed"
		} else if err != nil {
			log.Printf("[Design] image gen failed conv=%d room=%s error=%v", convID, roomName, err)
		}
	}
	log.Printf("[Design] prompt conv=%d type=%s room=%s seed=%d prompt=%s negative=%s", convID, designType, roomName, seed, truncateLog(imagePrompt.Prompt, 1200), imagePrompt.Negative)

	d := &model.Design{
		UserID:         userID,
		ConversationID: convID,
		FloorPlanID:    conv.FloorPlanID,
		Type:           designType,
		RoomName:       roomName,
		ImageURL:       imageURL,
		HasWatermark:   false,
		Status:         status,
		Prompt:         strPtr(imagePrompt.Prompt),
		NegativePrompt: strPtr(imagePrompt.Negative),
		Seed:           &seed,
		ParentID:       opts.ParentID,
		Feedback:       opts.Feedback,
		FeedbackStruct: opts.FeedbackStruct,
	}

	if err := s.designRepo.Create(ctx, d); err != nil {
		return nil, fmt.Errorf("create design: %w", err)
	}

	return d, nil
}

func (s *DesignService) Regenerate(ctx context.Context, designID int64, feedback string) (*model.Design, error) {
	d, err := s.designRepo.GetByID(ctx, designID)
	if err != nil {
		return nil, err
	}
	if d.RedoCount >= 3 {
		return nil, fmt.Errorf("exceeded max redo count")
	}
	if err := s.designRepo.IncrementRedoCount(ctx, designID, feedback); err != nil {
		return nil, err
	}

	feedbackStruct := normalizeFeedback(feedback)
	return s.generate(ctx, d.UserID, d.ConversationID, d.Type, d.RoomName, generateDesignOptions{
		Feedback:       feedback,
		ParentID:       &d.ID,
		FeedbackStruct: &feedbackStruct,
	})
}

func (s *DesignService) GetByID(ctx context.Context, id int64) (*model.Design, error) {
	return s.designRepo.GetByID(ctx, id)
}

func (s *DesignService) ListByFloorPlan(ctx context.Context, floorPlanID int64) ([]model.Design, error) {
	return s.designRepo.ListByFloorPlan(ctx, floorPlanID)
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func buildDesignBrief(conv *model.Conversation, analysis ai.NeedAnalysis, msgs []model.Message, floorPlanContext, chatSummary string) ai.DesignBrief {
	if conv.DesignBrief != nil {
		var brief ai.DesignBrief
		if json.Unmarshal(*conv.DesignBrief, &brief) == nil && brief.Overall.Style != "" {
			return brief
		}
	}

	style := firstNonEmpty(analysis.Style, detectStyle(chatSummary), "现代简约")
	palette := analysis.Colors
	if len(palette) == 0 {
		palette = detectPalette(chatSummary)
	}
	if len(palette) == 0 {
		palette = []string{"暖白", "浅木色", "中性灰"}
	}

	brief := ai.DesignBrief{
		Overall: ai.DesignOverallBrief{
			Style:     style,
			Palette:   palette,
			Materials: []string{"木饰面", "哑光墙面", "织物软装"},
			Lighting:  "柔和自然光与无主灯结合",
			Mood:      "明亮、舒适、有秩序",
			Summary:   firstNonEmpty(analysis.Summary, chatSummary),
		},
	}

	var parsed ai.FloorPlanAnalysis
	if json.Unmarshal([]byte(floorPlanContext), &parsed) == nil {
		for _, room := range parsed.Rooms {
			brief.Rooms = append(brief.Rooms, ai.RoomDesignBrief{
				Name:         room.Name,
				Function:     room.Name + "日常使用",
				KeyFurniture: defaultFurniture(room.Name),
				StyleNotes:   "延续" + style + "风格，保持全屋统一",
				Lighting:     "自然光与局部氛围灯结合",
				ColorFocus:   strings.Join(palette, "、"),
			})
		}
	}

	return brief
}

func defaultFurniture(roomName string) []string {
	switch {
	case strings.Contains(roomName, "客厅"):
		return []string{"沙发", "茶几", "电视柜", "收纳柜"}
	case strings.Contains(roomName, "卧"):
		return []string{"床", "床头柜", "衣柜", "柔和窗帘"}
	case strings.Contains(roomName, "厨"):
		return []string{"橱柜", "操作台", "隐藏式电器"}
	case strings.Contains(roomName, "餐"):
		return []string{"餐桌", "餐椅", "餐边柜"}
	case strings.Contains(roomName, "书"):
		return []string{"书桌", "书柜", "阅读灯"}
	default:
		return []string{"核心家具", "收纳系统", "软装点缀"}
	}
}

func detectStyle(text string) string {
	for _, style := range []string{"现代简约", "北欧", "日式", "新中式", "美式", "奶油风", "侘寂", "轻奢"} {
		if strings.Contains(text, style) {
			return style
		}
	}
	return ""
}

func detectPalette(text string) []string {
	var colors []string
	for _, color := range []string{"暖白", "米色", "原木色", "浅木色", "灰色", "黑色", "奶油色", "绿色", "蓝色"} {
		if strings.Contains(text, color) {
			colors = append(colors, color)
		}
	}
	return colors
}

func normalizeFeedback(feedback string) json.RawMessage {
	trimmed := strings.TrimSpace(feedback)
	if trimmed == "" {
		return json.RawMessage(`{"instruction":""}`)
	}
	if json.Valid([]byte(trimmed)) {
		return json.RawMessage(trimmed)
	}
	data, _ := json.Marshal(map[string]string{"instruction": trimmed})
	return json.RawMessage(data)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func truncateLog(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "...[truncated]"
}

// resolveLocalImage converts a local file path to a base64 data URL for external API access.
func resolveLocalImage(rawURL string) (string, error) {
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") || strings.HasPrefix(rawURL, "data:") {
		return rawURL, nil
	}

	localPath := rawURL
	if strings.HasPrefix(rawURL, "/uploads/") {
		localPath = "." + rawURL
	}

	data, err := os.ReadFile(localPath)
	if err != nil {
		return "", fmt.Errorf("read local file %s: %w", localPath, err)
	}

	ext := strings.ToLower(filepath.Ext(localPath))
	mime := "image/png"
	switch ext {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return fmt.Sprintf("data:%s;base64,%s", mime, b64), nil
}
