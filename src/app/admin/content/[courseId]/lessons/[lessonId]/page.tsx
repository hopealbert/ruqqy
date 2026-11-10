import Link from 'next/link';
import { notFound } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { canManageCourse, getViewer } from '@/lib/permissions';
import { updateLesson } from '../../../../actions';
import MarkdownEditor from '@/components/MarkdownEditor';

export const dynamic = 'force-dynamic';

export default async function AdminLessonPage({ params }: { params: Promise<{ courseId: string; lessonId: string }> }) {
  const { courseId, lessonId } = await params;
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!(await canManageCourse(viewer, courseId))) notFound();
  const lesson = await prisma.lesson.findUnique({ where: { id: lessonId }, include: { course: true } });
  if (!lesson || lesson.courseId !== courseId) notFound();
  return (
    <>
      <p className="crumb"><Link href="/admin/content">Content</Link> / <Link href={`/admin/content/${courseId}`}>{lesson.course.code}</Link> / Session {lesson.number}</p>
      <h2>Edit session {lesson.number}</h2>
      <form action={updateLesson} className="admin-form">
        <input type="hidden" name="lessonId" value={lesson.id} />
        <div className="form-row">
          <label>Number<input name="number" type="number" defaultValue={lesson.number} /></label>
          <label>Title<input name="title" defaultValue={lesson.title} required /></label>
        </div>
        <MarkdownEditor name="body" initial={lesson.body} />
        <label>Videos (JSON array — leave blank to keep current; tick to clear)
          <textarea name="videos" rows={4} defaultValue="" placeholder='[{"session":1,"title":"…","channel":"…","url":"https://…","duration":"","note":""}]' />
        </label>
        <label className="check"><input type="checkbox" name="clearVideos" /> Clear videos</label>
        <label className="check"><input type="checkbox" name="published" defaultChecked={lesson.published} /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Save lesson</button>
      </form>
      <p><Link href={`/courses/${lesson.course.slug}/sessions/${lesson.number}`}>View the session page</Link></p>
    </>
  );
}
