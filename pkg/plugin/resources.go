package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// registerRoutes sets up the HTTP routes for the plugin resource handler.
func (a *App) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/chat/completions", a.handleChatCompletions)
	mux.HandleFunc("/models", a.handleListModels)
	mux.HandleFunc("/health", a.handleHealth)
}

// handleChatCompletions handles POST /chat/completions requests.
// Supports both streaming and non-streaming responses.
func (a *App) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	provider, err := a.getProvider()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "LLM provider not configured: "+err.Error())
		return
	}

	var req ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	// Resolve abstract model types (base/large) to concrete model names
	a.mu.RLock()
	settings := a.settings
	a.mu.RUnlock()
	if settings != nil {
		req.Model = settings.ResolveModel(req.Model)
	}

	ctx := r.Context()

	if req.Stream {
		a.handleStreamingCompletion(w, provider, req, ctx)
		return
	}

	// Non-streaming response
	resp, err := provider.ChatCompletion(ctx, req)
	if err != nil {
		a.logger.Error("Chat completion failed", "error", err)
		writeError(w, http.StatusInternalServerError, "chat completion failed: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleStreamingCompletion handles streaming chat completion requests via SSE.
func (a *App) handleStreamingCompletion(w http.ResponseWriter, provider LLMProvider, req ChatCompletionRequest, ctx context.Context) {
	stream, err := provider.ChatCompletionStream(ctx, req)
	if err != nil {
		a.logger.Error("Chat completion stream failed", "error", err)
		writeError(w, http.StatusInternalServerError, "chat completion stream failed: "+err.Error())
		return
	}
	defer stream.Close()

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	// Stream the response from the provider to the client
	buf := make([]byte, 4096)
	for {
		n, readErr := stream.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
			flusher.Flush()
		}
		if readErr != nil {
			if readErr != io.EOF {
				a.logger.Error("Error reading stream", "error", readErr)
			}
			break
		}
	}
}

// handleListModels handles GET /models requests.
func (a *App) handleListModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	provider, err := a.getProvider()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "LLM provider not configured: "+err.Error())
		return
	}

	models, err := provider.Models(r.Context())
	if err != nil {
		a.logger.Error("Failed to list models", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list models: "+err.Error())
		return
	}

	resp := ModelsResponse{
		Object: "list",
		Data:   models,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleHealth handles GET /health requests.
func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	resp := map[string]interface{}{
		"status": "ok",
	}

	a.mu.RLock()
	if a.provider != nil {
		resp["provider"] = a.provider.Name()
		resp["configured"] = true
	} else {
		resp["configured"] = false
	}
	a.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error: ErrorDetail{
			Message: message,
			Type:    "error",
			Code:    fmt.Sprintf("%d", statusCode),
		},
	})
}
