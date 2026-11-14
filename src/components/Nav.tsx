'use client';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useSession, signOut } from 'next-auth/react';
import { useEffect, useRef, useState } from 'react';

// Compact freeCodeCamp-pattern header: search on the left, the wordmark in
// the centre, and on the right a visible Blog link, ONE Menu dropdown that
// carries the whole navigation (contents adapt to the visitor / student /
// admin), and the sign-in/join actions or the user's avatar chip.
//
// The menu's role-specific data (resume URL, permission-scoped admin
// links) is computed server-side by /api/me from the real permission
// model; this component only renders it. Dark mode, Community and
// Certificates are deliberately absent — they do not exist yet.

interface AdminItem {
  href: string;
  label: string;
}

interface MeData {
  signedIn?: boolean;
  resumeUrl: string | null;
  admin: AdminItem[] | null;
  name?: string | null;
  email?: string | null;
}

interface MenuLink {
  href: string;
  label: string;
}

export default function Nav({ supportEmail }: { supportEmail: string | null }) {
  const { data: session, status } = useSession();
  const user = session?.user;
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const [me, setMe] = useState<MeData | null>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);

  // Close on navigation.
  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  // Close on outside click or Escape (returning focus to the button).
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false);
        buttonRef.current?.focus();
      }
    };
    document.addEventListener('mousedown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('mousedown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open ]);

  // Role-specific menu data. /api/me is flag-gated (API_ME): under the
  // new path it reads the identity token pair, so it is also the signal
  // that a BFF-signed-in user exists (next-auth knows nothing about that
  // session). Fetched on mount, not only for next-auth sessions.
  useEffect(() => {
    let cancelled = false;
    fetch('/api/me')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (!cancelled && data) {
          setMe({
            resumeUrl: data.resumeUrl ?? null,
            admin: data.admin ?? null,
            signedIn: data.signedIn === true,
            name: data.name ?? null,
            email: data.email ?? null,
          });
        }
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [status, pathname]);

  const signedIn = me?.signedIn === true || (status === 'authenticated' && !!user);
  const displayName = me?.name || me?.email || user?.name || user?.email || '';

  // The Curriculum page (/curriculum) repeats the programme pages, so it
  // is intentionally NOT in the menu — the programme is the single
  // source for the curriculum.
  const visitorLinks: MenuLink[] = [
    { href: '/programmes', label: 'All Programmes' },
    { href: '/why-ruqqy', label: 'Why Ruqqy' },
    { href: '/blog', label: 'Blog' },
    { href: '/faq', label: 'FAQ' },
    { href: '/contact', label: 'Contact' },
  ];

  const studentLinks: MenuLink[] = [
    ...(me?.resumeUrl ? [{ href: me.resumeUrl, label: 'Continue Learning' }] : []),
    { href: '/dashboard', label: 'Dashboard' },
    { href: '/dashboard', label: 'My Programmes' },
    { href: '/scores', label: 'My Scores' },
    { href: '/calendar', label: 'Study Calendar' },
    { href: '/blog', label: 'Blog' },
    { href: '/faq', label: 'FAQ' },
    { href: '/account', label: 'Settings' },
  ];

  const links = signedIn ? studentLinks : visitorLinks;
  const adminItems = signedIn ? me?.admin : null;
  const initial = displayName.trim().charAt(0).toUpperCase() || 'R';

  // Current-page detection for the active highlighting: home anchors are
  // "current" on the homepage itself, Blog covers its articles, the Admin
  // overview matches exactly (its sub-pages light their own items), and
  // everything else matches its path or anything nested under it.
  const isCurrent = (href: string): boolean => {
    if (!pathname) return false;
    if (href.startsWith('/#')) return pathname === '/';
    if (href === '/blog') return pathname === '/blog' || pathname.startsWith('/blog/');
    if (href === '/admin') return pathname === '/admin';
    return pathname === href || pathname.startsWith(`${href}/`);
  };

  return (
    <div className="container header-bar">
      <form className="header-search" action="/search" method="get" role="search">
        <label className="sr-only" htmlFor="site-search">
          Search programmes, lessons and topics
        </label>
        <input
          id="site-search"
          type="search"
          name="q"
          placeholder="Search programmes, lessons, topics…"
          autoComplete="off"
        />
      </form>

      <Link href="/" className="brand brand-header" aria-label="Ruqqy — home">
        <span className="brand-mark">R</span>
        <span className="brand-wordmark">
          Ruqqy
        </span>
      </Link>

      <div className="header-actions">
        {/* Small screens only: the search input leaves the header below
            820px (see globals.css), so this magnifier opens /search
            instead — the header stays one row tall. */}
        <Link href="/search" className="header-search-btn" aria-label="Search programmes, lessons and topics">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <line x1="16.5" y1="16.5" x2="21" y2="21" />
          </svg>
        </Link>
        <Link href="/blog" className="header-blog" aria-current={isCurrent('/blog') ? 'page' : undefined}>
          Blog
        </Link>

        <div className="menu-wrap" ref={wrapRef}>
          <button
            ref={buttonRef}
            type="button"
            className="menu-btn"
            aria-haspopup="true"
            aria-expanded={open}
            onClick={() => setOpen((v) => !v)}
          >
            Menu
          </button>
          {open && (
            <div className="menu-panel" role="menu" aria-label="Site menu">
              {links.map((l) => (
                <Link
                  key={l.label}
                  href={l.href}
                  className="menu-item"
                  role="menuitem"
                  aria-current={isCurrent(l.href) ? 'page' : undefined}
                  onClick={() => setOpen(false)}
                >
                  {l.label}
                </Link>
              ))}
              {!signedIn && (
                <Link
                  href="/signup"
                  className="menu-item menu-item-join"
                  role="menuitem"
                  onClick={() => setOpen(false)}
                >
                  Join free
                </Link>
              )}
              {adminItems && adminItems.length > 0 && (
                <>
                  <div className="menu-sep" aria-hidden="true" />
                  <p className="menu-head">Admin</p>
                  {adminItems.map((l) => (
                    <Link
                      key={l.href}
                      href={l.href}
                      className="menu-item"
                      role="menuitem"
                      aria-current={isCurrent(l.href) ? 'page' : undefined}
                      onClick={() => setOpen(false)}
                    >
                      {l.label}
                    </Link>
                  ))}
                </>
              )}
              {signedIn && (
                <>
                  <div className="menu-sep" aria-hidden="true" />
                  <button
                    type="button"
                    className="menu-item"
                    role="menuitem"
                    onClick={async () => {
                      // Clear the BFF token pair first (no-op on the old
                      // path), then the next-auth session.
                      try {
                        await fetch('/api/auth/signout', { method: 'POST' });
                      } catch {}
                      await signOut({ callbackUrl: '/' });
                    }}
                  >
                    Sign out
                  </button>
                </>
              )}
            </div>
          )}
        </div>

        {status !== 'loading' &&
          (signedIn ? (
            <Link href="/account" className="avatar-chip" aria-label="Your account">
              {initial}
            </Link>
          ) : (
            <>
              <Link href="/signin" className="nav-signin-dark">
                Sign in
              </Link>
              <Link href="/signup" className="btn btn-primary btn-sm header-join">
                Join free
              </Link>
            </>
          ))}
      </div>
    </div>
  );
}
