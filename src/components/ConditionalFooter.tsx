'use client';
import { usePathname } from 'next/navigation';
import type { ReactNode } from 'react';

// The footer is hidden on the auth pages (sign-in, sign-up and the
// password-reset flow) — those pages stand alone without site chrome.
// The verify-email page is the same flow, so it is hidden there too.
const HIDDEN = ['/signin', '/signup', '/forgot-password', '/reset-password', '/verify-email'];

export default function ConditionalFooter({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  if (pathname && HIDDEN.includes(pathname)) return null;
  return <>{children}</>;
}
