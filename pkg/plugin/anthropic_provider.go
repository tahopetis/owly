package plugin

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

const anthropicAPIVersion = "2023-06-01"

// AnthropicProvider implements LLMProvider for the Anthropic Messages API.
type AnthropicProvider struct {
	client       *http.Client
	baseURL      string
	apiKey       string
	defaultModel string
	logger       log.Logger
}

// anthropicRequest represents a request to the Anthropic Messages API.
type anthropicRequest struct {
	Model       string             `json:"model"`
	Messages    []anthropicMessage `json:"messages"`
	System      string             `json:"system,omitempty"`
	MaxTokens   int                `json:"max_tokens"`
	Temperature *float64           `json:"temperature,omitempty"`
	TopP        *float64           `json:"top_p,omitempty"`
	Stream      bool               `json:"stream,omitempty"`
	Tools       []anthropicTool    `json:"tools,omitempty"`
}

type anthropicMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type anthropicTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	InputSchema interface{} `json:"input_schema"`
}

// anthropicResponse represents a response from the Anthropic Messages API.
type anthropicResponse struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"`
	Role         string                 `json:"role"`
	Content      []anthropicContent     `json:"content"`
	Model        string                 `json:"model"`
	StopReason   string                 `json:"stop_reason"`
	Usage        anthropicUsage         `json:"usage"`
}

type anthropicContent struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// anthropicStreamEvent represents a streaming event from the Anthropic API.
type anthropicStreamEvent struct {
	Type         string              `json:"type"`
	Index        int                 `json:"index,omitempty"`
	ContentBlock *anthropicContent   `json:"content_block,omitempty"`
	Delta        *anthropicDelta     `json:"delta,omitempty"`
	Message      *anthropicResponse  `json:"message,omitempty"`
	Usage        *anthropicUsage     `json:"usage,omitempty"`
}

type anthropicDelta struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// NewAnthropicProvider creates a new Anthropic provider.
func NewAnthropicProvider(settings AnthropicSettings, logger log.Logger) (*AnthropicProvider, error) {
	if settings.URL == "" {
		settings.URL = "https://api.anthropic.com"
	}

	return &AnthropicProvider{
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
		baseURL:      settings.URL,
		apiKey:       settings.APIKey,
		defaultModel: settings.DefaultModel,
		logger:       logger,
	}, nil
}

// Name returns the provider name.
func (p *AnthropicProvider) Name() string {
	return "anthropic"
}

// Models returns available Anthropic models (hardcoded since Anthropic has no list endpoint).
func (p *AnthropicProvider) Models(_ context.Context) ([]ModelInfo, error) {
	models := []ModelInfo{
		{ID: "claude-opus-4-20250514", Object: "model", OwnedBy: "anthropic"},
		{ID: "claude-sonnet-4-5-20250514", Object: "model", OwnedBy: "anthropic"},
		{ID: "claude-haiku-4-5-20251001", Object: "model", OwnedBy: "anthropic"},
	}
	return models, nil
}

// ChatCompletion performs a non-streaming chat completion via the Anthropic API.
func (p *AnthropicProvider) ChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	anthropicReq := p.convertRequest(req)
	anthropicReq.Stream = false

	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(httpReq)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("chat completion request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("chat completion failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var anthropicResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return p.convertResponse(anthropicResp), nil
}

// ChatCompletionStream performs a streaming chat completion via the Anthropic API.
// It converts the Anthropic SSE stream to OpenAI-compatible SSE format.
func (p *AnthropicProvider) ChatCompletionStream(ctx context.Context, req ChatCompletionRequest) (io.ReadCloser, error) {
	anthropicReq := p.convertRequest(req)
	anthropicReq.Stream = true

	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(httpReq)

	streamClient := &http.Client{}
	resp, err := streamClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("chat completion stream request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("chat completion stream failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	// Convert Anthropic SSE stream to OpenAI-compatible SSE format
	pr, pw := io.Pipe()
	go p.convertStream(resp.Body, pw, anthropicReq.Model)

	return pr, nil
}

// convertStream reads from Anthropic SSE format and writes OpenAI-compatible SSE format.
func (p *AnthropicProvider) convertStream(src io.ReadCloser, dst *io.PipeWriter, model string) {
	defer src.Close()
	defer dst.Close()

	scanner := bufio.NewScanner(src)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			fmt.Fprintf(dst, "data: [DONE]\n\n")
			return
		}

		var event anthropicStreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			p.logger.Warn("Failed to parse Anthropic stream event", "error", err)
			continue
		}

		// Convert to OpenAI-compatible stream chunk
		var chunk *ChatCompletionStreamResponse
		switch event.Type {
		case "content_block_delta":
			if event.Delta != nil && event.Delta.Text != "" {
				chunk = &ChatCompletionStreamResponse{
					ID:      "chatcmpl-anthropic",
					Object:  "chat.completion.chunk",
					Created: time.Now().Unix(),
					Model:   model,
					Choices: []ChatCompletionStreamChoice{
						{
							Index: 0,
							Delta: ChatMessageDelta{
								Content: event.Delta.Text,
							},
						},
					},
				}
			}
		case "message_start":
			chunk = &ChatCompletionStreamResponse{
				ID:      "chatcmpl-anthropic",
				Object:  "chat.completion.chunk",
				Created: time.Now().Unix(),
				Model:   model,
				Choices: []ChatCompletionStreamChoice{
					{
						Index: 0,
						Delta: ChatMessageDelta{
							Role: "assistant",
						},
					},
				},
			}
		case "message_delta":
			stop := "stop"
			chunk = &ChatCompletionStreamResponse{
				ID:      "chatcmpl-anthropic",
				Object:  "chat.completion.chunk",
				Created: time.Now().Unix(),
				Model:   model,
				Choices: []ChatCompletionStreamChoice{
					{
						Index:        0,
						Delta:        ChatMessageDelta{},
						FinishReason: &stop,
					},
				},
			}
		}

		if chunk != nil {
			chunkJSON, err := json.Marshal(chunk)
			if err != nil {
				continue
			}
			fmt.Fprintf(dst, "data: %s\n\n", chunkJSON)
		}
	}

	// Always send DONE at the end
	fmt.Fprintf(dst, "data: [DONE]\n\n")
}

// convertRequest converts an OpenAI-compatible request to an Anthropic request.
func (p *AnthropicProvider) convertRequest(req ChatCompletionRequest) anthropicRequest {
	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}

	ar := anthropicRequest{
		Model:       model,
		MaxTokens:   maxTokens,
		Temperature: req.Temperature,
		TopP:        req.TopP,
	}

	// Extract system message and convert remaining messages
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			ar.System = msg.Content
			continue
		}
		ar.Messages = append(ar.Messages, anthropicMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Convert tools
	for _, tool := range req.Tools {
		ar.Tools = append(ar.Tools, anthropicTool{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			InputSchema: tool.Function.Parameters,
		})
	}

	return ar
}

// convertResponse converts an Anthropic response to an OpenAI-compatible response.
func (p *AnthropicProvider) convertResponse(resp anthropicResponse) *ChatCompletionResponse {
	var content string
	var toolCalls []ToolCall

	for _, c := range resp.Content {
		switch c.Type {
		case "text":
			content += c.Text
		case "tool_use":
			toolCalls = append(toolCalls, ToolCall{
				ID:   c.ID,
				Type: "function",
				Function: ToolCallFunction{
					Name:      c.Name,
					Arguments: string(c.Input),
				},
			})
		}
	}

	finishReason := "stop"
	if resp.StopReason == "tool_use" {
		finishReason = "tool_calls"
	}

	return &ChatCompletionResponse{
		ID:      resp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   resp.Model,
		Choices: []ChatCompletionChoice{
			{
				Index: 0,
				Message: ChatMessage{
					Role:      "assistant",
					Content:   content,
					ToolCalls: toolCalls,
				},
				FinishReason: finishReason,
			},
		},
		Usage: &Usage{
			PromptTokens:     resp.Usage.InputTokens,
			CompletionTokens: resp.Usage.OutputTokens,
			TotalTokens:      resp.Usage.InputTokens + resp.Usage.OutputTokens,
		},
	}
}

// setHeaders sets the required headers for Anthropic API requests.
func (p *AnthropicProvider) setHeaders(req *http.Request) {
	if p.apiKey != "" {
		req.Header.Set("x-api-key", p.apiKey)
	}
	req.Header.Set("anthropic-version", anthropicAPIVersion)
	req.Header.Set("Content-Type", "application/json")
}
