import { Button, Card, Form, FormLayout, Text, TextField } from '@shopify/polaris';
import { useCallback, useState } from 'react';
import { extractProduct } from '../api/client';
import type { ProductData } from '../api/types';

interface Props {
  onExtracted: (product: ProductData) => void;
}

export default function ProductInput({ onExtracted }: Props) {
  const [url, setUrl] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = useCallback(async () => {
    if (!url.trim()) {
      setError('Please enter a product URL');
      return;
    }
    setError('');
    setLoading(true);
    try {
      const product = await extractProduct(url.trim());
      onExtracted(product);
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : 'Extraction failed';
      setError(msg);
    } finally {
      setLoading(false);
    }
  }, [url, onExtracted]);

  return (
    <Card>
      <Text as="h2" variant="headingMd">
        Enter Product URL
      </Text>
      <div style={{ marginTop: '16px' }}>
        <Text as="p" variant="bodyMd" tone="subdued">
          Paste a product URL from Amazon, AliExpress, or any supported source. The AI will
          automatically extract the product data.
        </Text>
      </div>
      <div style={{ marginTop: '20px' }}>
        <Form onSubmit={handleSubmit}>
          <FormLayout>
            <TextField
              label="Product URL"
              type="url"
              value={url}
              onChange={setUrl}
              placeholder="https://www.amazon.com/dp/..."
              error={error}
              autoComplete="off"
              connectedRight={
                <Button submit loading={loading} variant="primary">
                  Extract
                </Button>
              }
            />
          </FormLayout>
        </Form>
      </div>
    </Card>
  );
}
