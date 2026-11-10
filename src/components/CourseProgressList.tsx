'use client';
import Link from 'next/link';
import { useEffect, useState } from 'react';

interface LessonItem {
  id: string;
  number: number;
  title: string;
}

export default function CourseProgressList({ courseSlug, lessons }: { courseSlug: string; lessons: LessonItem[] }) {
  const [done, setDone] = useState<Set<string>>(new Set());
  useEffect(() => {
    fetch('/api/progress/state')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (data) setDone(new Set(data.completedLessonIds));
      })
      .catch(() => undefined);
  }, []);
  return (
    <ol className="session-list">
      {lessons.map((l) => (
        <li key={l.id} className={done.has(l.id) ? 'is-done' : ''}>
          <Link href={`/courses/${courseSlug}/sessions/${l.number}`}>
            <span className="session-no">{l.number}</span>
            <span className="session-title">{l.title}</span>
            <span className="session-state">{done.has(l.id) ? 'Completed' : ''}</span>
          </Link>
        </li>
      ))}
    </ol>
  );
}
