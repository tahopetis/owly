import React from 'react';
import { css, cx } from '@emotion/css';
import { GrafanaTheme2 } from '@grafana/data';
import { Icon, Spinner, useStyles2 } from '@grafana/ui';

export interface ChatMessageData {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp: Date;
  isStreaming?: boolean;
}

interface ChatMessageProps {
  message: ChatMessageData;
}

export const ChatMessage: React.FC<ChatMessageProps> = ({ message }) => {
  const styles = useStyles2(getStyles);

  const isUser = message.role === 'user';
  const isAssistant = message.role === 'assistant';

  return (
    <div className={cx(styles.messageRow, isUser && styles.userRow)}>
      <div className={cx(styles.avatar, isUser ? styles.userAvatar : styles.assistantAvatar)}>
        <Icon name={isUser ? 'user' : 'gf-ml'} size="lg" />
      </div>
      <div className={cx(styles.bubble, isUser ? styles.userBubble : styles.assistantBubble)}>
        <div className={styles.roleLabel}>{isUser ? 'You' : 'Owly'}</div>
        <div className={styles.content}>
          {message.content}
          {message.isStreaming && <Spinner className={styles.cursor} inline size={12} />}
        </div>
      </div>
    </div>
  );
};

const getStyles = (theme: GrafanaTheme2) => ({
  messageRow: css`
    display: flex;
    gap: ${theme.spacing(1.5)};
    margin-bottom: ${theme.spacing(2)};
    align-items: flex-start;
  `,
  userRow: css`
    flex-direction: row-reverse;
  `,
  avatar: css`
    flex-shrink: 0;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  `,
  userAvatar: css`
    background-color: ${theme.colors.primary.main};
    color: ${theme.colors.primary.contrastText};
  `,
  assistantAvatar: css`
    background-color: ${theme.colors.secondary.main};
    color: ${theme.colors.secondary.contrastText};
  `,
  bubble: css`
    max-width: 75%;
    padding: ${theme.spacing(1.5)} ${theme.spacing(2)};
    border-radius: ${theme.shape.radius.default};
    line-height: 1.6;
    white-space: pre-wrap;
    word-break: break-word;
  `,
  userBubble: css`
    background-color: ${theme.colors.primary.transparent};
    border: 1px solid ${theme.colors.primary.border};
  `,
  assistantBubble: css`
    background-color: ${theme.colors.background.secondary};
    border: 1px solid ${theme.colors.border.weak};
  `,
  roleLabel: css`
    font-size: ${theme.typography.bodySmall.fontSize};
    font-weight: ${theme.typography.fontWeightMedium};
    color: ${theme.colors.text.secondary};
    margin-bottom: ${theme.spacing(0.5)};
  `,
  content: css`
    font-size: ${theme.typography.body.fontSize};
    color: ${theme.colors.text.primary};
  `,
  cursor: css`
    margin-left: ${theme.spacing(0.5)};
  `,
});
