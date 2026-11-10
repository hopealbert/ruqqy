'use client';
import { useEffect, useState } from 'react';

export default function SessionToggle({ lessonId }: { lessonId: string }) {
  const [completed, setCompleted] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    fetch('/api/progress/state')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (data) setCompleted(data.completedLessonIds.includes(lessonId));
        else setCompleted(false);
      })
      .catch(() => setCompleted(false));
  }, [lessonId]);

  async function toggle() {
    if (completed === null) return;
    setBusy(true);
    const next = !completed;
    const res = await fetch('/api/progress/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ lessonId, completed: next }),
    });
    if (res.ok) setCompleted(next);
    setBusy(false);
  }

  if (completed === null) return null;
  return (
    <button type="button" className={completed ? 'btn btn-done' : 'btn btn-primary'} onClick={toggle} disabled={busy}>
      {completed ? 'Completed — mark as not done' : 'Mark session complete'}
    </button>
  );
}
