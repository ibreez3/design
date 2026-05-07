package service

import (
	"context"
	"fmt"
)

type ReportService struct {
	convService *ConversationService
}

func NewReportService(convService *ConversationService) *ReportService {
	return &ReportService{convService: convService}
}

func (s *ReportService) Generate(ctx context.Context, convID int64) (string, error) {
	analysis, err := s.convService.GetAnalysis(ctx, convID)
	if err != nil {
		return "", fmt.Errorf("get analysis: %w", err)
	}
	return analysis.Summary, nil
}
