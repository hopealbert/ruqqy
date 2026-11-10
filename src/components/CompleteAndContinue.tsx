'use client';
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';

// End-of-session action: mark this session complete and move on — to the
// next session when there is one, otherwise back to the course page.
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
  const [completed, setCompleted] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    fetch('/api/progress/state')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => setCompleted(data ? data.completedLessonIds.includes(lessonId) : false))
      .catch(() => setCompleted(false));
  }, [lessonId]);

  async function completeAndContinue() {
    setBusy(true);
    setError('');
    if (!completed) {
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
      setCompleted(true);
    }
    router.push(nextHref || courseHref);
  }

  if (completed === null) return null;
  return (
    <div className="session-finish card">
      <h2>Finished this session?</h2>
      {completed ? (
        <p role="status">This session is marked complete. {nextHref ? 'Carry on when you are ready.' : 'That was the last session in this course.'}</p>
      ) : (
        <p>Mark it complete to record your progress{nextHref ? ' and move straight to the next session.' : ' — that completes this course’s sessions.'}</p>
      )}
      <div className="cookie-actions">
        <button type="button" className="btn btn-primary" onClick={completeAndContinue} disabled={busy}>
          {busy ? 'Saving…' : completed ? (nextHref ? 'Continue to next session' : 'Back to the course') : (nextHref ? 'Mark complete and continue' : 'Mark complete')}
        </button>
        <Link href={courseHref} className="btn btn-secondary">Back to the course</Link>
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </div>
  );
}
