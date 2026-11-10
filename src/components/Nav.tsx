'use client';
import Link from 'next/link';
import { useSession, signOut } from 'next-auth/react';

export default function Nav() {
  const { data: session, status } = useSession();
  const user = session?.user;
  if (status === 'loading') return <nav className="site-nav" aria-label="Main" />;
  return (
    <nav className="site-nav" aria-label="Main">
      {user ? (
        <>
          <Link href="/dashboard">Dashboard</Link>
          <Link href="/calendar">Calendar</Link>
          <Link href="/programme/study-calendar">Programme</Link>
          <Link href="/account">Account</Link>
          {(user.role === 'ADMIN' || user.staff) && <Link href="/admin">Admin</Link>}
          <button type="button" className="nav-signout" onClick={() => signOut({ callbackUrl: '/' })}>
            Sign out
          </button>
        </>
      ) : (
        <>
          <Link href="/#curriculum">Curriculum</Link>
          <Link href="/#how-it-works">How it works</Link>
          <Link href="/#faq">FAQ</Link>
          <Link href="/signin" className="nav-signin">Sign in</Link>
          <Link href="/signup" className="btn btn-primary btn-sm">Get started</Link>
        </>
      )}
    </nav>
  );
}
