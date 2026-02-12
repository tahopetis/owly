package plugin

import (
	"context"
	"fmt"
	"io"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// LLMProvider is the interface that all LLM providers must implement.
type LLMProvider interface {
	// Models returns the list of available models from this provider.
	Models(ctx context.Context) ([]ModelInfo, error)

	// ChatCompletion performs a non-streaming chat completion request.
	ChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error)

	// ChatCompletionStream performs a streaming chat completion request.
	// The returned ReadCloser provides SSE-formatted data.
	ChatCompletionStream(ctx context.Context, req ChatCompletionRequest) (io.ReadCloser, error)

	// Name returns the provider name.
	Name() string
}

// CreateProvider creates an LLM provider based on the configured settings.
func CreateProvider(settings *Settings, logger log.Logger) (LLMProvider, error) {
	switch settings.Provider {
	case ProviderOpenAI:
		return NewOpenAIProvider(settings.OpenAI, logger)
	case ProviderAnthropic:
		return NewAnthropicProvider(settings.Anthropic, logger)
	case ProviderCustom:
		// Custom providers use the OpenAI-compatible interface
		return NewOpenAIProvider(OpenAISettings{
			URL:          settings.Custom.URL,
			APIKey:       settings.Custom.APIKey,
			DefaultModel: settings.Custom.DefaultModel,
		}, logger)
	default:
		return nil, fmt.Errorf("unknown provider: %s", settings.Provider)
	}
}
