package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type WanxProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewWanxProvider(apiKey, baseURL, model string) *WanxProvider {
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com/api/v1"
	}
	if model == "" {
		model = "wanx-v1"
	}
	return &WanxProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 180 * time.Second},
	}
}

// wan2.7 synchronous request (multimodal-generation)
type wanx27Request struct {
	Model      string       `json:"model"`
	Input      wanx27Input  `json:"input"`
	Parameters wanx27Params `json:"parameters,omitempty"`
}

type wanx27Input struct {
	Messages []wanx27Message `json:"messages"`
}

type wanx27Message struct {
	Role    string          `json:"role"`
	Content []wanx27Content `json:"content"`
}

type wanx27Content struct {
	Text  string `json:"text,omitempty"`
	Image string `json:"image,omitempty"`
}

type wanx27Params struct {
	Size         string `json:"size,omitempty"`
	N            int    `json:"n,omitempty"`
	Watermark    bool   `json:"watermark,omitempty"`
	ThinkingMode bool   `json:"thinking_mode,omitempty"`
}

// wan2.7 response
type wanx27Response struct {
	Output wanx27Output `json:"output"`
}

type wanx27Output struct {
	Choices []wanx27Choice `json:"choices,omitempty"`
	Status  string         `json:"status,omitempty"`
	TaskID  string         `json:"task_id,omitempty"`
}

type wanx27Choice struct {
	Message struct {
		Content []wanx27ResultContent `json:"content"`
	} `json:"message"`
	FinishReason string `json:"finish_reason"`
}

type wanx27ResultContent struct {
	Text  string `json:"text,omitempty"`
	Image string `json:"image,omitempty"`
}

// V1 async task request (fallback for wanx-v1)
type wanxV1Request struct {
	Model      string       `json:"model"`
	Input      wanxV1Input  `json:"input"`
	Parameters wanxV1Params `json:"parameters,omitempty"`
}

type wanxV1Input struct {
	Prompt string `json:"prompt"`
}

type wanxV1Params struct {
	Size  string `json:"size,omitempty"`
	N     int    `json:"n,omitempty"`
	Style string `json:"style,omitempty"`
}

type wanxV1SubmitResponse struct {
	Output struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
		Results    []struct {
			URL string `json:"url"`
		} `json:"results,omitempty"`
	} `json:"output"`
}

func (p *WanxProvider) Generate(ctx context.Context, req ImageGenRequest) (*ImageGenResult, error) {
	if req.Negative != "" {
		req.Prompt = req.Prompt + "\nNegative prompt: " + req.Negative
	}
	log.Printf("[Wanx] REQ model=%s prompt=%s size=%dx%d refs=%d", p.model, req.Prompt, req.Width, req.Height, len(req.ReferenceURLs))
	if p.isV2Model() {
		result, err := p.generateV27(ctx, req)
		if err != nil {
			log.Printf("[Wanx] ERR model=%s error=%v", p.model, err)
		} else {
			log.Printf("[Wanx] OK model=%s urls=%v", p.model, result.URLs)
		}
		return result, err
	}
	result, err := p.generateV1(ctx, req)
	if err != nil {
		log.Printf("[Wanx] ERR model=%s error=%v", p.model, err)
	} else {
		log.Printf("[Wanx] OK model=%s urls=%v", p.model, result.URLs)
	}
	return result, err
}

func (p *WanxProvider) isV2Model() bool {
	return p.model == "wan2.7-image-pro" || p.model == "wan2.7-image" || p.model == "wan2.6-image"
}

func (p *WanxProvider) generateV27(ctx context.Context, req ImageGenRequest) (*ImageGenResult, error) {
	size := "2K"
	if req.Width > 0 && req.Height > 0 {
		size = fmt.Sprintf("%d*%d", req.Width, req.Height)
	}

	contents := []wanx27Content{{Text: req.Prompt}}
	for _, ref := range req.ReferenceURLs {
		contents = append(contents, wanx27Content{Image: ref})
	}

	genReq := wanx27Request{
		Model: p.model,
		Input: wanx27Input{
			Messages: []wanx27Message{
				{
					Role:    "user",
					Content: contents,
				},
			},
		},
		Parameters: wanx27Params{
			Size:         size,
			N:            1,
			Watermark:    false,
			ThinkingMode: true,
		},
	}

	body, _ := json.Marshal(genReq)
	endpoint := p.baseURL + "/services/aigc/multimodal-generation/generation"

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		log.Printf("[Wanx] V2 HTTP %d body=%s", resp.StatusCode, string(respBody))
		return nil, fmt.Errorf("wanx v2 API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var wanxResp wanx27Response
	if err := json.Unmarshal(respBody, &wanxResp); err != nil {
		return nil, fmt.Errorf("parse wanx v2 response: %w, body: %s", err, string(respBody))
	}

	var urls []string
	for _, choice := range wanxResp.Output.Choices {
		for _, content := range choice.Message.Content {
			if content.Image != "" {
				urls = append(urls, content.Image)
			}
		}
	}

	if len(urls) == 0 {
		return nil, fmt.Errorf("no image in wanx v2 response: %s", string(respBody))
	}

	return &ImageGenResult{URLs: urls, Status: "completed"}, nil
}

func (p *WanxProvider) generateV1(ctx context.Context, req ImageGenRequest) (*ImageGenResult, error) {
	size := "1024*1024"
	if req.Width > 0 && req.Height > 0 {
		size = fmt.Sprintf("%d*%d", req.Width, req.Height)
	}

	taskReq := wanxV1Request{
		Model:      p.model,
		Input:      wanxV1Input{Prompt: req.Prompt},
		Parameters: wanxV1Params{Size: size, N: 1},
	}

	body, _ := json.Marshal(taskReq)
	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		p.baseURL+"/services/aigc/text2image/image-synthesis", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-DashScope-Async", "enable")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var submitResp wanxV1SubmitResponse
	if err := json.Unmarshal(respBody, &submitResp); err != nil {
		return nil, fmt.Errorf("parse wanx v1 response: %w, body: %s", err, string(respBody))
	}

	if submitResp.Output.TaskStatus == "SUCCEEDED" && len(submitResp.Output.Results) > 0 {
		urls := make([]string, 0, len(submitResp.Output.Results))
		for _, r := range submitResp.Output.Results {
			urls = append(urls, r.URL)
		}
		return &ImageGenResult{URLs: urls, Status: "completed"}, nil
	}

	if submitResp.Output.TaskID == "" {
		log.Printf("[Wanx] V1 submit failed body=%s", string(respBody))
		return nil, fmt.Errorf("wanx v1 submit failed: %s", string(respBody))
	}

	log.Printf("[Wanx] V1 polling taskID=%s", submitResp.Output.TaskID)
	return p.pollV1Task(ctx, submitResp.Output.TaskID)
}

func (p *WanxProvider) pollV1Task(ctx context.Context, taskID string) (*ImageGenResult, error) {
	for i := 0; i < 60; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(3 * time.Second):
		}

		req, _ := http.NewRequestWithContext(ctx, "GET",
			p.baseURL+"/tasks/"+taskID, nil)
		req.Header.Set("Authorization", "Bearer "+p.apiKey)

		resp, err := p.client.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var taskResp wanxV1SubmitResponse
		if err := json.Unmarshal(body, &taskResp); err != nil {
			continue
		}

		switch taskResp.Output.TaskStatus {
		case "SUCCEEDED":
			urls := make([]string, 0, len(taskResp.Output.Results))
			for _, r := range taskResp.Output.Results {
				urls = append(urls, r.URL)
			}
			return &ImageGenResult{URLs: urls, Status: "completed"}, nil
		case "FAILED":
			return nil, fmt.Errorf("wanx v1 task failed: %s", string(body))
		}
	}

	return nil, fmt.Errorf("wanx v1 task timeout")
}
