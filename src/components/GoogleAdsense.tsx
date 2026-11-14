'use client';
import Script from 'next/script';
import { useEffect, useRef, useState } from 'react';
import { ADSENSE_SLOTS, adsenseScriptUrl, isValidPublisherId } from '@/lib/adsense';

declare global {
  interface Window {
    adsbygoogle?: unknown[];
  }
}

// The runtime AdSense config, fetched once per page load from
// /api/public/adsense (platform service, via the gateway). The
// promise is cached at module level so the loader and every AdSlot
// share one request. null = not resolved yet; otherwise the
// publisher ID ('' when unset/malformed) and the explicit opt-in
// flag (false by default — an ID alone never turns ads on).
interface AdSenseConfig {
  publisherId: string;
  enabled: boolean;
}

let configPromise: Promise<AdSenseConfig> | null = null;
function fetchAdSenseConfig(): Promise<AdSenseConfig> {
  const off: AdSenseConfig = { publisherId: '', enabled: false };
  if (!configPromise) {
    configPromise = fetch('/api/public/adsense', { cache: 'no-store' })
      .then((res) => (res.ok ? res.json().catch(() => null) : null))
      .then((json: { publisher_id?: unknown; enabled?: unknown } | null) => {
        const id = json?.publisher_id;
        return {
          publisherId: typeof id === 'string' && isValidPublisherId(id) ? id : '',
          enabled: json?.enabled === true,
        };
      })
      .catch(() => off);
  }
  return configPromise;
}

function useRuntimeAdSenseConfig(): AdSenseConfig | null {
  const [config, setConfig] = useState<AdSenseConfig | null>(null);
  useEffect(() => {
    let cancelled = false;
    fetchAdSenseConfig().then((value) => {
      if (!cancelled) setConfig(value);
    });
    return () => {
      cancelled = true;
    };
  }, []);
  return config;
}

/** Resolved AdSense state shared by the loader and the ad slots.
 *  No consent gate (user decision 2026-11-14): visiting the site
 *  means agreeing to the terms, including tracking. But AdSense is
 *  OFF by default and needs an explicit opt-in: the script loads
 *  only when advertising is switched on in admin settings AND a
 *  publisher ID is configured at runtime. */
function useAdSense(): { publisherId: string; enabled: boolean } {
  const config = useRuntimeAdSenseConfig();
  const id = config?.publisherId ?? '';
  return { publisherId: id, enabled: (config?.enabled ?? false) && isValidPublisherId(id) };
}

// The AdSense library loader, mounted once in the root layout next
// to MetaPixel. It renders nothing — and loads nothing — until
// advertising is switched on in admin settings AND a publisher ID
// is configured at runtime. No consent gate (user decision
// 2026-11-14): once switched on, the script loads as soon as the
// config resolves. The script is loaded with next/script
// (afterInteractive); each page load re-checks the runtime config,
// so switching AdSense on or off in admin settings needs no rebuild
// and no redeploy.
export default function GoogleAdsense() {
  const { publisherId, enabled } = useAdSense();
  if (!enabled) return null;
  return <Script src={adsenseScriptUrl(publisherId)} strategy="afterInteractive" />;
}

// One display ad unit. Renders NOTHING — no element, no empty box,
// no layout shift — while AdSense is off (advertising not switched
// on in admin settings, or no publisher ID configured). When enabled
// it renders the <ins> unit and queues it with adsbygoogle; the
// library drains the queue once loaded, so a push before the script
// arrives is still served.
//
// Ads are placed on public blog pages only (see ADSENSE_SLOTS).
export function AdSlot({ slot, label }: { slot: string; label?: string }) {
  const { publisherId, enabled } = useAdSense();
  const pushed = useRef(false);
  useEffect(() => {
    if (!enabled || pushed.current) return;
    pushed.current = true;
    try {
      window.adsbygoogle = window.adsbygoogle || [];
      window.adsbygoogle.push({});
    } catch {
      // Ad blocking or a failed load must never break the page.
      pushed.current = false;
    }
  }, [enabled]);
  if (!enabled) return null;
  return (
    <ins
      className="adsbygoogle"
      style={{ display: 'block' }}
      data-ad-client={publisherId}
      data-ad-slot={slot}
      data-ad-format="auto"
      data-full-width-responsive="true"
      aria-label={label ?? 'Advertisement'}
    />
  );
}

// Re-exported for call sites so the placeholder slot IDs stay in one
// place (src/lib/adsense.ts).
export { ADSENSE_SLOTS };
