import { NextResponse } from 'next/server';
import { gatewayUrl } from '@/lib/api/client';

// GET /api/public/adsense — the Google AdSense configuration for the
// browser, fetched at runtime from the platform service (via the
// gateway) and proxied server-side, so no CORS is needed.
//
// The publisher ID and the enabled flag are both saved in admin
// settings and are live on the next page load — no rebuild, no
// redeploy. A ca-pub ID is public (it appears in the page source of
// every AdSense site), so there is nothing secret here. Advertising
// is OFF by default: with no config, or with the flag off, the
// answer is an empty publisher ID and enabled false, and
// GoogleAdsense loads nothing and renders no ad unit. When the
// gateway is unreachable (or returns nothing usable) the answer is
// the same off state.
export const dynamic = 'force-dynamic';

export async function GET() {
  const off = { publisher_id: '', enabled: false };
  try {
    const res = await fetch(`${gatewayUrl()}/api/v1/platform/public/adsense`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(3000),
    });
    if (!res.ok) return NextResponse.json(off);
    const json = (await res.json().catch(() => null)) as {
      data?: { publisher_id?: unknown; enabled?: unknown };
    } | null;
    const id = json?.data?.publisher_id;
    return NextResponse.json({
      publisher_id: typeof id === 'string' ? id : '',
      enabled: json?.data?.enabled === true,
    });
  } catch {
    return NextResponse.json(off);
  }
}
