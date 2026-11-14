import { NextResponse } from 'next/server';
import { gatewayUrl } from '@/lib/api/client';

// GET /api/public/meta-pixels — the enabled Meta Pixel IDs for the
// browser, fetched at runtime from the platform service (via the
// gateway) and proxied server-side, so no token ever reaches the
// browser and no CORS is needed.
//
// A pixel added in admin settings is live on the next page load — no
// rebuild, no redeploy. When the gateway is unreachable (or returns
// nothing usable) the answer is an empty list and MetaPixel falls
// back to the build-time NEXT_PUBLIC_META_PIXEL_ID — a local-dev
// fallback only, never the production path.
export const dynamic = 'force-dynamic';

export async function GET() {
  try {
    const res = await fetch(`${gatewayUrl()}/api/v1/platform/public/meta-pixels`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(3000),
    });
    if (!res.ok) return NextResponse.json({ pixel_ids: [] });
    const json = (await res.json().catch(() => null)) as { data?: { pixel_ids?: unknown } } | null;
    const ids = Array.isArray(json?.data?.pixel_ids)
      ? json.data.pixel_ids.filter((id): id is string => typeof id === 'string' && id !== '')
      : [];
    return NextResponse.json({ pixel_ids: ids });
  } catch {
    return NextResponse.json({ pixel_ids: [] });
  }
}
