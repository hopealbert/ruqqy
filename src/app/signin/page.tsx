import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth, googleEnabled as oldGoogleEnabled } from '@/auth';
import SignInForm from '@/components/SignInForm';
import { apiEnabled } from '@/lib/api/flags';
import { getCurrentUser } from '@/lib/api/auth';
import { googleEnabled as apiGoogleEnabled, googleStartUrl } from '@/lib/api/client';

export const dynamic = 'force-dynamic';

// Only relative same-site destinations are accepted for ?next=.
function safeNext(raw: string | undefined): string | undefined {
  if (!raw) return undefined;
  if (!raw.startsWith('/') || raw.startsWith('//')) return undefined;
  return raw;
}

export default async function SignInPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string }>;
}) {
  const { next: rawNext } = await searchParams;
  const next = safeNext(rawNext);
  const useApiAuth = apiEnabled('AUTH');

  if (useApiAuth) {
    const me = await getCurrentUser();
    if (me) redirect(next || '/dashboard');
    const googleOn = await apiGoogleEnabled();
    return (
      <div className="container narrow">
        <h1>Sign in</h1>
        <p>Welcome back. Sign in with your email or username and password{googleOn ? ', or with Google' : ''}.</p>
        <SignInForm googleEnabled={googleOn} googleUrl={googleOn ? googleStartUrl() : null} useApiAuth next={next} />
        <p className="auth-alt">
          No account yet? <Link href="/signup">Create one</Link>
        </p>
      </div>
    );
  }

  const session = await auth();
  if (session?.user) {
    redirect(next || '/dashboard');
  }
  return (
    <div className="container narrow">
      <h1>Sign in</h1>
      <p>Welcome back. Sign in with your email or username and password{oldGoogleEnabled ? ', or with Google' : ''}.</p>
      <SignInForm googleEnabled={oldGoogleEnabled} next={next} />
      <p className="auth-alt">
        No account yet? <Link href="/signup">Create one</Link>
      </p>
    </div>
  );
}
