import { Badge, BlockStack, Button, Card, InlineGrid, InlineStack, Text } from '@shopify/polaris';
import type { RankedTemplate, Template } from '../api/types';

interface Props {
  templates: Template[];
  rankedTemplates: RankedTemplate[];
  selected: Template | null;
  onSelect: (t: Template) => void;
}

const THUMBNAIL_COLORS: Record<string, string> = {
  minimal: '#f8f8f8',
  hero: '#0a0a0a',
  showcase: '#f0f0ff',
};

const THUMBNAIL_TEXT_COLORS: Record<string, string> = {
  minimal: '#333',
  hero: '#fff',
  showcase: '#333',
};

function TemplateThumbnail({ template }: { template: Template }) {
  const bg = THUMBNAIL_COLORS[template.id] || '#f5f5f5';
  const color = THUMBNAIL_TEXT_COLORS[template.id] || '#333';
  return (
    <div
      style={{
        width: '100%',
        aspectRatio: '16/9',
        background: bg,
        borderRadius: '8px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        color,
        fontSize: '14px',
        fontWeight: 600,
        letterSpacing: '0.05em',
        textTransform: 'uppercase',
        border: `1px solid ${bg === '#0a0a0a' ? '#333' : '#e5e7eb'}`,
      }}
    >
      {template.name}
    </div>
  );
}

export default function TemplateGallery({ templates, rankedTemplates, selected, onSelect }: Props) {
  const rankMap = new Map(rankedTemplates.map((r) => [r.Template.id, r]));
  const sortedTemplates = [...templates].sort((a, b) => {
    const ra = rankMap.get(a.id)?.Score ?? 0;
    const rb = rankMap.get(b.id)?.Score ?? 0;
    return rb - ra;
  });

  return (
    <Card>
      <BlockStack gap="400">
        <Text as="h2" variant="headingMd">
          Choose a Template
        </Text>
        {rankedTemplates.length > 0 && (
          <Text as="p" variant="bodyMd" tone="subdued">
            Templates are sorted by AI recommendation based on your product.
          </Text>
        )}
        <InlineGrid columns={{ xs: 1, sm: 2, md: 3 }} gap="400">
          {sortedTemplates.map((t) => {
            const rank = rankMap.get(t.id);
            const isSelected = selected?.id === t.id;
            return (
              <div
                key={t.id}
                onClick={() => onSelect(t)}
                style={{
                  cursor: 'pointer',
                  borderRadius: '12px',
                  border: isSelected ? '2px solid #6366f1' : '2px solid transparent',
                  overflow: 'hidden',
                  transition: 'border-color 0.15s, box-shadow 0.15s',
                  boxShadow: isSelected ? '0 0 0 3px rgba(99,102,241,0.2)' : '0 1px 4px rgba(0,0,0,0.08)',
                }}
              >
                <TemplateThumbnail template={t} />
                <div style={{ padding: '12px 14px 14px' }}>
                  <InlineStack align="space-between" blockAlign="center">
                    <Text as="span" variant="bodyMd" fontWeight="semibold">
                      {t.name}
                    </Text>
                    {rank && rank.Score >= 70 && (
                      <Badge tone="success">AI Pick</Badge>
                    )}
                  </InlineStack>
                  <Text as="p" variant="bodySm" tone="subdued">
                    {t.description}
                  </Text>
                  {rank?.Reason && (
                    <div style={{ marginTop: '6px' }}>
                      <Text as="p" variant="bodySm" tone="magic">
                        {rank.Reason}
                      </Text>
                    </div>
                  )}
                  <div style={{ marginTop: '10px' }}>
                    <Button
                      size="slim"
                      variant={isSelected ? 'primary' : 'secondary'}
                      onClick={() => onSelect(t)}
                    >
                      {isSelected ? 'Selected' : 'Select'}
                    </Button>
                  </div>
                </div>
              </div>
            );
          })}
        </InlineGrid>
      </BlockStack>
    </Card>
  );
}
