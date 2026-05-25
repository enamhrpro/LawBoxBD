package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ClaudeClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewClaudeClient(apiKey, model string) *ClaudeClient {
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	return &ClaudeClient{
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *ClaudeClient) Provider() Provider   { return ProviderClaude }
func (c *ClaudeClient) DefaultModel() string { return c.model }

func (c *ClaudeClient) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = c.model
	}

	type claudeMsg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type claudeReq struct {
		Model     string      `json:"model"`
		MaxTokens int         `json:"max_tokens"`
		Messages  []claudeMsg `json:"messages"`
		System    string      `json:"system,omitempty"`
	}

	var systemPrompt string
	var msgs []claudeMsg
	for _, m := range req.Messages {
		if m.Role == "system" {
			systemPrompt = m.Content
			continue
		}
		msgs = append(msgs, claudeMsg{Role: m.Role, Content: m.Content})
	}

	maxTok := req.MaxTokens
	if maxTok == 0 {
		maxTok = 4096
	}

	body := claudeReq{
		Model:     model,
		MaxTokens: maxTok,
		Messages:  msgs,
		System:    systemPrompt,
	}
	b, _ := json.Marshal(body)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("claude request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("claude returned %d", resp.StatusCode)
	}

	var cResp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		Model string `json:"model"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&cResp); err != nil {
		return nil, fmt.Errorf("decode claude response: %w", err)
	}
	if len(cResp.Content) == 0 {
		return nil, fmt.Errorf("claude: no content returned")
	}

	return &CompletionResponse{
		Content:          cResp.Content[0].Text,
		Provider:         ProviderClaude,
		Model:            cResp.Model,
		PromptTokens:     cResp.Usage.InputTokens,
		CompletionTokens: cResp.Usage.OutputTokens,
		TotalTokens:      cResp.Usage.InputTokens + cResp.Usage.OutputTokens,
	}, nil
}
