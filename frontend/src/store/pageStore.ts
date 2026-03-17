import { create } from 'zustand';
import type { Page, ProductData, RankedTemplate, Template, UsageMetadata } from '../api/types';

export interface CostEntry {
  operation: string;
  inputTokens: number;
  outputTokens: number;
  cost: number;
}

interface PageStore {
  // Builder wizard state
  step: number;
  product: ProductData | null;
  templates: Template[];
  rankedTemplates: RankedTemplate[];
  selectedTemplate: Template | null;

  // Editor state
  currentPage: Page | null;
  streamingHTML: string;
  isStreaming: boolean;
  selectedSelector: string | null;

  // Builder cost tracking (in-memory only, no page ID yet)
  builderCosts: CostEntry[];

  // Actions
  setStep: (step: number) => void;
  setProduct: (p: ProductData | null) => void;
  setTemplates: (t: Template[]) => void;
  setRankedTemplates: (r: RankedTemplate[]) => void;
  setSelectedTemplate: (t: Template | null) => void;
  setCurrentPage: (p: Page | null) => void;
  appendStreamChunk: (chunk: string) => void;
  setStreamingHTML: (html: string) => void;
  setIsStreaming: (v: boolean) => void;
  setSelectedSelector: (s: string | null) => void;
  addBuilderCost: (operation: string, usage: UsageMetadata) => void;
  resetBuilder: () => void;
}

export const usePageStore = create<PageStore>((set) => ({
  step: 0,
  product: null,
  templates: [],
  rankedTemplates: [],
  selectedTemplate: null,
  currentPage: null,
  streamingHTML: '',
  isStreaming: false,
  selectedSelector: null,
  builderCosts: [],

  setStep: (step) => set({ step }),
  setProduct: (product) => set({ product }),
  setTemplates: (templates) => set({ templates }),
  setRankedTemplates: (rankedTemplates) => set({ rankedTemplates }),
  setSelectedTemplate: (selectedTemplate) => set({ selectedTemplate }),
  setCurrentPage: (currentPage) => set({ currentPage }),
  appendStreamChunk: (chunk) => set((s) => ({ streamingHTML: s.streamingHTML + chunk })),
  setStreamingHTML: (streamingHTML) => set({ streamingHTML }),
  setIsStreaming: (isStreaming) => set({ isStreaming }),
  setSelectedSelector: (selectedSelector) => set({ selectedSelector }),
  addBuilderCost: (operation, usage) =>
    set((s) => ({
      builderCosts: [
        ...s.builderCosts,
        { operation, inputTokens: usage.input_tokens, outputTokens: usage.output_tokens, cost: usage.cost },
      ],
    })),
  resetBuilder: () =>
    set({
      step: 0,
      product: null,
      templates: [],
      rankedTemplates: [],
      selectedTemplate: null,
      currentPage: null,
      streamingHTML: '',
      isStreaming: false,
      selectedSelector: null,
      builderCosts: [],
    }),
}));
