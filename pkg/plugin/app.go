package plugin

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/backend/resource/httpadapter"
)

// App is the main plugin application.
type App struct {
	backend.CallResourceHandler

	logger   log.Logger
	mu       sync.RWMutex
	provider LLMProvider
	settings *Settings
}

// NewApp creates a new instance of the Owly plugin.
func NewApp(_ context.Context, appSettings backend.AppInstanceSettings) (instancemgmt.Instance, error) {
	logger := log.DefaultLogger

	a := &App{
		logger: logger,
	}

	// Parse settings and create provider
	if err := a.updateProvider(appSettings); err != nil {
		logger.Warn("Failed to initialize LLM provider (configure in plugin settings)", "error", err)
	}

	// Set up HTTP resource handler
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	a.CallResourceHandler = httpadapter.New(mux)

	return a, nil
}

// Dispose cleans up resources on plugin shutdown.
func (a *App) Dispose() {
	a.logger.Info("Owly plugin disposed")
}

// CheckHealth handles health check requests.
func (a *App) CheckHealth(_ context.Context, req *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	a.mu.RLock()
	provider := a.provider
	settings := a.settings
	a.mu.RUnlock()

	if settings == nil || !settings.Enabled {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: "Owly is not configured. Please set up an LLM provider in the plugin settings.",
		}, nil
	}

	if provider == nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: fmt.Sprintf("LLM provider '%s' could not be initialized. Check your settings.", settings.Provider),
		}, nil
	}

	// Try listing models to verify connectivity
	ctx := context.Background()
	models, err := provider.Models(ctx)
	if err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: fmt.Sprintf("Failed to connect to LLM provider: %v", err),
		}, nil
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: fmt.Sprintf("Owly is connected to %s (%d models available)", settings.Provider, len(models)),
	}, nil
}

// updateProvider parses settings and creates the appropriate LLM provider.
func (a *App) updateProvider(appSettings backend.AppInstanceSettings) error {
	settings, err := ParseSettings(appSettings)
	if err != nil {
		return fmt.Errorf("parse settings: %w", err)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.settings = settings

	if !settings.Enabled {
		a.provider = nil
		return nil
	}

	provider, err := CreateProvider(settings, a.logger)
	if err != nil {
		a.provider = nil
		return fmt.Errorf("create provider: %w", err)
	}

	a.provider = provider
	a.logger.Info("LLM provider initialized", "provider", settings.Provider)
	return nil
}

// getProvider returns the current LLM provider (thread-safe).
func (a *App) getProvider() (LLMProvider, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.provider == nil {
		return nil, fmt.Errorf("LLM provider not configured")
	}
	return a.provider, nil
}
