'use client';
import { usePathname, useSearchParams } from 'next/navigation';
import { useEffect, useRef } from 'react';
import { fbqTrack } from '@/lib/tracking';

// SPA PageView: /tracking.js (the Go-served script in the root layout)
// already fires PageView on the first load, so this hook fires only on
// client-side navigations after it. Skipping the first load avoids the
// double PageView the old MetaPixel + PageViewTracker pair produced
// (loadPixels fired it, then the tracker fired it again when ready
// flipped true).
export default function PageViewTracker() {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const first = useRef(true);
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    fbqTrack('PageView');
  }, [pathname, searchParams]);
  return null;
}
