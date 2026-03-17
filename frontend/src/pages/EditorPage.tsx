import {
  Banner,
  Button,
  InlineStack,
  SkeletonPage,
  Spinner,
  Text,
  Tooltip,
} from "@shopify/polaris";
import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import {
  editElementStream,
  editGlobalStream,
  getPage,
  getPageCosts,
  updatePageElementDirect,
} from "../api/client";
import type { Page, PageCostSummary } from "../api/types";
import DeployButton from "../components/DeployButton";
import ElementEditor from "../components/ElementEditor";
import GlobalPromptBar from "../components/GlobalPromptBar";
import PagePreview from "../components/PagePreview/PagePreview";
import CostBadge from "../components/CostBadge";

export default function EditorPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [page, setPage] = useState<Page | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // Streaming state
  const [isStreaming, setIsStreaming] = useState(false);
  const [streamedHTML, setStreamedHTML] = useState("");
  const abortRef = useRef<AbortController | null>(null);

  // Cost tracking — loaded from backend, persisted across sessions
  const [costSummary, setCostSummary] = useState<PageCostSummary | null>(null);
  const [showCosts, setShowCosts] = useState(false);

  const refreshCosts = useCallback(() => {
    if (!id) return;
    getPageCosts(id).then(setCostSummary).catch(() => {});
  }, [id]);

  // Element editor state
  const [selectedSelector, setSelectedSelector] = useState<string | null>(null);
  const [selectedOuterHTML, setSelectedOuterHTML] = useState("");

  const currentHTML = isStreaming ? streamedHTML : (page?.html ?? "");

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    Promise.all([
      getPage(id),
      getPageCosts(id),
    ])
      .then(([p, costs]) => {
        setPage(p);
        setStreamedHTML(p.html);
        setCostSummary(costs);
      })
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [id]);

  const handleGlobalEdit = useCallback(
    (prompt: string) => {
      if (!id || !page) return;
      abortRef.current?.abort();
      abortRef.current = new AbortController();

      setIsStreaming(true);
      setStreamedHTML("");
      setSelectedSelector(null);

      editGlobalStream(
        id,
        prompt,
        (chunk) => setStreamedHTML((prev) => prev + chunk),
        () => {
          setIsStreaming(false);
          getPage(id).then(setPage).catch(() => {});
          refreshCosts();
        },
        (msg) => {
          setIsStreaming(false);
          setError(msg);
        },
        abortRef.current.signal,
      );
    },
    [id, page, refreshCosts],
  );

  const handleElementAIEdit = useCallback(
    (selector: string, prompt: string) => {
      if (!id || !page) return;
      abortRef.current?.abort();
      abortRef.current = new AbortController();

      setIsStreaming(true);
      setStreamedHTML("");
      setSelectedSelector(null);

      editElementStream(
        id,
        selector,
        prompt,
        (chunk) => setStreamedHTML((prev) => prev + chunk),
        () => {
          setIsStreaming(false);
          getPage(id).then(setPage).catch(() => {});
          refreshCosts();
        },
        (msg) => {
          setIsStreaming(false);
          setError(msg);
        },
        abortRef.current.signal,
      );
    },
    [id, page, refreshCosts],
  );

  const handleManualEdit = useCallback(
    async (html: string) => {
      if (!id || !page) return;
      try {
        await updatePageElementDirect(id, html);
        setPage((prev) => (prev ? { ...prev, html } : prev));
        setStreamedHTML(html);
      } catch (e: unknown) {
        setError(e instanceof Error ? e.message : "Save failed");
      }
    },
    [id, page],
  );

  const handleElementSelected = useCallback(
    (selector: string, outerHTML: string) => {
      setSelectedSelector(selector);
      setSelectedOuterHTML(outerHTML);
    },
    [],
  );

  const handleDeselect = useCallback(() => {
    setSelectedSelector(null);
  }, []);

  const handleDeployed = useCallback((url: string) => {
    setPage((prev) =>
      prev ? { ...prev, deploy_url: url, status: "deployed" } : prev,
    );
  }, []);

  const handleStopStreaming = useCallback(() => {
    abortRef.current?.abort();
    setIsStreaming(false);
    if (streamedHTML) {
      setPage((prev) => (prev ? { ...prev, html: streamedHTML } : prev));
    }
  }, [streamedHTML]);

  if (loading) return <SkeletonPage />;

  if (error || !page) {
    return (
      <div style={{ padding: 32 }}>
        <Banner tone="critical">
          <p>{error || "Page not found"}</p>
        </Banner>
        <div style={{ marginTop: 16 }}>
          <Button onClick={() => navigate("/")}>Back to Dashboard</Button>
        </div>
      </div>
    );
  }

  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        height: "100vh",
        overflow: "hidden",
      }}
    >
      {/* Top toolbar */}
      <div
        style={{
          padding: "10px 16px",
          borderBottom: "1px solid #e5e7eb",
          background: "#fff",
          display: "flex",
          alignItems: "center",
          gap: "12px",
          flexShrink: 0,
        }}
      >
        <Text as="h2" variant="headingSm">
          {page.title}
        </Text>

        {isStreaming && (
          <InlineStack gap="200" blockAlign="center">
            <Spinner size="small" />
            <Text as="span" variant="bodySm" tone="subdued">
              AI is writing…
            </Text>
            <Tooltip content="Stop generation">
              <Button size="micro" onClick={handleStopStreaming}>
                Stop
              </Button>
            </Tooltip>
          </InlineStack>
        )}

        <div style={{ marginLeft: "auto" }}>
          {costSummary && costSummary.entries.length > 0 && (
            <button
              onClick={() => setShowCosts((v) => !v)}
              style={{
                background: showCosts ? "#dcfce7" : "#f0fdf4",
                border: "1px solid #bbf7d0",
                borderRadius: "6px",
                padding: "4px 12px",
                cursor: "pointer",
                fontSize: "12px",
                color: "#15803d",
                fontWeight: 600,
                display: "flex",
                alignItems: "center",
                gap: "6px",
              }}
            >
              <span>💰</span>
              <span>Total: {`$${costSummary.total_cost.toFixed(6)}`}</span>
              <span style={{ color: "#6b7280", fontWeight: 400 }}>
                ({costSummary.entries.length} request{costSummary.entries.length !== 1 ? "s" : ""})
              </span>
            </button>
          )}
        </div>
      </div>

      {/* Cost detail panel */}
      {showCosts && costSummary && costSummary.entries.length > 0 && (
        <div
          style={{
            padding: "10px 16px",
            background: "#f9fafb",
            borderBottom: "1px solid #e5e7eb",
          }}
        >
          <div style={{ display: "flex", alignItems: "center", marginBottom: "8px" }}>
            <Text as="span" variant="bodySm" fontWeight="semibold">
              All AI requests for this page
            </Text>
            <div style={{ marginLeft: "auto", display: "flex", alignItems: "center", gap: "16px" }}>
              <Text as="span" variant="bodySm" tone="subdued">
                {`${costSummary.total_input_tokens.toLocaleString()} in / ${costSummary.total_output_tokens.toLocaleString()} out tokens`}
              </Text>
              <Text as="span" variant="bodySm" fontWeight="semibold">
                {`Total: $${costSummary.total_cost.toFixed(6)}`}
              </Text>
              <button
                onClick={() => setShowCosts(false)}
                style={{ background: "none", border: "none", cursor: "pointer", color: "#9ca3af", fontSize: "14px", padding: "0 4px" }}
              >
                ✕
              </button>
            </div>
          </div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: "6px" }}>
            {costSummary.entries.map((entry) => (
              <Tooltip
                key={entry.id}
                content={new Date(entry.created_at).toLocaleString()}
              >
                <div>
                  <CostBadge
                    entry={{
                      operation: entry.operation,
                      inputTokens: entry.input_tokens,
                      outputTokens: entry.output_tokens,
                      cost: entry.cost,
                    }}
                  />
                </div>
              </Tooltip>
            ))}
          </div>
        </div>
      )}

      {error && (
        <Banner tone="critical" onDismiss={() => setError("")}>
          <p>{error}</p>
        </Banner>
      )}

      {/* Main editor layout */}
      <div
        style={{ flex: 1, display: "flex", overflow: "hidden", minHeight: 0 }}
      >
        {/* Preview pane */}
        <div
          style={{
            flex: 1,
            display: "flex",
            flexDirection: "column",
            overflow: "hidden",
          }}
        >
          {/* Global prompt bar */}
          <GlobalPromptBar loading={isStreaming} onSubmit={handleGlobalEdit} />
          {/* Deploy bar */}
          <DeployButton
            pageId={page.id}
            currentDeployUrl={page.deploy_url}
            onDeployed={handleDeployed}
          />
          <div
            style={{
              flex: 1,
              overflow: "hidden",
              padding: "16px",
              background: "#f5f5f5",
            }}
          >
            <PagePreview
              html={currentHTML}
              interactive={!isStreaming}
              onElementSelected={handleElementSelected}
            />
          </div>
        </div>

        {/* Element editor side panel */}
        {selectedSelector && (
          <ElementEditor
            selector={selectedSelector}
            outerHTML={selectedOuterHTML}
            loading={isStreaming}
            onAIEdit={handleElementAIEdit}
            onManualEdit={handleManualEdit}
            onDeselect={handleDeselect}
          />
        )}
      </div>
    </div>
  );
}
