import { Banner, Button, InlineStack, Link, Text } from '@shopify/polaris';
import { useCallback, useState } from 'react';
import { deployPage } from '../api/client';

interface Props {
  pageId: string;
  currentDeployUrl?: string;
  onDeployed: (url: string) => void;
}

export default function DeployButton({ pageId, currentDeployUrl, onDeployed }: Props) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [deployedUrl, setDeployedUrl] = useState(currentDeployUrl ?? '');

  const handleDeploy = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const result = await deployPage(pageId);
      setDeployedUrl(result.url);
      onDeployed(result.url);
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : 'Deploy failed';
      setError(msg);
    } finally {
      setLoading(false);
    }
  }, [pageId, onDeployed]);

  return (
    <div style={{ padding: '12px 16px', borderTop: '1px solid #e5e7eb', background: '#fff' }}>
      {deployedUrl ? (
        <Banner tone="success">
          <InlineStack gap="200" blockAlign="center">
            <Text as="span" variant="bodyMd" fontWeight="semibold">
              Live at:
            </Text>
            <Link url={deployedUrl} target="_blank" removeUnderline>
              {deployedUrl}
            </Link>
            <Button size="slim" onClick={handleDeploy} loading={loading}>
              Redeploy
            </Button>
          </InlineStack>
        </Banner>
      ) : (
        <InlineStack gap="300" align="end" blockAlign="center">
          {error && (
            <Text as="span" variant="bodySm" tone="critical">{error}</Text>
          )}
          <Button variant="primary" loading={loading} onClick={handleDeploy} size="slim">
            Deploy Page
          </Button>
        </InlineStack>
      )}
    </div>
  );
}
