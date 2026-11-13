// Commerce reads through the gateway (docs/api/commerce.yaml).
import { gatewayFetch } from './client';
import type { Pricing } from './types';

export async function getPricing(slug: string): Promise<Pricing | null> {
  try {
    const { data } = await gatewayFetch<Pricing>(`/api/v1/commerce/programmes/${encodeURIComponent(slug)}/pricing`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}
