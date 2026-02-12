package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// OpenAIProvider implements LLMProvider for OpenAI and OpenAI-compatible APIs.
type OpenAIProvider struct {
	client       *http.Client
	baseURL      string
	apiKey       string
	organization string
	defaultModel string
	logger       log.Logger
}

// NewOpenAIProvider creates a new OpenAI provider.
func NewOpenAIProvider(settings OpenAISettings, logger log.Logger) (*OpenAIProvider, error) {
	if settings.URL == "" {
		settings.URL = "https://api.openai.com/v1"
	}

	return &OpenAIProvider{
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
		baseURL:      settings.URL,
		apiKey:       settings.APIKey,
		organization: settings.Organization,
		defaultModel: settings.DefaultModel,
		logger:       logger,
	}, nil
}

// Name returns the provider name.
func (p *OpenAIProvider) Name() string {
	return "openai"
}

// Models returns available models from the OpenAI API.
func (p *OpenAIProvider) Models(ctx context.Context) ([]ModelInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request models: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("models request failed (status %d): %s", resp.StatusCode, string(body))
	}

	var modelsResp ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return nil, fmt.Errorf("decode models response: %w", err)
	}

	return modelsResp.Data, nil
}

// ChatCompletion performs a non-streaming chat completion.
func (p *OpenAIProvider) ChatCompletion(ctx context.Context, chatReq ChatCompletionRequest) (*ChatCompletionResponse, error) {
	chatReq.Stream = false
	if chatReq.Model == "" {
		chatReq.Model = p.defaultModel
	}

	body, err := json.Marshal(chatReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chat completion request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("chat completion failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var chatResp ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &chatResp, nil
}

// ChatCompletionStream performs a streaming chat completion.
// Returns a ReadCloser that provides the raw SSE stream from the API.
func (p *OpenAIProvider) ChatCompletionStream(ctx context.Context, chatReq ChatCompletionRequest) (io.ReadCloser, error) {
	chatReq.Stream = true
	if chatReq.Model == "" {
		chatReq.Model = p.defaultModel
	}

	body, err := json.Marshal(chatReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	// Use a client without timeout for streaming
	streamClient := &http.Client{}
	resp, err := streamClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chat completion stream request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("chat completion stream failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	return resp.Body, nil
}

// setHeaders sets the required headers for OpenAI API requests.
func (p *OpenAIProvider) setHeaders(req *http.Request) {
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	if p.organization != "" {
		req.Header.Set("OpenAI-Organization", p.organization)
	}
}
