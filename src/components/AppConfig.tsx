import React, { useState, useCallback } from 'react';
import { css } from '@emotion/css';
import { GrafanaTheme2, PluginConfigPageProps, AppPluginMeta, PluginMeta } from '@grafana/data';
import { getBackendSrv } from '@grafana/runtime';
import {
  Alert,
  Button,
  Field,
  FieldSet,
  Input,
  SecretInput,
  Select,
  Switch,
  useStyles2,
  VerticalGroup,
  HorizontalGroup,
  Badge,
} from '@grafana/ui';

interface OwlySettings {
  enabled?: boolean;
  provider?: string;
  openAI?: {
    url?: string;
    organization?: string;
    defaultModel?: string;
  };
  anthropic?: {
    url?: string;
    defaultModel?: string;
  };
  custom?: {
    url?: string;
    defaultModel?: string;
  };
  modelMapping?: {
    base?: string;
    large?: string;
  };
}

const providerOptions = [
  { label: 'OpenAI', value: 'openai', description: 'OpenAI API (GPT-4o, GPT-4, etc.)' },
  { label: 'Anthropic', value: 'anthropic', description: 'Anthropic API (Claude 4, etc.)' },
  {
    label: 'Custom (OpenAI-compatible)',
    value: 'custom',
    description: 'Any OpenAI-compatible API (Ollama, vLLM, LiteLLM, LM Studio, etc.)',
  },
];

export const AppConfig = ({ plugin }: PluginConfigPageProps<AppPluginMeta<OwlySettings>>) => {
  const styles = useStyles2(getStyles);
  const jsonData = plugin.meta.jsonData || {};

  const [enabled, setEnabled] = useState(jsonData.enabled ?? false);
  const [provider, setProvider] = useState(jsonData.provider ?? 'openai');

  // OpenAI settings
  const [openAIUrl, setOpenAIUrl] = useState(jsonData.openAI?.url ?? 'https://api.openai.com/v1');
  const [openAIOrg, setOpenAIOrg] = useState(jsonData.openAI?.organization ?? '');
  const [openAIModel, setOpenAIModel] = useState(jsonData.openAI?.defaultModel ?? 'gpt-4o-mini');
  const [openAIKeySet, setOpenAIKeySet] = useState(Boolean(plugin.meta.secureJsonFields?.openAIApiKey));
  const [openAIKey, setOpenAIKey] = useState('');

  // Anthropic settings
  const [anthropicUrl, setAnthropicUrl] = useState(jsonData.anthropic?.url ?? 'https://api.anthropic.com');
  const [anthropicModel, setAnthropicModel] = useState(
    jsonData.anthropic?.defaultModel ?? 'claude-sonnet-4-5-20250514'
  );
  const [anthropicKeySet, setAnthropicKeySet] = useState(Boolean(plugin.meta.secureJsonFields?.anthropicApiKey));
  const [anthropicKey, setAnthropicKey] = useState('');

  // Custom provider settings
  const [customUrl, setCustomUrl] = useState(jsonData.custom?.url ?? 'http://localhost:11434/v1');
  const [customModel, setCustomModel] = useState(jsonData.custom?.defaultModel ?? '');
  const [customKeySet, setCustomKeySet] = useState(Boolean(plugin.meta.secureJsonFields?.customApiKey));
  const [customKey, setCustomKey] = useState('');

  // Model mapping
  const [baseModel, setBaseModel] = useState(jsonData.modelMapping?.base ?? '');
  const [largeModel, setLargeModel] = useState(jsonData.modelMapping?.large ?? '');

  const [saving, setSaving] = useState(false);
  const [testResult, setTestResult] = useState<{ ok: boolean; message: string } | null>(null);

  const onSave = useCallback(async () => {
    setSaving(true);
    try {
      const newJsonData: OwlySettings = {
        enabled,
        provider,
        openAI: { url: openAIUrl, organization: openAIOrg, defaultModel: openAIModel },
        anthropic: { url: anthropicUrl, defaultModel: anthropicModel },
        custom: { url: customUrl, defaultModel: customModel },
        modelMapping: { base: baseModel, large: largeModel },
      };

      const secureJsonData: Record<string, string> = {};
      if (openAIKey) {
        secureJsonData.openAIApiKey = openAIKey;
      }
      if (anthropicKey) {
        secureJsonData.anthropicApiKey = anthropicKey;
      }
      if (customKey) {
        secureJsonData.customApiKey = customKey;
      }

      await updatePlugin(plugin.meta.id, {
        enabled,
        pinned: true,
        jsonData: newJsonData,
        secureJsonData,
      });

      setTestResult(null);

      if (openAIKey) {
        setOpenAIKeySet(true);
        setOpenAIKey('');
      }
      if (anthropicKey) {
        setAnthropicKeySet(true);
        setAnthropicKey('');
      }
      if (customKey) {
        setCustomKeySet(true);
        setCustomKey('');
      }
    } catch (e) {
      console.error('Failed to save settings', e);
    } finally {
      setSaving(false);
    }
  }, [
    enabled, provider, openAIUrl, openAIOrg, openAIModel, openAIKey,
    anthropicUrl, anthropicModel, anthropicKey,
    customUrl, customModel, customKey,
    baseModel, largeModel, plugin.meta.id,
  ]);

  const onTestConnection = useCallback(async () => {
    setTestResult(null);
    try {
      const resp = await getBackendSrv().get(`/api/plugins/${plugin.meta.id}/health`);
      setTestResult({ ok: resp.status === 'ok', message: resp.message });
    } catch (e: any) {
      setTestResult({ ok: false, message: e?.data?.message || 'Connection test failed' });
    }
  }, [plugin.meta.id]);

  return (
    <div className={styles.container}>
      <FieldSet label="General">
        <Field label="Enable Owly LLM" description="Enable the LLM integration plugin">
          <Switch value={enabled} onChange={(e) => setEnabled(e.currentTarget.checked)} />
        </Field>
        <Field label="LLM Provider" description="Select the LLM provider to use">
          <Select
            options={providerOptions}
            value={provider}
            onChange={(v) => setProvider(v.value ?? 'openai')}
            width={40}
          />
        </Field>
      </FieldSet>

      {provider === 'openai' && (
        <FieldSet label="OpenAI Settings">
          <Field label="API URL" description="The OpenAI API base URL">
            <Input value={openAIUrl} onChange={(e) => setOpenAIUrl(e.currentTarget.value)} width={60} />
          </Field>
          <Field label="API Key" description="Your OpenAI API key (stored securely)">
            <SecretInput
              isConfigured={openAIKeySet}
              value={openAIKey}
              onChange={(e) => setOpenAIKey(e.currentTarget.value)}
              onReset={() => { setOpenAIKeySet(false); setOpenAIKey(''); }}
              width={60}
            />
          </Field>
          <Field label="Organization" description="Optional OpenAI organization ID">
            <Input value={openAIOrg} onChange={(e) => setOpenAIOrg(e.currentTarget.value)} width={40} />
          </Field>
          <Field label="Default Model" description="The default model to use for requests">
            <Input value={openAIModel} onChange={(e) => setOpenAIModel(e.currentTarget.value)} width={40} />
          </Field>
        </FieldSet>
      )}

      {provider === 'anthropic' && (
        <FieldSet label="Anthropic Settings">
          <Field label="API URL" description="The Anthropic API base URL">
            <Input value={anthropicUrl} onChange={(e) => setAnthropicUrl(e.currentTarget.value)} width={60} />
          </Field>
          <Field label="API Key" description="Your Anthropic API key (stored securely)">
            <SecretInput
              isConfigured={anthropicKeySet}
              value={anthropicKey}
              onChange={(e) => setAnthropicKey(e.currentTarget.value)}
              onReset={() => { setAnthropicKeySet(false); setAnthropicKey(''); }}
              width={60}
            />
          </Field>
          <Field label="Default Model" description="The default Anthropic model">
            <Input value={anthropicModel} onChange={(e) => setAnthropicModel(e.currentTarget.value)} width={40} />
          </Field>
        </FieldSet>
      )}

      {provider === 'custom' && (
        <FieldSet label="Custom Provider Settings">
          <Field
            label="API URL"
            description="The OpenAI-compatible API base URL (e.g., http://localhost:11434/v1 for Ollama)"
          >
            <Input value={customUrl} onChange={(e) => setCustomUrl(e.currentTarget.value)} width={60} />
          </Field>
          <Field label="API Key" description="API key (if required by the provider)">
            <SecretInput
              isConfigured={customKeySet}
              value={customKey}
              onChange={(e) => setCustomKey(e.currentTarget.value)}
              onReset={() => { setCustomKeySet(false); setCustomKey(''); }}
              width={60}
            />
          </Field>
          <Field label="Default Model" description="The default model name (e.g., llama3, mistral)">
            <Input value={customModel} onChange={(e) => setCustomModel(e.currentTarget.value)} width={40} />
          </Field>
        </FieldSet>
      )}

      <FieldSet label="Model Mapping">
        <Field label="Base Model" description="Model for simple, fast tasks (e.g., gpt-4o-mini, claude-haiku-4-5-20251001)">
          <Input
            value={baseModel}
            onChange={(e) => setBaseModel(e.currentTarget.value)}
            placeholder="Uses provider default"
            width={40}
          />
        </Field>
        <Field label="Large Model" description="Model for complex tasks (e.g., gpt-4o, claude-sonnet-4-5-20250514)">
          <Input
            value={largeModel}
            onChange={(e) => setLargeModel(e.currentTarget.value)}
            placeholder="Uses provider default"
            width={40}
          />
        </Field>
      </FieldSet>

      <div className={styles.actions}>
        <HorizontalGroup>
          <Button onClick={onSave} disabled={saving}>
            {saving ? 'Saving...' : 'Save settings'}
          </Button>
          <Button variant="secondary" onClick={onTestConnection}>
            Test connection
          </Button>
        </HorizontalGroup>
      </div>

      {testResult && (
        <div className={styles.testResult}>
          <Alert
            title={testResult.ok ? 'Connection successful' : 'Connection failed'}
            severity={testResult.ok ? 'success' : 'error'}
          >
            {testResult.message}
          </Alert>
        </div>
      )}
    </div>
  );
};

async function updatePlugin(pluginId: string, data: any): Promise<PluginMeta> {
  const response = await getBackendSrv().post(`/api/plugins/${pluginId}/settings`, data);
  return response;
}

const getStyles = (theme: GrafanaTheme2) => ({
  container: css`
    max-width: 800px;
  `,
  actions: css`
    margin-top: ${theme.spacing(2)};
    margin-bottom: ${theme.spacing(2)};
  `,
  testResult: css`
    margin-top: ${theme.spacing(2)};
  `,
});
