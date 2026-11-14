'use client';
import { useEffect, useRef } from 'react';

declare global {
  interface Window {
    adsbygoogle?: unknown[];
  }
}

// One display ad unit. The publisher ID and slot ID come from the Go
// platform service — the blog page (a server component) reads them
// from the public AdSense config and passes them as props, so a
// placeholder or missing slot can never render (the platform only
// returns a slot when it is a real, validated ID). The AdSense library
// itself is loaded by /tracking.js (the Go-served script in the root
// layout) when advertising is switched on; the push queues on
// window.adsbygoogle and the library drains it once loaded, so a push
// before the script arrives is still served.
//
// Ads are placed on public blog pages only. This component renders
// nothing when client/slot are empty — the page guards that, this is
// the belt-and-braces.
export default function AdSlot({ client, slot, label }: { client: string; slot: string; label?: string }) {
  const pushed = useRef(false);
  const valid = client !== '' && slot !== '';
  useEffect(() => {
    if (!valid || pushed.current) return;
    pushed.current = true;
    try {
      window.adsbygoogle = window.adsbygoogle || [];
      window.adsbygoogle.push({});
    } catch {
      // Ad blocking or a failed load must never break the page.
      pushed.current = false;
    }
  }, [valid]);
  if (!valid) return null;
  return (
    <ins
      className="adsbygoogle"
      style={{ display: 'block' }}
      data-ad-client={client}
      data-ad-slot={slot}
      data-ad-format="auto"
      data-full-width-responsive="true"
      aria-label={label ?? 'Advertisement'}
    />
  );
}
