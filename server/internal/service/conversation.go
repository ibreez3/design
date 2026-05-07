package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/studio/design-server/internal/model"
	"github.com/studio/design-server/internal/repository"
	"github.com/studio/design-server/pkg/ai"
)

type ConversationService struct {
	convRepo      *repository.ConversationRepo
	msgRepo       *repository.MessageRepo
	floorPlanRepo *repository.FloorPlanRepo
	chatProvider  ai.ChatProvider
}

func NewConversationService(
	convRepo *repository.ConversationRepo,
	msgRepo *repository.MessageRepo,
	floorPlanRepo *repository.FloorPlanRepo,
	chatProvider ai.ChatProvider,
) *ConversationService {
	return &ConversationService{
		convRepo:      convRepo,
		msgRepo:       msgRepo,
		floorPlanRepo: floorPlanRepo,
		chatProvider:  chatProvider,
	}
}

func (s *ConversationService) Create(ctx context.Context, userID, floorPlanID int64) (*model.Conversation, error) {
	conv := &model.Conversation{
		UserID:      userID,
		FloorPlanID: floorPlanID,
		Status:      "active",
	}
	if err := s.convRepo.Create(ctx, conv); err != nil {
		return nil, err
	}
	return conv, nil
}

func (s *ConversationService) Get(ctx context.Context, id int64) (*model.Conversation, []model.Message, error) {
	conv, err := s.convRepo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	msgs, err := s.msgRepo.ListByConversation(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return conv, msgs, nil
}

func (s *ConversationService) SendMessage(ctx context.Context, convID int64, content string, images []string) (*model.Message, error) {
	imgJSON, _ := json.Marshal(images)

	userMsg := &model.Message{
		ConversationID: convID,
		Role:           "user",
		Content:        content,
		Images:         imgJSON,
	}
	if err := s.msgRepo.Create(ctx, userMsg); err != nil {
		return nil, fmt.Errorf("save user message: %w", err)
	}

	var aiReply string
	var action string
	if s.chatProvider != nil {
		msgs, err := s.msgRepo.ListByConversation(ctx, convID)
		if err != nil {
			return nil, err
		}

		conv, err := s.convRepo.GetByID(ctx, convID)
		if err != nil {
			return nil, err
		}

		systemPrompt := ai.BuildChatSystemPrompt("")
		if fp, err := s.floorPlanRepo.GetByID(ctx, conv.FloorPlanID); err == nil && fp.ParsedData != nil {
			systemPrompt = ai.BuildChatSystemPrompt(string(*fp.ParsedData))
		}

		aiMsgs := toAIMessages(msgs)
		aiReply, err = s.chatProvider.Chat(ctx, aiMsgs, systemPrompt)
		if err != nil {
			log.Printf("[Conversation] AI chat failed conv=%d error=%v", convID, err)
			aiReply = "抱歉，AI 暂时无法响应，请稍后再试。"
		}

		aiReply, action = parseChatAction(aiReply)
		if action != "" {
			log.Printf("[Conversation] AI action=%s conv=%d", action, convID)
		}
	} else {
		aiReply = "AI 服务暂未配置。"
	}

	assistantMsg := &model.Message{
		ConversationID: convID,
		Role:           "assistant",
		Content:        aiReply,
		Images:         []byte("[]"),
		Action:         action,
	}
	if err := s.msgRepo.Create(ctx, assistantMsg); err != nil {
		return nil, fmt.Errorf("save assistant message: %w", err)
	}

	return assistantMsg, nil
}

func (s *ConversationService) GetAnalysis(ctx context.Context, convID int64) (*ai.NeedAnalysis, error) {
	conv, err := s.convRepo.GetByID(ctx, convID)
	if err != nil {
		return nil, err
	}

	if conv.AIAnalysis != nil {
		var analysis ai.NeedAnalysis
		if err := json.Unmarshal(*conv.AIAnalysis, &analysis); err == nil {
			return &analysis, nil
		}
	}

	msgs, err := s.msgRepo.ListByConversation(ctx, convID)
	if err != nil {
		return nil, err
	}

	if s.chatProvider == nil {
		return &ai.NeedAnalysis{Summary: "AI 服务暂未配置"}, nil
	}

	reportStr, err := s.chatProvider.GenerateReport(ctx, toAIMessages(msgs))
	if err != nil {
		return nil, err
	}

	var analysis ai.NeedAnalysis
	if err := json.Unmarshal([]byte(reportStr), &analysis); err != nil {
		analysis = ai.NeedAnalysis{Summary: reportStr}
	}

	_ = s.convRepo.UpdateAnalysis(ctx, convID, reportStr)
	return &analysis, nil
}

// parseChatAction looks for [GENERATE_PREVIEW] marker in the AI response.
// Strips the marker from display text and returns the action.
func parseChatAction(raw string) (reply string, action string) {
	const marker = "[GENERATE_PREVIEW]"

	if idx := strings.Index(raw, marker); idx >= 0 {
		// Remove marker and clean up extra whitespace
		reply = strings.TrimSpace(raw[:idx] + raw[idx+len(marker):])
		reply = strings.TrimSpace(reply)
		return reply, "generate_preview"
	}

	return raw, ""
}

func toAIMessages(msgs []model.Message) []ai.ChatMessage {
	result := make([]ai.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		chatMsg := ai.ChatMessage{Role: m.Role, Content: m.Content}
		if m.Images != nil {
			var imgs []string
			json.Unmarshal(m.Images, &imgs)
			chatMsg.Images = imgs
		}
		result = append(result, chatMsg)
	}
	return result
}
