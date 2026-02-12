import React, { useState, useCallback, useRef, useEffect } from 'react';
import { css } from '@emotion/css';
import { GrafanaTheme2, AppRootProps } from '@grafana/data';
import { Alert, Button, Icon, Input, useStyles2, VerticalGroup } from '@grafana/ui';
import { useAsync } from 'react-use';
import { scan } from 'rxjs/operators';
import { Subscription } from 'rxjs';

import * as llm from '../llm';
import { ChatMessage, ChatMessageData } from './ChatMessage';

let messageIdCounter = 0;
function nextId(): string {
  return `msg-${++messageIdCounter}`;
}

export const ChatPage: React.FC<AppRootProps> = () => {
  const styles = useStyles2(getStyles);

  const [messages, setMessages] = useState<ChatMessageData[]>([]);
  const [input, setInput] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const subscriptionRef = useRef<Subscription | null>(null);

  // Check if Owly is enabled
  const { value: isEnabled, loading: checkingEnabled } = useAsync(() => llm.enabled(), []);

  // Scroll to bottom when messages change
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  // Cleanup subscription on unmount
  useEffect(() => {
    return () => {
      subscriptionRef.current?.unsubscribe();
    };
  }, []);

  const handleSend = useCallback(async () => {
    const trimmed = input.trim();
    if (!trimmed || isLoading) {
      return;
    }

    setInput('');
    setIsLoading(true);

    // Add user message
    const userMsg: ChatMessageData = {
      id: nextId(),
      role: 'user',
      content: trimmed,
      timestamp: new Date(),
    };

    const assistantMsg: ChatMessageData = {
      id: nextId(),
      role: 'assistant',
      content: '',
      timestamp: new Date(),
      isStreaming: true,
    };

    setMessages((prev) => [...prev, userMsg, assistantMsg]);

    // Build conversation history for the API
    const allMessages = [...messages, userMsg];
    const apiMessages: llm.ChatMessage[] = [
      {
        role: 'system',
        content:
          'You are Owly, an AI assistant for Grafana. You help users with observability, monitoring, dashboards, PromQL queries, alerting, and data analysis. Be concise and helpful.',
      },
      ...allMessages.map((m) => ({
        role: m.role as 'user' | 'assistant',
        content: m.content,
      })),
    ];

    try {
      // Use streaming for a better UX
      const stream = llm.streamChatCompletions({
        model: llm.Model.LARGE,
        messages: apiMessages,
      }).pipe(scan((acc, delta) => acc + delta, ''));

      subscriptionRef.current = stream.subscribe({
        next: (accumulated) => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === assistantMsg.id ? { ...m, content: accumulated } : m
            )
          );
        },
        error: (err) => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === assistantMsg.id
                ? { ...m, content: `Error: ${err.message}`, isStreaming: false }
                : m
            )
          );
          setIsLoading(false);
        },
        complete: () => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === assistantMsg.id ? { ...m, isStreaming: false } : m
            )
          );
          setIsLoading(false);
        },
      });
    } catch (err: any) {
      setMessages((prev) =>
        prev.map((m) =>
          m.id === assistantMsg.id
            ? { ...m, content: `Error: ${err.message}`, isStreaming: false }
            : m
        )
      );
      setIsLoading(false);
    }
  }, [input, isLoading, messages]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        handleSend();
      }
    },
    [handleSend]
  );

  const handleClear = useCallback(() => {
    subscriptionRef.current?.unsubscribe();
    setMessages([]);
    setIsLoading(false);
  }, []);

  if (checkingEnabled) {
    return <div className={styles.container}>Loading...</div>;
  }

  if (!isEnabled) {
    return (
      <div className={styles.container}>
        <Alert title="Owly LLM not configured" severity="warning">
          Please configure an LLM provider in the{' '}
          <a href="/plugins/tahopetis-owly-app">plugin settings</a> to start using Owly.
        </Alert>
      </div>
    );
  }

  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h2 className={styles.title}>Owly Assistant</h2>
        {messages.length > 0 && (
          <Button variant="secondary" size="sm" onClick={handleClear} icon="trash-alt">
            Clear
          </Button>
        )}
      </div>

      <div className={styles.messagesContainer}>
        {messages.length === 0 && (
          <div className={styles.emptyState}>
            <Icon name="gf-ml" size="xxxl" className={styles.emptyIcon} />
            <h3>Welcome to Owly</h3>
            <p>Ask me anything about your Grafana dashboards, PromQL queries, alerting, or observability.</p>
          </div>
        )}

        {messages.map((msg) => (
          <ChatMessage key={msg.id} message={msg} />
        ))}
        <div ref={messagesEndRef} />
      </div>

      <div className={styles.inputContainer}>
        <div className={styles.inputRow}>
          <Input
            value={input}
            onChange={(e) => setInput(e.currentTarget.value)}
            onKeyDown={handleKeyDown}
            placeholder="Ask Owly a question..."
            disabled={isLoading}
            className={styles.input}
          />
          <Button onClick={handleSend} disabled={isLoading || !input.trim()} icon="arrow-right">
            Send
          </Button>
        </div>
      </div>
    </div>
  );
};

const getStyles = (theme: GrafanaTheme2) => ({
  container: css`
    display: flex;
    flex-direction: column;
    height: calc(100vh - 120px);
    max-width: 900px;
    margin: 0 auto;
    padding: ${theme.spacing(2)};
  `,
  header: css`
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: ${theme.spacing(2)};
    flex-shrink: 0;
  `,
  title: css`
    margin: 0;
    color: ${theme.colors.text.primary};
  `,
  messagesContainer: css`
    flex: 1;
    overflow-y: auto;
    padding: ${theme.spacing(2)} 0;
    min-height: 0;
  `,
  emptyState: css`
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    text-align: center;
    color: ${theme.colors.text.secondary};
    gap: ${theme.spacing(1)};
  `,
  emptyIcon: css`
    color: ${theme.colors.text.disabled};
    margin-bottom: ${theme.spacing(2)};
  `,
  inputContainer: css`
    flex-shrink: 0;
    padding-top: ${theme.spacing(2)};
    border-top: 1px solid ${theme.colors.border.weak};
  `,
  inputRow: css`
    display: flex;
    gap: ${theme.spacing(1)};
  `,
  input: css`
    flex: 1;
  `,
});
