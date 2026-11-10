import Link from 'next/link';
import { googleEnabled } from '@/auth';
import SignUpForm from '@/components/SignUpForm';

export const dynamic = 'force-dynamic';

export default function SignUpPage() {
  return (
    <div className="container narrow">
      <h1>Create your account</h1>
      <p>One account for every programme. After signing up, choose a programme and enrol — one enrolment opens every module in it.</p>
      <SignUpForm googleEnabled={googleEnabled} />
      <p className="auth-alt">
        Already registered? <Link href="/signin">Sign in</Link>
      </p>
    </div>
  );
}
