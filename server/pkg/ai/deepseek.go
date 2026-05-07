package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type DeepSeekProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewDeepSeekProvider(apiKey, baseURL, model string) *DeepSeekProvider {
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	if model == "" {
		model = "deepseek-chat"
	}
	return &DeepSeekProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

// --- Chat API (OpenAI-compatible) ---

type openaiRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
}

type openaiMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type openaiTextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type openaiImageContent struct {
	Type     string               `json:"type"`
	ImageURL openaiImageURL `json:"image_url"`
}

type openaiImageURL struct {
	URL string `json:"url"`
}

type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (p *DeepSeekProvider) Chat(ctx context.Context, messages []ChatMessage, systemPrompt string) (string, error) {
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
				parts = append(parts, openaiImageContent{
					Type:     "image_url",
					ImageURL: openaiImageURL{URL: img},
				})
			}
			oaiMsgs = append(oaiMsgs, openaiMessage{Role: m.Role, Content: parts})
		} else {
			oaiMsgs = append(oaiMsgs, openaiMessage{Role: m.Role, Content: m.Content})
		}
	}

	return p.callChatAPI(ctx, oaiMsgs)
}

func (p *DeepSeekProvider) callChatAPI(ctx context.Context, msgs []openaiMessage) (string, error) {
	reqBody := openaiRequest{
		Model:    p.model,
		Messages: msgs,
	}

	body, _ := json.Marshal(reqBody)

	// 截断日志内容避免撑爆终端
	bodyPreview := string(body)
	if len(bodyPreview) > 2000 {
		bodyPreview = bodyPreview[:2000] + "...[truncated]"
	}
	log.Printf("[DeepSeek] REQ model=%s msgs=%d body=%s", p.model, len(msgs), bodyPreview)

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		log.Printf("[DeepSeek] HTTP err latency=%s error=%v", time.Since(start), err)
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[DeepSeek] READ err latency=%s error=%v", time.Since(start), err)
		return "", err
	}

	respPreview := string(respBody)
	if len(respPreview) > 2000 {
		respPreview = respPreview[:2000] + "...[truncated]"
	}
	log.Printf("[DeepSeek] RESP status=%d latency=%s body=%s", resp.StatusCode, time.Since(start), respPreview)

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
	log.Printf("[DeepSeek] OK content=%s", contentPreview)

	return content, nil
}

func (p *DeepSeekProvider) AnalyzeFloorPlan(ctx context.Context, imageURL string) (*FloorPlanAnalysis, error) {
	msgs := []openaiMessage{
		{Role: "system", Content: promptAnalyzeFloorPlan},
		{
			Role: "user",
			Content: []interface{}{
				openaiTextContent{Type: "text", Text: "请分析这张户型图"},
				openaiImageContent{Type: "image_url", ImageURL: openaiImageURL{URL: imageURL}},
			},
		},
	}

	resp, err := p.callChatAPI(ctx, msgs)
	if err != nil {
		return nil, fmt.Errorf("analyze floor plan: %w", err)
	}

	resp = cleanJSON(resp)

	var analysis FloorPlanAnalysis
	if err := json.Unmarshal([]byte(resp), &analysis); err != nil {
		return nil, fmt.Errorf("parse analysis: %w, raw: %s", err, resp)
	}

	return &analysis, nil
}

func (p *DeepSeekProvider) GenerateReport(ctx context.Context, messages []ChatMessage) (string, error) {
	chatHistory := ""
	for _, m := range messages {
		chatHistory += fmt.Sprintf("%s: %s\n", m.Role, m.Content)
	}
	prompt := fmt.Sprintf(promptGenerateReport, chatHistory)

	msgs := []openaiMessage{
		{Role: "user", Content: prompt},
	}

	resp, err := p.callChatAPI(ctx, msgs)
	if err != nil {
		return "", err
	}

	return cleanJSON(resp), nil
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
