import {
  BlockStack,
  Button,
  Divider,
  InlineStack,
  Text,
  TextField,
} from '@shopify/polaris';
import { useCallback, useEffect, useState } from 'react';

interface Props {
  selector: string;
  outerHTML: string;
  loading: boolean;
  onAIEdit: (selector: string, prompt: string) => void;
  onManualEdit: (html: string) => void;
  onDeselect: () => void;
}

export default function ElementEditor({ selector, outerHTML, loading, onAIEdit, onManualEdit, onDeselect }: Props) {
  const [prompt, setPrompt] = useState('');
  const [manualHTML, setManualHTML] = useState(outerHTML);
  const [tab, setTab] = useState<'ai' | 'manual'>('ai');

  useEffect(() => {
    setManualHTML(outerHTML);
  }, [outerHTML]);

  const handleAIEdit = useCallback(() => {
    if (!prompt.trim()) return;
    onAIEdit(selector, prompt.trim());
    setPrompt('');
  }, [selector, prompt, onAIEdit]);

  const handleManualSave = useCallback(() => {
    onManualEdit(manualHTML);
  }, [manualHTML, onManualEdit]);

  return (
    <div
      style={{
        width: '320px',
        height: '100%',
        background: '#fff',
        borderLeft: '1px solid #e5e7eb',
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
      }}
    >
      {/* Header */}
      <div style={{ padding: '14px 16px', borderBottom: '1px solid #e5e7eb' }}>
        <InlineStack align="space-between" blockAlign="center">
          <Text as="h3" variant="headingSm">Element Editor</Text>
          <Button size="micro" onClick={onDeselect}>✕</Button>
        </InlineStack>
        <div style={{ marginTop: '6px' }}>
          <Text as="p" variant="bodySm" tone="subdued" breakWord>
            <code style={{ fontSize: '11px', background: '#f5f5f5', padding: '2px 4px', borderRadius: '4px' }}>
              {selector}
            </code>
          </Text>
        </div>
      </div>

      {/* Tab switcher */}
      <div style={{ display: 'flex', borderBottom: '1px solid #e5e7eb' }}>
        {(['ai', 'manual'] as const).map((t) => (
          <button
            key={t}
            onClick={() => setTab(t)}
            style={{
              flex: 1, padding: '10px', fontSize: '13px', fontWeight: 600,
              border: 'none', background: 'none', cursor: 'pointer',
              borderBottom: tab === t ? '2px solid #6366f1' : '2px solid transparent',
              color: tab === t ? '#6366f1' : '#6b7280',
            }}
          >
            {t === 'ai' ? 'AI Edit' : 'Manual'}
          </button>
        ))}
      </div>

      {/* Content */}
      <div style={{ flex: 1, padding: '16px', overflowY: 'auto' }}>
        <BlockStack gap="300">
          {tab === 'ai' ? (
            <>
              <Text as="p" variant="bodySm" tone="subdued">
                Describe how to change this element. AI will update only this component.
              </Text>
              <TextField
                label="AI Prompt"
                labelHidden
                value={prompt}
                onChange={setPrompt}
                placeholder="e.g. 'Change text to bold red' or 'Add a discount badge'"
                multiline={4}
                autoComplete="off"
                disabled={loading}
              />
              <Button
                variant="primary"
                fullWidth
                loading={loading}
                disabled={!prompt.trim()}
                onClick={handleAIEdit}
              >
                Apply AI Edit
              </Button>
            </>
          ) : (
            <>
              <Text as="p" variant="bodySm" tone="subdued">
                Directly edit the HTML of this element.
              </Text>
              <TextField
                label="HTML"
                labelHidden
                value={manualHTML}
                onChange={setManualHTML}
                multiline={10}
                autoComplete="off"
                monospaced
              />
              <Button
                variant="primary"
                fullWidth
                disabled={loading}
                onClick={handleManualSave}
              >
                Save Changes
              </Button>
            </>
          )}
        </BlockStack>
      </div>

      <Divider />
      <div style={{ padding: '12px 16px' }}>
        <Text as="p" variant="bodySm" tone="subdued">
          Click another element on the preview to change selection.
        </Text>
      </div>
    </div>
  );
}
