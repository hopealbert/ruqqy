'use client';
import { useEffect, useRef } from 'react';
import { useSession } from 'next-auth/react';
import { fbqTrack } from '@/lib/tracking';

export default function LessonViewTracker({ courseCode, lessonNumber }: { courseCode: string; lessonNumber: number }) {
  const { data: session } = useSession();
  const fired = useRef(false);
  useEffect(() => {
    if (session?.user && !fired.current) {
      fired.current = true;
      fbqTrack('ViewContent', { content_ids: [`${courseCode}-${lessonNumber}`], content_type: 'lesson' });
    }
  }, [session, courseCode, lessonNumber]);
  return null;
}
