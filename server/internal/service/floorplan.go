package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"

	"github.com/studio/design-server/internal/model"
	"github.com/studio/design-server/internal/repository"
	"github.com/studio/design-server/pkg/ai"
	"github.com/studio/design-server/pkg/storage"
)

type FloorPlanService struct {
	floorPlanRepo *repository.FloorPlanRepo
	store         *storage.LocalStorage
	chatProvider  ai.ChatProvider
}

func NewFloorPlanService(
	fpRepo *repository.FloorPlanRepo,
	store *storage.LocalStorage,
	chatProvider ai.ChatProvider,
) *FloorPlanService {
	return &FloorPlanService{
		floorPlanRepo: fpRepo,
		store:         store,
		chatProvider:  chatProvider,
	}
}

func (s *FloorPlanService) Upload(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (*model.FloorPlan, error) {
	url, err := s.store.Save(file, header)
	if err != nil {
		return nil, fmt.Errorf("save file: %w", err)
	}

	fp := &model.FloorPlan{
		UserID:           userID,
		ImageURL:         url,
		OriginalFilename: header.Filename,
		ParseStatus:      "pending",
	}

	if err := s.floorPlanRepo.Create(ctx, fp); err != nil {
		return nil, fmt.Errorf("create record: %w", err)
	}

	if s.chatProvider != nil {
		go s.parseFloorPlan(fp.ID, fp.ImageURL)
	}

	return fp, nil
}

func (s *FloorPlanService) GetByID(ctx context.Context, id int64) (*model.FloorPlan, error) {
	return s.floorPlanRepo.GetByID(ctx, id)
}

func (s *FloorPlanService) UpdateParsedData(ctx context.Context, userID, id int64, data json.RawMessage) error {
	fp, err := s.floorPlanRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get floor plan: %w", err)
	}
	if fp.UserID != userID {
		return fmt.Errorf("permission denied")
	}
	return s.floorPlanRepo.UpdateParsedDataByUser(ctx, id, data)
}

func (s *FloorPlanService) parseFloorPlan(id int64, imageURL string) {
	ctx := context.Background()
	log.Printf("[FloorPlan] start analyze id=%d url=%s", id, imageURL)

	// Try two-pass analysis first (via interface check)
	type twoPassProvider interface {
		AnalyzeFloorPlanTwoPass(ctx context.Context, imageURL string) (*ai.TwoPassResult, error)
	}

	if tp, ok := s.chatProvider.(twoPassProvider); ok {
		result, err := tp.AnalyzeFloorPlanTwoPass(ctx, imageURL)
		if err != nil {
			log.Printf("[FloorPlan] two-pass FAILED id=%d error=%v", id, err)
			// Save raw response even on failure, set as partial
			if result != nil && result.RawResponse != "" {
				_ = s.floorPlanRepo.UpdateParsedDataWithMeta(ctx, id, "partial", nil, result.RawResponse, 0)
			} else {
				_ = s.floorPlanRepo.UpdateParsedData(ctx, id, "failed", nil)
			}
			return
		}

		data, _ := json.Marshal(result.Analysis)
		descPreview := result.RawResponse
		if len(descPreview) > 500 {
			descPreview = descPreview[:500] + "..."
		}
		log.Printf("[FloorPlan] two-pass SUCCESS id=%d confidence=%.2f desc=%s parsed=%s",
			id, result.Confidence, descPreview, string(data))
		_ = s.floorPlanRepo.UpdateParsedDataWithMeta(ctx, id, "parsed", data,
			result.RawResponse, result.Confidence)
		return
	}

	// Fallback: single-pass analysis (DeepSeek provider)
	result, err := s.chatProvider.AnalyzeFloorPlan(ctx, imageURL)
	if err != nil {
		log.Printf("[FloorPlan] single-pass FAILED id=%d error=%v", id, err)
		_ = s.floorPlanRepo.UpdateParsedData(ctx, id, "failed", nil)
		return
	}

	data, _ := json.Marshal(result)
	log.Printf("[FloorPlan] single-pass SUCCESS id=%d parsed=%s", id, string(data))
	_ = s.floorPlanRepo.UpdateParsedData(ctx, id, "parsed", data)
}
