import type { Metadata } from 'next';
import Link from 'next/link';
import { SessionProvider } from 'next-auth/react';
import localFont from 'next/font/local';
import './globals.css';
import { SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';
import { supportEmail } from '@/lib/email';
import Nav from '@/components/Nav';
import MetaPixel from '@/components/MetaPixel';
import CookieConsent from '@/components/CookieConsent';
import CookieSettingsButton from '@/components/CookieSettingsButton';

// Self-hosted variable fonts (latin subset). next/font/google fetches at
// build time and its loader failed on Vercel's builders; local files make
// the build deterministic everywhere.
const fraunces = localFont({
  src: './fonts/fraunces.woff2',
  weight: '500 700',
  variable: '--font-display',
  display: 'swap',
});

const inter = localFont({
  src: './fonts/inter.woff2',
  weight: '400 700',
  variable: '--font-sans',
  display: 'swap',
});

export const metadata: Metadata = {
  title: { default: SITE_NAME, template: `%s · ${SITE_NAME}` },
  description: SITE_DESCRIPTION,
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  const support = supportEmail();
  return (
    <html lang="en-GB" className={`${fraunces.variable} ${inter.variable}`}>
      <body>
        <a href="#main-content" className="skip-link">Skip to content</a>
        <SessionProvider>
          <header className="site-header">
            <div className="container header-inner">
              <Link href="/" className="brand">
                <span className="brand-mark">R</span>
                <span className="brand-text">
                  Ruqqi
                  <small>Academy</small>
                </span>
              </Link>
              <Nav />
            </div>
          </header>
          <main id="main-content">{children}</main>
          <footer className="site-footer">
            <div className="container footer-inner">
              <p>
                <strong>{SITE_NAME}</strong> — practical, career-focused programmes you follow in
                your browser: guided sessions, graded projects, a production capstone and a
                verifiable certificate.
              </p>
              <p className="footer-links">
                <Link href="/#programmes">Programmes</Link> · <Link href="/#how-it-works">About</Link> ·{' '}
                <Link href="/privacy">Privacy</Link> · <Link href="/terms">Terms</Link>
                {support && (
                  <>
                    {' '}· <a href={`mailto:${support}`}>Contact</a>
                  </>
                )}{' '}
                · <CookieSettingsButton /> · <Link href="/signin">Sign in</Link>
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
