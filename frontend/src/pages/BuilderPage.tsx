import {
  Badge,
  Banner,
  BlockStack,
  Box,
  Button,
  Card,
  DataTable,
  Divider,
  InlineStack,
  Layout,
  Page,
  SkeletonBodyText,
  Spinner,
  Text,
} from "@shopify/polaris";
import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  generatePageStream,
  listTemplates,
  recommendTemplates,
} from "../api/client";
import ProductInput from "../components/ProductInput";
import TemplateGallery from "../components/TemplateGallery";
import { usePageStore } from "../store/pageStore";
import CostBadge from "../components/CostBadge";

const STEPS = ["Enter URL", "Review Product", "Choose Template", "Generate"];

export default function BuilderPage() {
  const navigate = useNavigate();
  const {
    step,
    setStep,
    product,
    setProduct,
    templates,
    setTemplates,
    rankedTemplates,
    setRankedTemplates,
    selectedTemplate,
    setSelectedTemplate,
    isStreaming,
    setIsStreaming,
    resetBuilder,
    builderCosts,
    addBuilderCost,
  } = usePageStore();

  const [loadingTemplates, setLoadingTemplates] = useState(false);
  const [generatingError, setGeneratingError] = useState("");

  const totalBuilderCost = builderCosts.reduce((sum, c) => sum + c.cost, 0);

  // Load templates once
  useEffect(() => {
    if (templates.length === 0) {
      setLoadingTemplates(true);
      listTemplates()
        .then(setTemplates)
        .finally(() => setLoadingTemplates(false));
    }
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  const handleProductExtracted = useCallback(
    async (p: typeof product) => {
      if (!p) return;
      setProduct(p);
      setStep(1);

      // Kick off recommendation in the background
      if (templates.length > 0) {
        recommendTemplates(p)
          .then((res) => {
            setRankedTemplates(res.templates);
            if (res.usage) addBuilderCost("Template Recommend", res.usage);
          })
          .catch(() => {});
      }
    },
    [templates, setProduct, setStep, setRankedTemplates, addBuilderCost],
  );

  const handleConfirmProduct = useCallback(async () => {
    setStep(2);
    if (product && templates.length > 0 && rankedTemplates.length === 0) {
      recommendTemplates(product)
        .then((res) => {
          setRankedTemplates(res.templates);
          if (res.usage) addBuilderCost("Template Recommend", res.usage);
        })
        .catch(() => {});
    }
  }, [product, templates, rankedTemplates, setStep, setRankedTemplates, addBuilderCost]);

  const handleGenerate = useCallback(() => {
    if (!product || !selectedTemplate) return;
    setGeneratingError("");
    setIsStreaming(true);

    const abortCtrl = new AbortController();

    generatePageStream(
      product.id,
      selectedTemplate.id,
      () => {},
      (pageId, usage) => {
        setIsStreaming(false);
        if (usage) addBuilderCost("Page Generate", usage);
        navigate(`/editor/${pageId}`);
      },
      (msg) => {
        setIsStreaming(false);
        setGeneratingError(msg);
      },
      abortCtrl.signal,
    );

    return () => abortCtrl.abort();
  }, [product, selectedTemplate, navigate, setIsStreaming, addBuilderCost]);

  const handleReset = useCallback(() => {
    resetBuilder();
  }, [resetBuilder]);

  return (
    <Page
      title="New Landing Page"
      backAction={{ content: "Dashboard", onAction: () => navigate("/") }}
      secondaryActions={
        builderCosts.length > 0
          ? [{ content: `Total cost: $${totalBuilderCost.toFixed(6)}`, disabled: true }]
          : undefined
      }
    >
      {/* Step indicator */}
      <div style={{ marginBottom: "24px" }}>
        <InlineStack gap="200" align="start">
          {STEPS.map((label, i) => (
            <InlineStack key={label} gap="100" blockAlign="center">
              <div
                style={{
                  width: 28,
                  height: 28,
                  borderRadius: "50%",
                  background: i <= step ? "#6366f1" : "#e5e7eb",
                  color: i <= step ? "#fff" : "#9ca3af",
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  fontSize: "13px",
                  fontWeight: 700,
                  flexShrink: 0,
                }}
              >
                {i + 1}
              </div>
              <Text
                as="span"
                variant="bodySm"
                fontWeight={i === step ? "semibold" : "regular"}
              >
                {label}
              </Text>
              {i < STEPS.length - 1 && (
                <div
                  style={{
                    width: 32,
                    height: 2,
                    background: i < step ? "#6366f1" : "#e5e7eb",
                  }}
                />
              )}
            </InlineStack>
          ))}
        </InlineStack>
      </div>

      <Layout>
        <Layout.Section>
          <BlockStack gap="500">
            {/* Step 0: URL Input */}
            {step === 0 && (
              <ProductInput onExtracted={handleProductExtracted} />
            )}

            {/* Step 1: Product Review */}
            {step === 1 && product && (
              <Card>
                <BlockStack gap="400">
                  <InlineStack align="space-between" blockAlign="start">
                    <Text as="h2" variant="headingMd">
                      Review Product Data
                    </Text>

                    <InlineStack gap="300" align="end">
                      <Button size="slim" onClick={handleReset}>
                        Start Over
                      </Button>
                      <Button variant="primary" onClick={handleConfirmProduct}>
                        Continue to Templates
                      </Button>
                    </InlineStack>
                  </InlineStack>

                  {/* Title + badges */}
                  <BlockStack gap="200">
                    <Text as="h3" variant="headingLg">
                      {product.name}
                    </Text>
                    <InlineStack gap="200" wrap>
                      {product.source_type &&
                        product.source_type !== "stub" && (
                          <Badge tone="attention">{product.source_type}</Badge>
                        )}
                      {product.brand && <Badge>{product.brand}</Badge>}
                      {product.category && (
                        <Badge tone="info">{product.category}</Badge>
                      )}
                      <Badge tone="success">{`$${product.price} ${product.currency}`}</Badge>
                      {product.rating > 0 && (
                        <Badge tone="magic">{`★ ${product.rating} (${product.review_count.toLocaleString()})`}</Badge>
                      )}
                    </InlineStack>
                  </BlockStack>

                  {/* Image gallery */}
                  {product.images.length > 0 && (
                    <div
                      style={{
                        display: "flex",
                        gap: "8px",
                        overflowX: "auto",
                        paddingBottom: "4px",
                      }}
                    >
                      {product.images.map((src, i) => (
                        <img
                          key={i}
                          src={src}
                          alt={`${product.name} ${i + 1}`}
                          style={{
                            width: 80,
                            height: 80,
                            objectFit: "cover",
                            borderRadius: 8,
                            flexShrink: 0,
                            border: "1px solid #e5e7eb",
                          }}
                        />
                      ))}
                    </div>
                  )}

                  {/* Description */}
                  <Text as="p" variant="bodyMd" tone="subdued">
                    {product.description.slice(0, 300)}
                    {product.description.length > 300 ? "…" : ""}
                  </Text>

                  {/* Tags */}
                  {product.tags && product.tags.length > 0 && (
                    <InlineStack gap="100" wrap>
                      {product.tags.map((tag) => (
                        <Badge key={tag} tone="new">
                          {tag}
                        </Badge>
                      ))}
                    </InlineStack>
                  )}

                  {/* Options */}
                  {product.options && product.options.length > 0 && (
                    <>
                      <Divider />
                      <BlockStack gap="200">
                        <Text as="p" variant="bodyMd" fontWeight="semibold">
                          Options
                        </Text>
                        <BlockStack gap="100">
                          {product.options.map((opt) => (
                            <InlineStack
                              key={opt.name}
                              gap="200"
                              blockAlign="center"
                            >
                              <Text as="span" variant="bodySm" tone="subdued">
                                {opt.name}:
                              </Text>
                              <InlineStack gap="100" wrap>
                                {opt.values.map((v) => (
                                  <Badge key={v}>{v}</Badge>
                                ))}
                              </InlineStack>
                            </InlineStack>
                          ))}
                        </BlockStack>
                      </BlockStack>
                    </>
                  )}

                  {/* Variants */}
                  {product.variants && product.variants.length > 0 && (
                    <>
                      <Divider />
                      <BlockStack gap="200">
                        <Text as="p" variant="bodyMd" fontWeight="semibold">
                          {`Variants (${product.variants.length})`}
                        </Text>
                        <DataTable
                          columnContentTypes={[
                            "text",
                            "text",
                            "numeric",
                            "text",
                          ]}
                          headings={["Options", "Price", "Stock", "SKU"]}
                          rows={product.variants.slice(0, 10).map((v) => [
                            Object.entries(v.option_values ?? {})
                              .map(([k, val]) => `${k}: ${val}`)
                              .join(" / ") || "—",
                            `$${v.price}`,
                            v.inventory_count ?? "—",
                            v.sku || "—",
                          ])}
                        />
                        {product.variants.length > 10 && (
                          <Text as="p" variant="bodySm" tone="subdued">
                            {`… and ${product.variants.length - 10} more variants`}
                          </Text>
                        )}
                      </BlockStack>
                    </>
                  )}

                  {/* Attributes */}
                  {Object.keys(product.attributes ?? {}).length > 0 && (
                    <>
                      <Divider />
                      <DataTable
                        columnContentTypes={["text", "text"]}
                        headings={["Attribute", "Value"]}
                        rows={Object.entries(product.attributes)}
                      />
                    </>
                  )}
                </BlockStack>
              </Card>
            )}

            {/* Step 2: Template Selection */}
            {step === 2 && (
              <BlockStack gap="400">
                <InlineStack gap="300" align="end">
                  <Button onClick={() => setStep(1)}>Back</Button>
                  <Button
                    variant="primary"
                    disabled={!selectedTemplate}
                    onClick={() => setStep(3)}
                  >
                    Continue to Generate
                  </Button>
                </InlineStack>

                {loadingTemplates ? (
                  <Card>
                    <SkeletonBodyText lines={4} />
                  </Card>
                ) : (
                  <TemplateGallery
                    templates={templates}
                    rankedTemplates={rankedTemplates}
                    selected={selectedTemplate}
                    onSelect={setSelectedTemplate}
                  />
                )}
              </BlockStack>
            )}

            {/* Step 3: Generate */}
            {step === 3 && (
              <Card>
                <BlockStack gap="400">
                  {isStreaming ? (
                    <Box padding="800">
                      <BlockStack gap="300" inlineAlign="center">
                        <Spinner size="large" />
                        <Text as="p" variant="bodyMd" alignment="center">
                          AI is generating your landing page…
                        </Text>
                      </BlockStack>
                    </Box>
                  ) : (
                    <InlineStack gap="300" align="end">
                      <Button onClick={() => setStep(2)}>Back</Button>
                      <Button variant="primary" onClick={handleGenerate}>
                        Generate Page
                      </Button>
                    </InlineStack>
                  )}

                  <Text as="h2" variant="headingMd">
                    Ready to Generate
                  </Text>
                  <Text as="p" variant="bodyMd" tone="subdued">
                    AI will generate a complete landing page for{" "}
                    <strong>{product?.name}</strong> using the{" "}
                    <strong>{selectedTemplate?.name}</strong> template.
                  </Text>

                  {builderCosts.length > 0 && (
                    <BlockStack gap="200">
                      <Text as="p" variant="bodyMd" fontWeight="semibold">
                        AI Cost Summary
                      </Text>
                      {builderCosts.map((entry, i) => (
                        <CostBadge key={i} entry={entry} />
                      ))}
                      {builderCosts.length > 1 && (
                        <InlineStack gap="200" blockAlign="center">
                          <Text as="span" variant="bodySm" tone="subdued">
                            Total:
                          </Text>
                          <Text as="span" variant="bodySm" fontWeight="semibold">
                            {`$${totalBuilderCost.toFixed(6)}`}
                          </Text>
                        </InlineStack>
                      )}
                    </BlockStack>
                  )}

                  {generatingError && (
                    <Banner tone="critical">
                      <p>{generatingError}</p>
                    </Banner>
                  )}
                </BlockStack>
              </Card>
            )}
          </BlockStack>
        </Layout.Section>
      </Layout>
    </Page>
  );
}
