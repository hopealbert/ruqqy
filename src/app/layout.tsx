import type { Metadata } from 'next';
import { Suspense } from 'react';
import Link from 'next/link';
import { SessionProvider } from 'next-auth/react';
import localFont from 'next/font/local';
import './globals.css';
import { SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';
import { supportEmail } from '@/lib/email';
import { getAllPosts } from '@/lib/blog';
import Nav from '@/components/Nav';
import ConditionalFooter from '@/components/ConditionalFooter';
import PageViewTracker from '@/components/PageViewTracker';
import CookieConsent from '@/components/CookieConsent';
import CookieSettingsButton from '@/components/CookieSettingsButton';
import { publicGatewayUrl } from '@/lib/api/client';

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
  // Brand icon: amber "R" on ink, served from the site root so search
  // engines show it next to results (Google reads /favicon.ico and
  // the linked icon; the apple icon covers iOS home-screen saves).
  icons: {
    icon: [
      { url: '/favicon.ico' },
      { url: '/icon.png', type: 'image/png', sizes: '512x512' },
    ],
    apple: [{ url: '/apple-touch-icon.png', sizes: '180x180' }],
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  const support = supportEmail();
  const guides = getAllPosts().slice(0, 3);
  return (
    <html lang="en-GB" className={`${fraunces.variable} ${inter.variable}`}>
      <body>
        <a href="#main-content" className="skip-link">Skip to content</a>
        <SessionProvider>
          <div className="site-shell">
            <header className="site-header">
              <Nav supportEmail={support} />
            </header>
            <main id="main-content">{children}</main>
            <ConditionalFooter>
              <footer className="site-footer">
            <div className="container footer-grid">
              <div className="footer-mission">
                <p>
                  <strong>{SITE_NAME}</strong> is an online academy built on a simple belief:
                  serious, career-changing education should be structured, practical, and within
                  everyone&rsquo;s reach. We accomplish this with project-based programmes, graded
                  capstones, and verifiable certifications across Engineering, Content Creation,
                  Marketing, and Business.
                </p>
                <p>Ruqqy is independently run and student-supported.</p>
              </div>
              <nav className="footer-col" aria-label="Popular pathways">
                <h3>Popular Pathways</h3>
                <ul>
                  <li><Link href="/programme/go-backend-development">Go Backend Development</Link></li>
                  <li><Link href="/pathways/youtube-automation">YouTube Automation</Link></li>
                  <li><Link href="/pathways/facebook-ads-mastery">Facebook Ads Mastery</Link></li>
                  <li><Link href="/pathways/business-automation-with-ai">Business Automation with AI</Link></li>
                  <li><Link href="/pathways/full-stack-web-development">Full-Stack Web Development</Link></li>
                </ul>
              </nav>
              <nav className="footer-col" aria-label="The Academy">
                <h3>The Academy</h3>
                <ul>
                  <li><Link href="/#why-ruqqy">About</Link></li>
                  <li><Link href="/#curriculum">Curriculum</Link></li>
                  <li><Link href="/blog">Blog</Link></li>
                  <li><Link href="/#faq">FAQ</Link></li>
                  {support && (
                    <li><a href={`mailto:${support}`}>Contact</a></li>
                  )}
                </ul>
              </nav>
              <nav className="footer-col" aria-label="Guides">
                <h3>Guides</h3>
                <ul>
                  {guides.map((g) => (
                    <li key={g.slug}>
                      <Link href={`/blog/${g.slug}`}>{g.title}</Link>
                    </li>
                  ))}
                </ul>
              </nav>
            </div>
            <div className="container footer-bottom">
              <p>© {new Date().getFullYear()} {SITE_NAME}</p>
              <p className="footer-links">
                <Link href="/privacy">Privacy</Link> · <Link href="/terms">Terms</Link> ·{' '}
                <CookieSettingsButton /> · <Link href="/signin">Sign in</Link>
              </p>
            </div>
            </footer>
            </ConditionalFooter>
          </div>
        </SessionProvider>
        <CookieConsent />
        {/* Tracking, the Go way: ONE script tag loading the Go-served
            /tracking.js (Meta's verbatim base code, one fbq('init') per
            enabled pixel + PageView on first load, plus the AdSense
            loader only when advertising is on). The Go gateway renders
            it from the platform settings on every request, so a pixel
            added — or AdSense switched on — in admin is live on the
            next page load, with no rebuild and no redeploy. No consent
            gate (user decision 2026-11-14): it loads on visit. The URL
            is the public gateway origin (https://api.ruqqy.com in
            production, http://localhost:8080 in dev) — a URL the
            browser can reach, not the loopback the server uses. */}
        <script src={`${publicGatewayUrl()}/tracking.js`} async />
        <Suspense fallback={null}>
          <PageViewTracker />
        </Suspense>
      </body>
    </html>
  );
}
