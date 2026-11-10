import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth, googleEnabled } from '@/auth';
import SignInForm from '@/components/SignInForm';

export const dynamic = 'force-dynamic';

export default async function SignInPage() {
  const session = await auth();
  if (session?.user) {
    redirect('/dashboard');
  }
  return (
    <div className="container narrow">
      <h1>Sign in</h1>
      <p>Welcome back. Sign in with your email or username and password{googleEnabled ? ', or with Google' : ''}.</p>
      <SignInForm googleEnabled={googleEnabled} />
      <p className="auth-alt">
        No account yet? <Link href="/signup">Create one</Link>
      </p>
    </div>
  );
}
