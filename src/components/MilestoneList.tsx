'use client';
import { useState } from 'react';
import type { Milestone } from '@/lib/curriculum-meta';

export default function MilestoneList({ milestones, doneKeys }: { milestones: Milestone[]; doneKeys: string[] }) {
  const [done, setDone] = useState<Set<string>>(new Set(doneKeys));
  async function toggle(key: string) {
    const next = !done.has(key);
    const res = await fetch('/api/progress/milestone', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ key, done: next }),
    });
    if (res.ok) {
      setDone((prev) => {
        const copy = new Set(prev);
        if (next) copy.add(key);
        else copy.delete(key);
        return copy;
      });
    }
  }
  return (
    <ul className="milestone-list">
      {milestones.map((m) => (
        <li key={m.key} className={done.has(m.key) ? 'is-done' : ''}>
          <label>
            <input type="checkbox" checked={done.has(m.key)} onChange={() => toggle(m.key)} />
            <span>
              <strong>{m.label}</strong>
              <small>{m.detail}</small>
            </span>
          </label>
        </li>
      ))}
    </ul>
  );
}
