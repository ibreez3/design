package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DashScopeProvider implements ChatProvider using Alibaba Cloud DashScope (百炼)
// via the OpenAI-compatible Chat Completions API.
// Uses the configured model for both chat and vision (e.g. qwen3.5-omni-plus).
// PDF documents use qwen-long with file-extract.
type DashScopeProvider struct {
	apiKey   string
	baseURL  string
	model    string
	docModel string // for PDF/doc understanding (qwen-long)
	client   *http.Client
}

func NewDashScopeProvider(apiKey, baseURL, model string) *DashScopeProvider {
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}
	if model == "" {
		model = "qwen-plus"
	}
	return &DashScopeProvider{
		apiKey:   apiKey,
		baseURL:  strings.TrimRight(baseURL, "/"),
		model:    model,
		docModel: "qwen-long",
		client:   &http.Client{Timeout: 180 * time.Second},
	}
}

// ==================== ChatProvider interface ====================

func (p *DashScopeProvider) Chat(ctx context.Context, messages []ChatMessage, systemPrompt string) (string, error) {
	oaiMsgs := buildOpenAIMessages(messages, systemPrompt)
	return p.callChatAPI(ctx, p.model, oaiMsgs)
}

func (p *DashScopeProvider) AnalyzeFloorPlan(ctx context.Context, imageURL string) (*FloorPlanAnalysis, error) {
	result, err := p.AnalyzeFloorPlanTwoPass(ctx, imageURL)
	if err != nil {
		return nil, err
	}
	return result.Analysis, nil
}

// AnalyzeFloorPlanTwoPass returns raw description + structured JSON for observability.
func (p *DashScopeProvider) AnalyzeFloorPlanTwoPass(ctx context.Context, imageURL string) (*TwoPassResult, error) {
	ext := strings.ToLower(filepath.Ext(imageURL))
	isPDF := ext == ".pdf"

	// Pass 1: vision description
	var description string
	var err error
	if isPDF {
		description, err = p.analyzeWithDocument(ctx, imageURL)
	} else {
		description, err = p.describeFloorPlan(ctx, imageURL)
	}
	if err != nil {
		return nil, fmt.Errorf("describe floor plan: %w", err)
	}

	// Pass 2: extract structured JSON from description
	analysis, err := p.extractFloorPlanJSON(ctx, description)
	if err != nil {
		// Retry once with stricter prompt
		log.Printf("[DashScope] extract retry after error: %v", err)
		analysis, err = p.extractFloorPlanJSON(ctx, description)
		if err != nil {
			return &TwoPassResult{
				RawResponse: description,
				Confidence:  0,
			}, fmt.Errorf("extract floor plan JSON: %w", err)
		}
	}

	// Compute overall confidence
	confidence := 1.0
	if len(analysis.Rooms) > 0 {
		var sum float64
		for _, r := range analysis.Rooms {
			if r.Confidence > 0 {
				sum += r.Confidence
			} else {
				sum += 0.7 // default if model didn't provide
			}
		}
		confidence = sum / float64(len(analysis.Rooms))
	}

	return &TwoPassResult{
		Analysis:    analysis,
		RawResponse: description,
		Confidence:  confidence,
	}, nil
}

// describeFloorPlan uses vision model to describe the floor plan in natural language.
func (p *DashScopeProvider) describeFloorPlan(ctx context.Context, imageURL string) (string, error) {
	resolvedURL, err := resolveImageURL(imageURL)
	if err != nil {
		return "", fmt.Errorf("resolve image URL: %w", err)
	}

	msgs := []openaiMessage{
		{
			Role: "user",
			Content: []interface{}{
				openaiTextContent{Type: "text", Text: promptFloorPlanDescribe},
				openaiImageContent{Type: "image_url", ImageURL: openaiImageURL{URL: resolvedURL}},
			},
		},
	}

	log.Printf("[DashScope] describe floor plan model=%s image=%s", p.model, imageURL)
	return p.callChatAPI(ctx, p.model, msgs)
}

// extractFloorPlanJSON uses a text model to parse the description into structured JSON.
func (p *DashScopeProvider) extractFloorPlanJSON(ctx context.Context, description string) (*FloorPlanAnalysis, error) {
	prompt := BuildFloorPlanExtractPrompt(description)
	msgs := []openaiMessage{
		{Role: "user", Content: prompt},
	}

	log.Printf("[DashScope] extract floor plan JSON model=%s desc_len=%d", p.model, len(description))
	resp, err := p.callChatAPI(ctx, p.model, msgs)
	if err != nil {
		return nil, err
	}

	resp = cleanJSON(resp)

	var analysis FloorPlanAnalysis
	if err := json.Unmarshal([]byte(resp), &analysis); err != nil {
		return nil, fmt.Errorf("parse analysis: %w, raw: %s", err, resp)
	}

	return &analysis, nil
}

func (p *DashScopeProvider) GenerateReport(ctx context.Context, messages []ChatMessage) (string, error) {
	chatHistory := ""
	for _, m := range messages {
		chatHistory += fmt.Sprintf("%s: %s\n", m.Role, m.Content)
	}
	prompt := fmt.Sprintf(promptGenerateReport, chatHistory)

	msgs := []openaiMessage{
		{Role: "user", Content: prompt},
	}

	resp, err := p.callChatAPI(ctx, p.model, msgs)
	if err != nil {
		return "", err
	}

	return cleanJSON(resp), nil
}

// ==================== Internal methods ====================

// resolveImageURL converts a local file path to a base64 data URL.
// Returns the original URL unchanged if it's already an http/https URL.
func resolveImageURL(rawURL string) (string, error) {
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		return rawURL, nil
	}

	// Resolve local path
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
	case ".gif":
		mime = "image/gif"
	case ".bmp":
		mime = "image/bmp"
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return fmt.Sprintf("data:%s;base64,%s", mime, b64), nil
}


// analyzeWithDocument uploads a PDF to DashScope Files API and uses qwen-long to parse it.
func (p *DashScopeProvider) analyzeWithDocument(ctx context.Context, fileURL string) (string, error) {
	log.Printf("[DashScope] doc analyze model=%s file=%s", p.docModel, fileURL)

	// Step 1: Upload file to DashScope Files API
	fileID, err := p.uploadFile(ctx, fileURL)
	if err != nil {
		return "", fmt.Errorf("upload file to dashscope: %w", err)
	}
	log.Printf("[DashScope] file uploaded fileID=%s", fileID)

	// Step 2: Call qwen-long with fileid:// reference
	msgs := []openaiMessage{
		{
			Role:    "system",
			Content: fmt.Sprintf("fileid://%s", fileID),
		},
		{
			Role:    "system",
			Content: promptAnalyzeFloorPlan,
		},
		{
			Role:    "user",
			Content: "请分析这个户型图文件，输出JSON",
		},
	}

	return p.callChatAPI(ctx, p.docModel, msgs)
}

// uploadFile uploads a local file to DashScope Files API with purpose=file-extract.
// Returns the file ID to use in fileid:// references.
func (p *DashScopeProvider) uploadFile(ctx context.Context, fileURL string) (string, error) {
	// Resolve the local file path
	localPath := fileURL
	if strings.HasPrefix(fileURL, "/uploads/") {
		localPath = "." + fileURL
	}

	f, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// purpose field
	if err := writer.WriteField("purpose", "file-extract"); err != nil {
		return "", err
	}

	// file field
	part, err := writer.CreateFormFile("file", filepath.Base(localPath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", err
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/files", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("files API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse files response: %w, body: %s", err, string(respBody))
	}

	if result.ID == "" {
		return "", fmt.Errorf("empty file id in response: %s", string(respBody))
	}

	return result.ID, nil
}

// ==================== OpenAI-compatible Chat Completions API ====================

func (p *DashScopeProvider) callChatAPI(ctx context.Context, model string, msgs []openaiMessage) (string, error) {
	reqBody := openaiRequest{
		Model:       model,
		Messages:    msgs,
		Temperature: 0.1,
	}

	body, _ := json.Marshal(reqBody)

	bodyPreview := string(body)
	if len(bodyPreview) > 2000 {
		bodyPreview = bodyPreview[:2000] + "...[truncated]"
	}
	log.Printf("[DashScope] REQ model=%s msgs=%d body=%s", model, len(msgs), bodyPreview)

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		log.Printf("[DashScope] HTTP err latency=%s error=%v", time.Since(start), err)
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[DashScope] READ err latency=%s error=%v", time.Since(start), err)
		return "", err
	}

	respPreview := string(respBody)
	if len(respPreview) > 2000 {
		respPreview = respPreview[:2000] + "...[truncated]"
	}
	log.Printf("[DashScope] RESP status=%d latency=%s body=%s", resp.StatusCode, time.Since(start), respPreview)

	var oaiResp openaiResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return "", fmt.Errorf("parse response: %w, body: %s", err, string(respBody))
	}

	if oaiResp.Error != nil {
		return "", fmt.Errorf("API error: %s", oaiResp.Error.Message)
	}

	if len(oaiResp.Choices) == 0 {
		return "", fmt.Errorf("no response from API")
	}

	content := oaiResp.Choices[0].Message.Content
	contentPreview := content
	if len(contentPreview) > 500 {
		contentPreview = contentPreview[:500] + "...[truncated]"
	}
	log.Printf("[DashScope] OK content=%s", contentPreview)

	return content, nil
}

// buildOpenAIMessages converts our ChatMessage format to OpenAI-compatible format.
func buildOpenAIMessages(messages []ChatMessage, systemPrompt string) []openaiMessage {
	oaiMsgs := []openaiMessage{}

	if systemPrompt != "" {
		oaiMsgs = append(oaiMsgs, openaiMessage{Role: "system", Content: systemPrompt})
	}

	for _, m := range messages {
		if len(m.Images) > 0 {
			parts := []interface{}{
				openaiTextContent{Type: "text", Text: m.Content},
			}
			for _, img := range m.Images {
				resolved, err := resolveImageURL(img)
				if err != nil {
					log.Printf("[DashScope] resolve image %s failed: %v", img, err)
					continue
				}
				parts = append(parts, openaiImageContent{
					Type:     "image_url",
					ImageURL: openaiImageURL{URL: resolved},
				})
			}
			oaiMsgs = append(oaiMsgs, openaiMessage{Role: m.Role, Content: parts})
		} else {
			oaiMsgs = append(oaiMsgs, openaiMessage{Role: m.Role, Content: m.Content})
		}
	}

	return oaiMsgs
}
