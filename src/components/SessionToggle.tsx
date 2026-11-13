'use client';
import { useState } from 'react';

// Mark-complete button for the Go path. The learning API has no endpoint
// listing which sessions are complete and no un-complete, so this button
// does not fetch prior state: it offers "mark complete" and, once saved,
// shows the completed state. Completion is idempotent server-side, so
// pressing it again for an already-complete session is a safe no-op.
export default function SessionToggle({ lessonId }: { lessonId: string }) {
  const [completed, setCompleted] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  async function markComplete() {
    setBusy(true);
    setError('');
    const res = await fetch('/api/progress/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ lessonId, completed: true }),
    });
    if (res.ok) setCompleted(true);
    else setError('Could not save your progress. Please try again.');
    setBusy(false);
  }

  return (
    <>
      <button
        type="button"
        className={completed ? 'btn btn-done' : 'btn btn-primary'}
        onClick={markComplete}
        disabled={busy || completed}
      >
        {completed ? 'Completed ✓' : busy ? 'Saving…' : 'Mark session complete'}
      </button>
      {error && <p className="form-error" role="alert">{error}</p>}
    </>
  );
}
