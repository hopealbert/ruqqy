import type { Metadata } from 'next';
import Link from 'next/link';
import { SessionProvider } from 'next-auth/react';
import './globals.css';
import { SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';
import Nav from '@/components/Nav';
import MetaPixel from '@/components/MetaPixel';
import CookieConsent from '@/components/CookieConsent';
import CookieSettingsButton from '@/components/CookieSettingsButton';

export const metadata: Metadata = {
  title: { default: SITE_NAME, template: `%s · ${SITE_NAME}` },
  description: SITE_DESCRIPTION,
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en-GB">
      <body>
        <a href="#main-content" className="skip-link">Skip to content</a>
        <SessionProvider>
          <header className="site-header">
            <div className="container header-inner">
              <Link href="/" className="brand">
                <span className="brand-mark">Go</span>
                <span className="brand-text">
                  Backend Engineering
                  <small>Curriculum</small>
                </span>
              </Link>
              <Nav />
            </div>
          </header>
          <main id="main-content">{children}</main>
          <footer className="site-footer">
            <div className="container footer-inner">
              <p>
                <strong>{SITE_NAME}</strong> — a six-month Go backend engineering programme for
                experienced developers who are new to Go.
              </p>
              <p className="footer-links">
                <Link href="/#curriculum">Curriculum</Link> · <Link href="/#faq">FAQ</Link> ·{' '}
                <Link href="/privacy">Privacy</Link> · <Link href="/terms">Terms</Link> ·{' '}
                <CookieSettingsButton /> · <Link href="/signin">Sign in</Link>
              </p>
            </div>
          </footer>
        </SessionProvider>
        <CookieConsent />
        <MetaPixel />
      </body>
    </html>
  );
}
