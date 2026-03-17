import { InlineStack, Text } from "@shopify/polaris";
import type { CostEntry } from "../store/pageStore";

interface CostBadgeProps {
  entry: CostEntry;
}

export default function CostBadge({ entry }: CostBadgeProps) {
  return (
    <div
      style={{
        display: "inline-flex",
        alignItems: "center",
        gap: "8px",
        padding: "4px 10px",
        borderRadius: "6px",
        background: "#f0fdf4",
        border: "1px solid #bbf7d0",
        fontSize: "12px",
      }}
    >
      <InlineStack gap="200" blockAlign="center" wrap={false}>
        <span style={{ color: "#15803d", fontWeight: 600 }}>{entry.operation}</span>
        <span style={{ color: "#6b7280" }}>
          {entry.inputTokens.toLocaleString()} in / {entry.outputTokens.toLocaleString()} out
        </span>
        <Text as="span" variant="bodySm" fontWeight="semibold">
          {`$${entry.cost.toFixed(6)}`}
        </Text>
      </InlineStack>
    </div>
  );
}
