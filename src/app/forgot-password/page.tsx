import Link from 'next/link';
import ForgotPasswordForm from '@/components/ForgotPasswordForm';

export const dynamic = 'force-dynamic';

export default function ForgotPasswordPage() {
  return (
    <div className="container narrow">
      <h1>Reset your password</h1>
      <p>
        Enter the email address on your account and we will send a link to set a new password.
        The link expires after one hour and can be used once.
      </p>
      <ForgotPasswordForm />
      <p className="auth-alt">
        Remembered it after all? <Link href="/signin">Sign in</Link>
      </p>
    </div>
  );
}
