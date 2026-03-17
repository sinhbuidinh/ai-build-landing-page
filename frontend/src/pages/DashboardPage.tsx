import {
  Badge,
  Button,
  Card,
  EmptyState,
  InlineStack,
  Layout,
  Page,
  ResourceItem,
  ResourceList,
  Text,
  Thumbnail,
} from '@shopify/polaris';
import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { deletePage, listPages } from '../api/client';
import type { Page as PageModel } from '../api/types';

function statusBadge(status: PageModel['status']) {
  if (status === 'deployed') return <Badge tone="success">Deployed</Badge>;
  if (status === 'generated') return <Badge tone="info">Generated</Badge>;
  return <Badge>Draft</Badge>;
}

export default function DashboardPage() {
  const navigate = useNavigate();
  const [pages, setPages] = useState<PageModel[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listPages();
      setPages(data ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  const handleDelete = useCallback(async (id: string) => {
    await deletePage(id);
    setPages((prev) => prev.filter((p) => p.id !== id));
  }, []);

  return (
    <Page
      title="Landing Pages"
      primaryAction={
        <Button variant="primary" onClick={() => navigate('/builder')}>
          Create New Page
        </Button>
      }
    >
      <Layout>
        <Layout.Section>
          <Card padding="0">
            {pages.length === 0 && !loading ? (
              <EmptyState
                heading="No landing pages yet"
                action={{ content: 'Create your first page', onAction: () => navigate('/builder') }}
                image="https://cdn.shopify.com/s/files/1/0262/4071/2726/files/emptystate-files.png"
              >
                <Text as="p" variant="bodyMd">
                  Extract a product URL and let AI build a landing page in seconds.
                </Text>
              </EmptyState>
            ) : (
              <ResourceList
                loading={loading}
                items={pages}
                renderItem={(page) => (
                  <ResourceItem
                    id={page.id}
                    onClick={() => navigate(`/editor/${page.id}`)}
                    media={
                      <Thumbnail
                        source={page.product_data?.images?.[0] ?? 'https://burst.shopifycdn.com/photos/black-leather-choker-necklace_373x@2x.jpg'}
                        alt={page.title}
                        size="medium"
                      />
                    }
                    shortcutActions={[
                      { content: 'Edit', onAction: () => navigate(`/editor/${page.id}`) },
                      ...(page.deploy_url
                        ? [{ content: 'View Live', url: page.deploy_url, external: true }]
                        : []),
                      { content: 'Delete', onAction: () => handleDelete(page.id) },
                    ]}
                  >
                    <InlineStack gap="300" align="start" blockAlign="center">
                      <Text as="span" variant="bodyMd" fontWeight="semibold">
                        {page.title}
                      </Text>
                      {statusBadge(page.status)}
                    </InlineStack>
                    <Text as="p" variant="bodySm" tone="subdued">
                      {new Date(page.created_at).toLocaleDateString()}
                      {page.deploy_url && ` · ${page.deploy_url}`}
                    </Text>
                  </ResourceItem>
                )}
              />
            )}
          </Card>
        </Layout.Section>
      </Layout>
    </Page>
  );
}
