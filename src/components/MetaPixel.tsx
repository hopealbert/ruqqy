'use client';
import { usePathname, useSearchParams } from 'next/navigation';
import { Suspense, useEffect, useState } from 'react';
import { CONSENT_ACCEPTED, readConsentCookie } from '@/lib/consent';

declare global {
  interface Window {
    fbq?: (...args: unknown[]) => void;
    _fbq?: unknown;
  }
}

const PIXEL_ID = process.env.NEXT_PUBLIC_META_PIXEL_ID || '';

export function fbqTrack(event: string, data?: Record<string, unknown>, eventId?: string) {
  if (typeof window !== 'undefined' && typeof window.fbq === 'function') {
    if (eventId) window.fbq('track', event, data || {}, { eventID: eventId });
    else window.fbq('track', event, data || {});
  }
}

// The pixel script is only injected after the visitor has accepted cookies.
// Nothing is loaded, and no event fires, before consent (or after declining).
let pixelLoaded = false;
function loadPixel() {
  if (pixelLoaded || !PIXEL_ID || typeof window === 'undefined') return;
  pixelLoaded = true;
  const f = window as unknown as Record<string, unknown>;
  const n: ((...args: unknown[]) => void) & Record<string, unknown> = function (...args: unknown[]) {
    if (typeof n.callMethod === 'function') (n.callMethod as (...a: unknown[]) => void)(...args);
    else (n.queue as unknown[]).push(args);
  } as never;
  if (f.fbq) return;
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
  window.fbq?.('init', PIXEL_ID);
  window.fbq?.('track', 'PageView');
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
  useEffect(() => {
    if (accepted) loadPixel();
  }, [accepted]);
  if (!PIXEL_ID) return null;
  return (
    <Suspense fallback={null}>
      <PageViewTracker enabled={accepted && pixelLoaded} />
    </Suspense>
  );
}
