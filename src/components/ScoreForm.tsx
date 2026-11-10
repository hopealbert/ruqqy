'use client';
import { useState } from 'react';

interface Initial {
  exercises: number;
  quizzes: number;
  project: number;
  exam: number;
  weightedTotal: number;
  passed: boolean;
}

export default function ScoreForm({ courseId, courseCode, initial }: { courseId: string; courseCode: string; initial?: Initial }) {
  const [values, setValues] = useState({
    exercises: initial?.exercises ?? 0,
    quizzes: initial?.quizzes ?? 0,
    project: initial?.project ?? 0,
    exam: initial?.exam ?? 0,
  });
  const [result, setResult] = useState<{ weightedTotal: number; passed: boolean } | null>(
    initial ? { weightedTotal: initial.weightedTotal, passed: initial.passed } : null,
  );
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    const res = await fetch('/api/progress/score', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ courseId, ...values }),
    });
    const data = await res.json().catch(() => ({}));
    if (res.ok) setResult({ weightedTotal: data.weightedTotal, passed: data.passed });
    else setError(data.error || 'Could not save the score.');
    setBusy(false);
  }

  const fields = [
    ['exercises', 'Session exercises (20%)'],
    ['quizzes', 'Checkpoint quizzes (15%)'],
    ['project', 'Course project (35%)'],
    ['exam', 'Final exam (30%)'],
  ] as const;

  return (
    <form className="score-form" onSubmit={submit}>
      <h3>{courseCode} — record your marks</h3>
      <div className="score-grid">
        {fields.map(([key, label]) => (
          <label key={key}>
            {label}
            <input
              type="number"
              min={0}
              max={100}
              step="any"
              value={values[key]}
              onChange={(e) => setValues((v) => ({ ...v, [key]: Number(e.target.value) }))}
            />
          </label>
        ))}
      </div>
      <button type="submit" className="btn btn-primary btn-sm" disabled={busy}>
        {busy ? 'Saving…' : 'Save score'}
      </button>
      {result && (
        <p className={result.passed ? 'score-result pass' : 'score-result fail'} role="status">
          Weighted total: <strong>{result.weightedTotal}%</strong> — {result.passed ? 'Passed (70% required)' : 'Not yet at the 70% pass mark'}
        </p>
      )}
      {error && <p className="form-error" role="alert">{error}</p>}
    </form>
  );
}
