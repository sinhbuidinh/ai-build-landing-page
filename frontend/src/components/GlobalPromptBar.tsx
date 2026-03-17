import { Button, Icon, TextField } from "@shopify/polaris";
import { SendIcon } from "@shopify/polaris-icons";
import { useCallback, useState } from "react";

interface Props {
  loading: boolean;
  onSubmit: (prompt: string) => void;
}

export default function GlobalPromptBar({ loading, onSubmit }: Props) {
  const [prompt, setPrompt] = useState("");

  const handleSubmit = useCallback(() => {
    if (!prompt.trim()) return;
    onSubmit(prompt.trim());
    setPrompt("");
  }, [prompt, onSubmit]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        handleSubmit();
      }
    },
    [handleSubmit],
  );

  return (
    <div
      style={{
        display: "flex",
        gap: "8px",
        alignItems: "center",
        padding: "12px 16px",
        background: "#fff",
        borderTop: "1px solid #e5e7eb",
      }}
      onKeyDown={handleKeyDown}
    >
      <div style={{ flex: 1 }}>
        <TextField
          label=""
          labelHidden
          value={prompt}
          onChange={setPrompt}
          placeholder="Describe changes to the entire page (e.g. 'Make the hero section blue and add a countdown timer')"
          multiline={2}
          autoComplete="off"
          disabled={loading}
        />
      </div>
      <Button
        variant="primary"
        loading={loading}
        disabled={!prompt.trim()}
        size="large"
        onClick={handleSubmit}
        icon={<Icon source={SendIcon} />}
      >
        Apply
      </Button>
    </div>
  );
}
