import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getPublishedCourses } from '@/lib/catalogue';
import { getUserProgress } from '@/lib/progress';
import { MILESTONES } from '@/lib/curriculum-meta';
import MilestoneList from '@/components/MilestoneList';
import { apiEnabled } from '@/lib/api/flags';
import { getCurrentUser } from '@/lib/api/auth';
import { getLearningCalendar } from '@/lib/api/learning';

export const dynamic = 'force-dynamic';

/** Weeks derived from the catalogue: each module runs 4 weeks, two modules
 *  per block in parallel; semesters are 13 weeks (12 teaching + assessment). */
function courseWeeks(semester: number, block: number): string {
  const start = (semester - 1) * 13 + (block - 1) * 4 + 1;
  return `Weeks ${start}–${start + 3}`;
}

export default async function CalendarPage() {
  if (apiEnabled('CALENDAR')) return <GoCalendarPage />;
  return <LegacyCalendarPage />;
}

// --- New path: learning calendar (relative weeks + milestone states) --------
async function GoCalendarPage() {
  const me = await getCurrentUser();
  if (!me) redirect('/signin');
  const calendar = await getLearningCalendar();
  if (!calendar) redirect('/signin');
  const milestones = calendar.milestones.map((m) => ({ key: m.key, label: m.label, detail: m.detail }));
  const doneKeys = calendar.milestones.filter((m) => m.done).map((m) => m.key);
  return (
    <div className="container">
      <h1>Study calendar & milestones</h1>
      <p>Two courses in parallel, four hours a day, six days a week. Week 1 starts the day you start.</p>
      <table className="table">
        <thead>
          <tr><th>When</th><th>Module</th><th>Sessions done</th></tr>
        </thead>
        <tbody>
          {calendar.modules.map((c) => (
            <tr key={c.course_slug}>
              <td>{c.weeks}</td>
              <td>{c.course_code} — {c.title}</td>
              <td>{c.completed} / {c.total}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p>Week 13 and Week 26 are assessment weeks: the Semester 1 demo and the capstone defence.</p>

      <h2>Project milestones</h2>
      <MilestoneList milestones={milestones} doneKeys={doneKeys} />
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyCalendarPage() {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const [courses, progress] = await Promise.all([getPublishedCourses(), getUserProgress(session.user.id)]);
  return (
    <div className="container">
      <h1>Study calendar & milestones</h1>
      <p>Two courses in parallel, four hours a day, six days a week. Week 1 starts the day you start.</p>
      <table className="table">
        <thead>
          <tr><th>When</th><th>Module</th><th>Sessions done</th></tr>
        </thead>
        <tbody>
          {courses.map((c) => {
            const done = c.lessons.filter((l) => progress.completedLessonIds.has(l.id)).length;
            return (
              <tr key={c.id}>
                <td>{courseWeeks(c.semester, c.block)}</td>
                <td>{c.code} — {c.title}</td>
                <td>{done} / {c.lessons.length}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
      <p>Week 13 and Week 26 are assessment weeks: the Semester 1 demo and the capstone defence.</p>

      <h2>Project milestones</h2>
      <MilestoneList milestones={MILESTONES} doneKeys={[...progress.doneMilestones]} />
    </div>
  );
}
