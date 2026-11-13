import Link from 'next/link';
import { googleEnabled as oldGoogleEnabled } from '@/auth';
import SignUpForm from '@/components/SignUpForm';
import { apiEnabled } from '@/lib/api/flags';
import { googleEnabled as apiGoogleEnabled, googleStartUrl } from '@/lib/api/client';

export const dynamic = 'force-dynamic';

export default async function SignUpPage() {
  const useApiAuth = apiEnabled('AUTH');
  if (useApiAuth) {
    const googleOn = await apiGoogleEnabled();
    return (
      <div className="container narrow">
        <h1>Create your account</h1>
        <p>One account for every programme. After signing up, choose a programme and enrol — one enrolment opens every module in it.</p>
        <SignUpForm googleEnabled={googleOn} googleUrl={googleOn ? googleStartUrl() : null} useApiAuth />
        <p className="auth-alt">
          Already registered? <Link href="/signin">Sign in</Link>
        </p>
      </div>
    );
  }
  return (
    <div className="container narrow">
      <h1>Create your account</h1>
      <p>One account for every programme. After signing up, choose a programme and enrol — one enrolment opens every module in it.</p>
      <SignUpForm googleEnabled={oldGoogleEnabled} />
      <p className="auth-alt">
        Already registered? <Link href="/signin">Sign in</Link>
      </p>
    </div>
  );
}
