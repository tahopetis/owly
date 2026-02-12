import { getBackendSrv } from '@grafana/runtime';
import { Observable } from 'rxjs';

import {
  ChatCompletionRequest,
  ChatCompletionResponse,
  ChatCompletionStreamChunk,
  HealthResponse,
  ModelInfo,
} from './types';

const PLUGIN_ID = 'tahopetis-owly-app';
const RESOURCE_BASE = `/api/plugins/${PLUGIN_ID}/resources`;

/**
 * Check if the Owly LLM plugin is enabled and configured.
 */
export async function enabled(): Promise<boolean> {
  try {
    const resp: HealthResponse = await getBackendSrv().get(`${RESOURCE_BASE}/health`);
    return resp.configured === true;
  } catch {
    return false;
  }
}

/**
 * List available models from the configured LLM provider.
 */
export async function listModels(): Promise<ModelInfo[]> {
  const resp = await getBackendSrv().get(`${RESOURCE_BASE}/models`);
  return resp.data ?? [];
}

/**
 * Perform a non-streaming chat completion.
 */
export async function chatCompletions(req: ChatCompletionRequest): Promise<ChatCompletionResponse> {
  return getBackendSrv().post(`${RESOURCE_BASE}/chat/completions`, {
    ...req,
    stream: false,
  });
}

/**
 * Perform a streaming chat completion.
 * Returns an Observable that emits content delta strings as they arrive.
 */
export function streamChatCompletions(req: ChatCompletionRequest): Observable<string> {
  return new Observable<string>((subscriber) => {
    const controller = new AbortController();

    (async () => {
      try {
        const response = await fetch(`${RESOURCE_BASE}/chat/completions`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({ ...req, stream: true }),
          signal: controller.signal,
        });

        if (!response.ok) {
          const errorBody = await response.text();
          subscriber.error(new Error(`Stream request failed (${response.status}): ${errorBody}`));
          return;
        }

        const reader = response.body?.getReader();
        if (!reader) {
          subscriber.error(new Error('No response body'));
          return;
        }

        const decoder = new TextDecoder();
        let buffer = '';

        while (true) {
          const { done, value } = await reader.read();
          if (done) {
            break;
          }

          buffer += decoder.decode(value, { stream: true });
          const lines = buffer.split('\n');
          // Keep the last incomplete line in the buffer
          buffer = lines.pop() ?? '';

          for (const line of lines) {
            const trimmed = line.trim();
            if (!trimmed || !trimmed.startsWith('data: ')) {
              continue;
            }

            const data = trimmed.slice(6);
            if (data === '[DONE]') {
              subscriber.complete();
              return;
            }

            try {
              const chunk: ChatCompletionStreamChunk = JSON.parse(data);
              const content = chunk.choices?.[0]?.delta?.content;
              if (content) {
                subscriber.next(content);
              }
            } catch {
              // Skip malformed chunks
            }
          }
        }

        subscriber.complete();
      } catch (err: any) {
        if (err.name !== 'AbortError') {
          subscriber.error(err);
        }
      }
    })();

    // Cleanup: abort the fetch on unsubscribe
    return () => {
      controller.abort();
    };
  });
}
