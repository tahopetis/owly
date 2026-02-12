# Owly LLM Plugin for Grafana

Owly is a Grafana app plugin that centralizes access to Large Language Models (LLMs). It provides a unified backend for routing LLM requests, managing API keys securely, and streaming responses — enabling AI-powered features in your Grafana instance.

## Features

- **Multi-provider support** — OpenAI, Anthropic, and any OpenAI-compatible API (Ollama, vLLM, LiteLLM, LM Studio)
- **Streaming responses** — Real-time SSE streaming with automatic Anthropic-to-OpenAI format conversion
- **Secure credential storage** — API keys stored via Grafana's encrypted `secureJsonData`
- **Model abstraction** — Map abstract types (`base` / `large`) to provider-specific models
- **Tool calling** — Full function/tool call support in the request/response model
- **Built-in chat UI** — Chat page accessible from the Grafana sidebar
- **Health checks** — Connection testing from the configuration page
- **OpenAI-compatible API** — Other plugins can consume Owly's `/chat/completions` endpoint

## Requirements

- Grafana **>= 10.4.0**
- Go **>= 1.22** (for building the backend)
- Node.js **>= 20** (for building the frontend)

## Installation

### Option 1: Docker (quickest)

Clone the repo, build, and run with the included Docker Compose setup:

```bash
# Clone
git clone https://github.com/tahopetis/owly.git
cd owly

# Install frontend dependencies and build
npm install
npm run build

# Build the Go backend binary for your platform
mage -v build:linux  # or build:darwin / build:windows

# Start Grafana with the plugin mounted
docker compose up
```

Grafana will be available at **http://localhost:3000** (default credentials: `admin` / `admin`).

### Option 2: Manual install on an existing Grafana instance

#### 1. Build the plugin

```bash
git clone https://github.com/tahopetis/owly.git
cd owly

# Frontend
npm install
npm run build

# Backend (choose your target OS)
mage -v build:linux    # Linux
mage -v build:darwin   # macOS
mage -v build:windows  # Windows
```

#### 2. Copy to the Grafana plugins directory

```bash
cp -r dist/ /var/lib/grafana/plugins/tahopetis-owly-app
```

> The default plugins directory is `/var/lib/grafana/plugins`. If yours is different, check `plugins` in your `grafana.ini` or the `GF_PATHS_PLUGINS` environment variable.

#### 3. Allow the unsigned plugin

Because this is a community/private plugin, Grafana requires explicit approval. Add to your `grafana.ini`:

```ini
[plugins]
allow_loading_unsigned_plugins = tahopetis-owly-app
```

Or set the environment variable:

```bash
GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=tahopetis-owly-app
```

#### 4. Restart Grafana

```bash
sudo systemctl restart grafana-server
# or
docker restart <grafana-container>
```

### Option 3: Development mode

```bash
# Terminal 1 — frontend with hot reload
npm install
npm run dev

# Terminal 2 — backend with auto-rebuild (requires mage)
mage -v build:linux

# Terminal 3 — Grafana
docker compose up
```

## Configuration

1. Navigate to **Administration > Plugins > Owly LLM**
2. Click **Enable**
3. Go to the **Configuration** tab
4. Select your LLM provider:

| Provider | URL | Notes |
|----------|-----|-------|
| **OpenAI** | `https://api.openai.com/v1` | Requires API key |
| **Anthropic** | `https://api.anthropic.com` | Requires API key |
| **Custom** | e.g. `http://localhost:11434/v1` | Any OpenAI-compatible API (Ollama, vLLM, etc.) |

5. Enter your **API key** (stored encrypted in Grafana)
6. Optionally configure **Model Mapping** to set which models map to `base` (fast/cheap) and `large` (capable) abstract types
7. Click **Save settings**, then **Test connection**

### Using with Ollama (local LLM)

```bash
# Start Ollama
ollama serve

# Pull a model
ollama pull llama3
```

In Owly config:
- Provider: **Custom (OpenAI-compatible)**
- API URL: `http://localhost:11434/v1`
- Default Model: `llama3`
- API Key: *(leave empty)*

## Usage

### Chat UI

After configuration, click **Owly > Chat** in the Grafana sidebar to open the built-in chat assistant.

### API for other plugins

Other Grafana plugins can call Owly's backend via the resource proxy:

```
POST /api/plugins/tahopetis-owly-app/resources/chat/completions
GET  /api/plugins/tahopetis-owly-app/resources/models
GET  /api/plugins/tahopetis-owly-app/resources/health
```

#### Non-streaming request

```bash
curl -X POST http://localhost:3000/api/plugins/tahopetis-owly-app/resources/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <grafana-service-account-token>" \
  -d '{
    "model": "large",
    "messages": [
      {"role": "system", "content": "You are a helpful assistant."},
      {"role": "user", "content": "What is PromQL?"}
    ]
  }'
```

#### Streaming request

```bash
curl -N -X POST http://localhost:3000/api/plugins/tahopetis-owly-app/resources/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <grafana-service-account-token>" \
  -d '{
    "model": "large",
    "stream": true,
    "messages": [
      {"role": "user", "content": "Explain rate() in PromQL"}
    ]
  }'
```

#### Frontend SDK (from another Grafana plugin)

```typescript
import { getBackendSrv } from '@grafana/runtime';

// Non-streaming
const response = await getBackendSrv().post(
  '/api/plugins/tahopetis-owly-app/resources/chat/completions',
  {
    model: 'large',
    messages: [{ role: 'user', content: 'Hello' }],
  }
);

// Streaming (using fetch + ReadableStream)
const res = await fetch('/api/plugins/tahopetis-owly-app/resources/chat/completions', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    model: 'large',
    stream: true,
    messages: [{ role: 'user', content: 'Hello' }],
  }),
});
const reader = res.body.getReader();
// ... process SSE chunks
```

## Project Structure

```
owly/
├── pkg/
│   ├── main.go                        # Plugin entry point
│   └── plugin/
│       ├── app.go                     # App instance, health checks
│       ├── provider.go                # LLMProvider interface + factory
│       ├── openai_provider.go         # OpenAI / OpenAI-compatible provider
│       ├── anthropic_provider.go      # Anthropic Messages API provider
│       ├── resources.go               # HTTP resource routes
│       ├── settings.go                # Settings parsing, model mapping
│       └── models.go                  # Request/response types
├── src/
│   ├── module.ts                      # Plugin registration
│   ├── plugin.json                    # Plugin metadata
│   ├── components/
│   │   ├── App.tsx                    # App shell + routing
│   │   ├── AppConfig.tsx              # Configuration page
│   │   ├── ChatPage.tsx               # Chat UI with streaming
│   │   └── ChatMessage.tsx            # Message bubble component
│   ├── llm/
│   │   ├── api.ts                     # LLM client SDK
│   │   ├── types.ts                   # TypeScript type definitions
│   │   └── index.ts                   # Public exports
│   └── img/
│       └── logo.svg                   # Plugin icon
├── provisioning/plugins/owly.yaml     # Auto-enable for development
├── docker-compose.yaml                # Dev environment
├── go.mod
├── Magefile.go
├── package.json
└── tsconfig.json
```

## License

Apache-2.0
