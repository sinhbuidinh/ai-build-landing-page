import axios from 'axios';
import type { Page, PageCostSummary, ProductData, RecommendResponse, Template, UsageMetadata } from './types';

const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const api = axios.create({ baseURL: BASE_URL });

// Products
export const extractProduct = (url: string) =>
  api.post<ProductData>('/api/products/extract', { url }).then((r) => r.data);

export const getProduct = (id: string) =>
  api.get<ProductData>(`/api/products/${id}`).then((r) => r.data);

// Templates
export const listTemplates = () =>
  api.get<Template[]>('/api/templates').then((r) => r.data);

export const recommendTemplates = (product: ProductData) =>
  api.post<RecommendResponse>('/api/templates/recommend', product).then((r) => r.data);

// Pages
export const listPages = () =>
  api.get<Page[]>('/api/pages').then((r) => r.data);

export const getPage = (id: string) =>
  api.get<Page>(`/api/pages/${id}`).then((r) => r.data);

export const deletePage = (id: string) =>
  api.delete(`/api/pages/${id}`);

export const updatePageElementDirect = (id: string, html: string) =>
  api.put<{ status: string }>(`/api/pages/${id}/element`, { html }).then((r) => r.data);

export const deployPage = (id: string) =>
  api.post<{ url: string }>(`/api/pages/${id}/deploy`).then((r) => r.data);

export const getPageCosts = (id: string) =>
  api.get<PageCostSummary>(`/api/pages/${id}/costs`).then((r) => r.data);

// SSE helpers — returns an EventSource-like object via fetch so we can POST

export function generatePageStream(
  productId: string,
  templateId: string,
  onChunk: (html: string) => void,
  onDone: (pageId: string, usage?: UsageMetadata) => void,
  onError: (msg: string) => void,
  signal?: AbortSignal,
) {
  return fetchSSE(
    `${BASE_URL}/api/pages/generate`,
    { method: 'POST', body: JSON.stringify({ product_id: productId, template_id: templateId }) },
    onChunk,
    (data) => {
      const d = JSON.parse(data);
      onDone(d.page_id, d.usage ?? undefined);
    },
    onError,
    signal,
  );
}

export function editGlobalStream(
  pageId: string,
  prompt: string,
  onChunk: (html: string) => void,
  onDone: (usage?: UsageMetadata) => void,
  onError: (msg: string) => void,
  signal?: AbortSignal,
) {
  return fetchSSE(
    `${BASE_URL}/api/pages/${pageId}/edit/global`,
    { method: 'POST', body: JSON.stringify({ prompt }) },
    onChunk,
    (data) => {
      const d = JSON.parse(data);
      onDone(d.usage ?? undefined);
    },
    onError,
    signal,
  );
}

export function editElementStream(
  pageId: string,
  selector: string,
  prompt: string,
  onChunk: (html: string) => void,
  onDone: (usage?: UsageMetadata) => void,
  onError: (msg: string) => void,
  signal?: AbortSignal,
) {
  return fetchSSE(
    `${BASE_URL}/api/pages/${pageId}/edit/element`,
    { method: 'POST', body: JSON.stringify({ selector, prompt }) },
    onChunk,
    (data) => {
      const d = JSON.parse(data);
      onDone(d.usage ?? undefined);
    },
    onError,
    signal,
  );
}

async function fetchSSE(
  url: string,
  init: RequestInit,
  onChunk: (text: string) => void,
  onDone: (data: string) => void,
  onError: (msg: string) => void,
  signal?: AbortSignal,
) {
  try {
    const response = await fetch(url, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...(init.headers as Record<string, string>) },
      signal,
    });

    if (!response.ok || !response.body) {
      onError(`HTTP ${response.status}`);
      return;
    }

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';

    while (true) {
      const { done, value } = await reader.read();
      if (done) break;

      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop() ?? '';

      let currentEvent = '';
      for (const line of lines) {
        if (line.startsWith('event:')) {
          currentEvent = line.slice(6).trim();
        } else if (line.startsWith('data:')) {
          const data = line.slice(5).trim();
          if (currentEvent === 'chunk') {
            try {
              onChunk(JSON.parse(`"${data}"`));
            } catch {
              onChunk(data);
            }
          } else if (currentEvent === 'done') {
            onDone(data);
          } else if (currentEvent === 'error') {
            onError(data);
          }
          currentEvent = '';
        }
      }
    }
  } catch (err: unknown) {
    if (err instanceof Error && err.name !== 'AbortError') {
      onError(err.message);
    }
  }
}
