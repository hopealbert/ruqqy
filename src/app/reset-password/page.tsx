import ResetPasswordForm from '@/components/ResetPasswordForm';

export const dynamic = 'force-dynamic';

export default async function ResetPasswordPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>;
}) {
  const { token } = await searchParams;
  return (
    <div className="container narrow">
      <h1>Choose a new password</h1>
      <p>Set a new password for your account. You will sign in with it straight away afterwards.</p>
      <ResetPasswordForm token={token || ''} />
    </div>
  );
}
