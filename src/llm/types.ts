/** Chat message role */
export type Role = 'system' | 'user' | 'assistant' | 'tool';

/** A single chat message */
export interface ChatMessage {
  role: Role;
  content: string;
  name?: string;
  tool_calls?: ToolCall[];
  tool_call_id?: string;
}

/** Tool call returned by the LLM */
export interface ToolCall {
  id: string;
  type: 'function';
  function: {
    name: string;
    arguments: string;
  };
}

/** Tool definition for function calling */
export interface Tool {
  type: 'function';
  function: {
    name: string;
    description?: string;
    parameters?: Record<string, unknown>;
  };
}

/** Chat completion request */
export interface ChatCompletionRequest {
  model?: string;
  messages: ChatMessage[];
  temperature?: number;
  max_tokens?: number;
  stream?: boolean;
  tools?: Tool[];
  top_p?: number;
  stop?: string[];
}

/** A single choice in a completion response */
export interface ChatCompletionChoice {
  index: number;
  message: ChatMessage;
  finish_reason: string;
}

/** Token usage info */
export interface Usage {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

/** Chat completion response */
export interface ChatCompletionResponse {
  id: string;
  object: string;
  created: number;
  model: string;
  choices: ChatCompletionChoice[];
  usage?: Usage;
}

/** A chunk from a streaming response */
export interface ChatCompletionStreamChunk {
  id: string;
  object: string;
  created: number;
  model: string;
  choices: Array<{
    index: number;
    delta: {
      role?: string;
      content?: string;
      tool_calls?: ToolCall[];
    };
    finish_reason: string | null;
  }>;
}

/** Model info from the /models endpoint */
export interface ModelInfo {
  id: string;
  object: string;
  owned_by: string;
}

/** Abstract model types */
export enum Model {
  BASE = 'base',
  LARGE = 'large',
}

/** Health check response */
export interface HealthResponse {
  status: string;
  provider?: string;
  configured: boolean;
}
