package plugin

import (
	"encoding/json"
	"fmt"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// ProviderType identifies the LLM provider.
type ProviderType string

const (
	ProviderOpenAI    ProviderType = "openai"
	ProviderAnthropic ProviderType = "anthropic"
	ProviderCustom    ProviderType = "custom"
)

// Settings represents the plugin settings.
type Settings struct {
	Enabled   bool         `json:"enabled"`
	Provider  ProviderType `json:"provider"`
	OpenAI    OpenAISettings    `json:"openAI"`
	Anthropic AnthropicSettings `json:"anthropic"`
	Custom    CustomSettings    `json:"custom"`

	// Model mappings for abstract model types
	ModelMapping ModelMappingSettings `json:"modelMapping"`
}

// OpenAISettings contains settings for the OpenAI provider.
type OpenAISettings struct {
	URL          string `json:"url"`
	APIKey       string `json:"apiKey"`
	Organization string `json:"organization"`
	DefaultModel string `json:"defaultModel"`
}

// AnthropicSettings contains settings for the Anthropic provider.
type AnthropicSettings struct {
	URL          string `json:"url"`
	APIKey       string `json:"apiKey"`
	DefaultModel string `json:"defaultModel"`
}

// CustomSettings contains settings for a custom OpenAI-compatible provider.
type CustomSettings struct {
	URL          string `json:"url"`
	APIKey       string `json:"apiKey"`
	DefaultModel string `json:"defaultModel"`
}

// ModelMappingSettings maps abstract model types to specific provider models.
type ModelMappingSettings struct {
	Base  string `json:"base"`
	Large string `json:"large"`
}

// ParseSettings extracts and parses plugin settings from AppInstanceSettings.
func ParseSettings(appSettings backend.AppInstanceSettings) (*Settings, error) {
	settings := &Settings{}

	// Parse JSON data
	if len(appSettings.JSONData) > 0 {
		if err := json.Unmarshal(appSettings.JSONData, settings); err != nil {
			return nil, fmt.Errorf("unmarshal json data: %w", err)
		}
	}

	// Extract secure settings (API keys)
	secureData := appSettings.DecryptedSecureJSONData
	if secureData != nil {
		if apiKey, ok := secureData["openAIApiKey"]; ok {
			settings.OpenAI.APIKey = apiKey
		}
		if apiKey, ok := secureData["anthropicApiKey"]; ok {
			settings.Anthropic.APIKey = apiKey
		}
		if apiKey, ok := secureData["customApiKey"]; ok {
			settings.Custom.APIKey = apiKey
		}
	}

	// Apply defaults
	if settings.OpenAI.URL == "" {
		settings.OpenAI.URL = "https://api.openai.com/v1"
	}
	if settings.Anthropic.URL == "" {
		settings.Anthropic.URL = "https://api.anthropic.com"
	}
	if settings.OpenAI.DefaultModel == "" {
		settings.OpenAI.DefaultModel = "gpt-4o-mini"
	}
	if settings.Anthropic.DefaultModel == "" {
		settings.Anthropic.DefaultModel = "claude-sonnet-4-5-20250514"
	}
	if settings.ModelMapping.Base == "" {
		settings.ModelMapping.Base = "base"
	}
	if settings.ModelMapping.Large == "" {
		settings.ModelMapping.Large = "large"
	}

	return settings, nil
}

// ResolveModel maps an abstract model type to a concrete model name.
func (s *Settings) ResolveModel(model string) string {
	switch model {
	case string(ModelBase):
		return s.getBaseModel()
	case string(ModelLarge):
		return s.getLargeModel()
	default:
		return model
	}
}

func (s *Settings) getBaseModel() string {
	if s.ModelMapping.Base != "" && s.ModelMapping.Base != "base" {
		return s.ModelMapping.Base
	}
	switch s.Provider {
	case ProviderOpenAI:
		return "gpt-4o-mini"
	case ProviderAnthropic:
		return "claude-haiku-4-5-20251001"
	default:
		return s.Custom.DefaultModel
	}
}

func (s *Settings) getLargeModel() string {
	if s.ModelMapping.Large != "" && s.ModelMapping.Large != "large" {
		return s.ModelMapping.Large
	}
	switch s.Provider {
	case ProviderOpenAI:
		return "gpt-4o"
	case ProviderAnthropic:
		return "claude-sonnet-4-5-20250514"
	default:
		return s.Custom.DefaultModel
	}
}
