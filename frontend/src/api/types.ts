export interface ProductOption {
  name: string;
  values: string[];
}

export interface ProductVariant {
  id: string;
  sku?: string;
  price: string;
  compare_at_price?: string;
  option_values?: Record<string, string>;
  inventory_count?: number;
  media_url?: string;
}

export interface ProductData {
  id: string;
  source_url: string;
  source_type?: string;
  name: string;
  description: string;
  price: string;
  currency: string;
  images: string[];
  attributes: Record<string, string>;
  category: string;
  brand: string;
  rating: number;
  review_count: number;
  options?: ProductOption[];
  variants?: ProductVariant[];
  tags?: string[];
  created_at: string;
}

export interface Template {
  id: string;
  name: string;
  description: string;
  thumbnail_url: string;
  file_path: string;
  category: string;
}

export interface RankedTemplate {
  Template: Template;
  Score: number;
  Reason: string;
}

export interface UsageMetadata {
  input_tokens: number;
  output_tokens: number;
  cost: number;
}

export interface RecommendResponse {
  templates: RankedTemplate[];
  usage?: UsageMetadata;
}

export interface PageCostEntry {
  id: number;
  page_id: string;
  operation: string;
  input_tokens: number;
  output_tokens: number;
  cost: number;
  created_at: string;
}

export interface PageCostSummary {
  entries: PageCostEntry[];
  total_cost: number;
  total_input_tokens: number;
  total_output_tokens: number;
}

export type PageStatus = 'draft' | 'generated' | 'deployed';

export interface Page {
  id: string;
  product_id: string;
  template_id: string;
  title: string;
  html: string;
  status: PageStatus;
  deploy_url?: string;
  product_data?: ProductData;
  created_at: string;
  updated_at: string;
}
