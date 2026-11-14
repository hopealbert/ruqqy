'use client';
import { usePathname, useSearchParams } from 'next/navigation';
import { Suspense, useEffect, useMemo, useState } from 'react';
import { CONSENT_ACCEPTED, readConsentCookie } from '@/lib/consent';

declare global {
  interface Window {
    fbq?: (...args: unknown[]) => void;
    _fbq?: unknown;
  }
}

// Dev fallback only: the build-time pixel, used when the runtime list
// is unreachable or empty. In production the list comes from the
// platform service (GET /api/public/meta-pixels), so a pixel added in
// admin settings is live on the next page load — no rebuild, no
// redeploy. Keep this env var unset in production.
const FALLBACK_PIXEL_ID = process.env.NEXT_PUBLIC_META_PIXEL_ID || '';

export function fbqTrack(event: string, data?: Record<string, unknown>, eventId?: string) {
  if (typeof window !== 'undefined' && typeof window.fbq === 'function') {
    if (eventId) window.fbq('track', event, data || {}, { eventID: eventId });
    else window.fbq('track', event, data || {});
  }
}

// The pixel script is only injected after the visitor has accepted cookies.
// Nothing is loaded, and no event fires, before consent (or after declining).
// fbq('init') is called once per enabled pixel; every later fbq('track')
// then sends to all of them (Meta's multi-pixel pattern).
const pixelLoadedFor: string[] = [];
function loadPixels(pixelIds: string[]) {
  if (typeof window === 'undefined' || pixelIds.length === 0) return;
  const fresh = pixelIds.filter((id) => !pixelLoadedFor.includes(id));
  if (fresh.length === 0) return;
  const firstLoad = pixelLoadedFor.length === 0;
  for (const id of fresh) pixelLoadedFor.push(id);
  if (typeof window.fbq === 'function') {
    // Script already present (consent given earlier, list changed):
    // init only the new pixels; the PageView tracker covers the view.
    for (const id of fresh) window.fbq('init', id);
    return;
  }
  const f = window as unknown as Record<string, unknown>;
  const n: ((...args: unknown[]) => void) & Record<string, unknown> = function (...args: unknown[]) {
    if (typeof n.callMethod === 'function') (n.callMethod as (...a: unknown[]) => void)(...args);
    else (n.queue as unknown[]).push(args);
  } as never;
  n.queue = [];
  n.loaded = true;
  n.version = '2.0';
  n.push = n;
  f.fbq = n;
  if (!f._fbq) f._fbq = n;
  const t = document.createElement('script');
  t.async = true;
  t.src = 'https://connect.facebook.net/en_US/fbevents.js';
  const s = document.getElementsByTagName('script')[0];
  s?.parentNode?.insertBefore(t, s);
  for (const id of pixelIds) n('init', id);
  if (firstLoad) n('track', 'PageView');
}

function useConsentAccepted(): boolean {
  const [accepted, setAccepted] = useState(false);
  useEffect(() => {
    setAccepted(readConsentCookie() === CONSENT_ACCEPTED);
    const onChange = (e: Event) => {
      const detail = (e as CustomEvent).detail;
      setAccepted(detail === CONSENT_ACCEPTED);
    };
    window.addEventListener('cookie-consent-changed', onChange);
    return () => window.removeEventListener('cookie-consent-changed', onChange);
  }, []);
  return accepted;
}

function useRuntimePixelIds(): string[] | null {
  // null = not resolved yet (still loading); [] = resolved, none.
  const [ids, setIds] = useState<string[] | null>(null);
  useEffect(() => {
    let cancelled = false;
    fetch('/api/public/meta-pixels', { cache: 'no-store' })
      .then((res) => (res.ok ? res.json().catch(() => null) : null))
      .then((json: { pixel_ids?: unknown } | null) => {
        if (cancelled) return;
        const list = Array.isArray(json?.pixel_ids)
          ? json.pixel_ids.filter((id): id is string => typeof id === 'string' && id !== '')
          : [];
        setIds(list);
      })
      .catch(() => {
        if (!cancelled) setIds([]);
      });
    return () => {
      cancelled = true;
    };
  }, []);
  return ids;
}

function PageViewTracker({ enabled }: { enabled: boolean }) {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  useEffect(() => {
    if (enabled) fbqTrack('PageView');
  }, [pathname, searchParams, enabled]);
  return null;
}

export default function MetaPixel() {
  const accepted = useConsentAccepted();
  const runtimeIds = useRuntimePixelIds();
  const [ready, setReady] = useState(false);
  // Runtime list wins; the env pixel is only the fallback when the
  // list resolves empty or is unreachable.
  const pixelIds = useMemo<string[]>(() => {
    if (runtimeIds !== null && runtimeIds.length > 0) return runtimeIds;
    if (runtimeIds !== null && FALLBACK_PIXEL_ID) return [FALLBACK_PIXEL_ID];
    return [];
  }, [runtimeIds]);
  const loaded = runtimeIds !== null && pixelIds.length > 0;
  useEffect(() => {
    if (accepted && loaded) {
      loadPixels(pixelIds);
      setReady(true);
    }
  }, [accepted, loaded, pixelIds]);
  if (!loaded) return null;
  return (
    <Suspense fallback={null}>
      <PageViewTracker enabled={accepted && ready} />
    </Suspense>
  );
}
