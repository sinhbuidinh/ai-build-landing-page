import { useCallback, useEffect, useRef } from 'react';
import { BRIDGE_SCRIPT } from './previewBridge';

interface Props {
  html: string;
  onElementSelected?: (selector: string, outerHTML: string) => void;
  interactive?: boolean;
}

export default function PagePreview({ html, onElementSelected, interactive = false }: Props) {
  const iframeRef = useRef<HTMLIFrameElement>(null);

  const injectBridge = useCallback(() => {
    const iframe = iframeRef.current;
    if (!iframe || !interactive) return;
    try {
      const doc = iframe.contentDocument;
      if (!doc) return;
      const script = doc.createElement('script');
      script.textContent = BRIDGE_SCRIPT;
      doc.body?.appendChild(script);
    } catch {
      // cross-origin frame - won't happen for srcDoc
    }
  }, [interactive]);

  // Rebuild the iframe content whenever html changes
  useEffect(() => {
    const iframe = iframeRef.current;
    if (!iframe) return;

    // Write HTML into the iframe via srcDoc
    const enriched = interactive
      ? html.replace('</body>', `<script>${BRIDGE_SCRIPT}</script></body>`)
      : html;

    iframe.srcdoc = enriched;
    iframe.onload = injectBridge;
  }, [html, interactive, injectBridge]);

  // Listen for postMessage from the bridge
  useEffect(() => {
    if (!interactive) return;
    const handler = (e: MessageEvent) => {
      if (e.data?.type === 'ELEMENT_SELECTED') {
        onElementSelected?.(e.data.selector, e.data.outerHTML);
      }
    };
    window.addEventListener('message', handler);
    return () => window.removeEventListener('message', handler);
  }, [interactive, onElementSelected]);

  return (
    <iframe
      ref={iframeRef}
      title="Page Preview"
      sandbox="allow-scripts allow-same-origin"
      style={{
        width: '100%',
        height: '100%',
        border: 'none',
        borderRadius: '8px',
        background: '#fff',
      }}
    />
  );
}
