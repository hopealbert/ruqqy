'use client';
import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';

// End-of-session action: mark this session complete and move on — to the
// next session when there is one, otherwise back to the course page.
// Completion is idempotent, so this is safe to press for a session that
// is already complete. (The learning API exposes no completed-state
// read, so the button does not try to show whether this session was
// already done.)
export default function CompleteAndContinue({
  lessonId,
  nextHref,
  courseHref,
}: {
  lessonId: string;
  nextHref: string | null;
  courseHref: string;
}) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  async function completeAndContinue() {
    setBusy(true);
    setError('');
    const res = await fetch('/api/progress/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ lessonId, completed: true }),
    });
    if (!res.ok) {
      setError('Could not save your progress. Please try again.');
      setBusy(false);
      return;
    }
    router.push(nextHref || courseHref);
  }

  return (
    <div className="session-finish card">
      <h2>Finished this session?</h2>
      <p>Mark it complete to record your progress{nextHref ? ' and move straight to the next session.' : ' — that completes this course’s sessions.'}</p>
      <div className="cookie-actions">
        <button type="button" className="btn btn-primary" onClick={completeAndContinue} disabled={busy}>
          {busy ? 'Saving…' : nextHref ? 'Mark complete and continue' : 'Mark complete'}
        </button>
        <Link href={courseHref} className="btn btn-secondary">Back to the course</Link>
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </div>
  );
}
