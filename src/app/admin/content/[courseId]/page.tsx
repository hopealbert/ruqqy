import Link from 'next/link';
import { notFound } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { canManageCourse, getViewer } from '@/lib/permissions';
import { createDocument, createLesson, deleteCourse, deleteDocument, deleteLesson, moveLesson, updateCourse } from '../../actions';
import DeleteButton from '@/components/DeleteButton';

export const dynamic = 'force-dynamic';

export default async function AdminCoursePage({ params }: { params: Promise<{ courseId: string }> }) {
  const { courseId } = await params;
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!(await canManageCourse(viewer, courseId))) notFound();
  const course = await prisma.course.findUnique({
    where: { id: courseId },
    include: { lessons: { orderBy: { number: 'asc' } }, documents: { orderBy: { ordering: 'asc' } } },
  });
  if (!course) notFound();
  const programmes = await prisma.programme.findMany({
    where: viewer.programmeScope === 'ALL' ? undefined : { id: { in: viewer.programmeScope } },
    orderBy: { ordering: 'asc' },
    select: { id: true, title: true },
  });
  return (
    <>
      <p className="crumb"><Link href="/admin/content">Content</Link> / {course.code}</p>
      <h2>{course.code} — {course.title}</h2>

      <h3>Module settings</h3>
      <form action={updateCourse} className="admin-form">
        <input type="hidden" name="courseId" value={course.id} />
        <label>Title<input name="title" defaultValue={course.title} required /></label>
        <label>Slug<input name="slug" defaultValue={course.slug} required /></label>
        <label>Programme
          <select name="programmeId" defaultValue={course.programmeId}>
            {programmes.map((p) => (
              <option key={p.id} value={p.id}>{p.title}</option>
            ))}
          </select>
        </label>
        <label>Description<textarea name="description" rows={4} defaultValue={course.description} /></label>
        <label>Topics<textarea name="topics" rows={2} defaultValue={course.topics} /></label>
        <div className="form-row">
          <label>Semester<input name="semester" type="number" defaultValue={course.semester} /></label>
          <label>Block<input name="block" type="number" defaultValue={course.block} /></label>
          <label>Slot<input name="slot" defaultValue={course.slot} /></label>
          <label>Ordering<input name="ordering" type="number" defaultValue={course.ordering} /></label>
        </div>
        <label className="check"><input type="checkbox" name="published" defaultChecked={course.published} /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Save module</button>
      </form>
      <form action={deleteCourse}>
        <input type="hidden" name="courseId" value={course.id} />
        <DeleteButton label={`Delete ${course.code} and all its lessons`} confirmText={`Delete module ${course.code} with all lessons and documents? This cannot be undone.`} />
      </form>

      <h3>Lessons</h3>
      <table className="table">
        <thead><tr><th>#</th><th>Title</th><th>Published</th><th>Order</th><th></th><th></th></tr></thead>
        <tbody>
          {course.lessons.map((l) => (
            <tr key={l.id}>
              <td>{l.number}</td>
              <td>{l.title}</td>
              <td>{l.published ? 'Yes' : 'No'}</td>
              <td>
                <form action={moveLesson} className="inline-form">
                  <input type="hidden" name="lessonId" value={l.id} />
                  <button type="submit" name="direction" value="up" className="btn btn-secondary btn-xs" aria-label={`Move session ${l.number} up`}>↑</button>{' '}
                  <button type="submit" name="direction" value="down" className="btn btn-secondary btn-xs" aria-label={`Move session ${l.number} down`}>↓</button>
                </form>
              </td>
              <td><Link href={`/admin/content/${course.id}/lessons/${l.id}`}>Edit</Link></td>
              <td>
                <form action={deleteLesson}>
                  <input type="hidden" name="lessonId" value={l.id} />
                  <DeleteButton label="Delete" confirmText={`Delete session ${l.number} (${l.title})?`} />
                </form>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <h4>Add a lesson</h4>
      <form action={createLesson} className="admin-form">
        <input type="hidden" name="courseId" value={course.id} />
        <div className="form-row">
          <label>Number<input name="number" type="number" required defaultValue={course.lessons.length + 1} /></label>
          <label>Title<input name="title" required /></label>
        </div>
        <label>Body (Markdown)<textarea name="body" rows={8} /></label>
        <label className="check"><input type="checkbox" name="published" defaultChecked /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Create lesson</button>
      </form>

      <h3>Module documents</h3>
      <table className="table">
        <thead><tr><th>Kind</th><th>Title</th><th>Published</th><th></th><th></th></tr></thead>
        <tbody>
          {course.documents.map((d) => (
            <tr key={d.id}>
              <td>{d.kind}</td>
              <td>{d.title}</td>
              <td>{d.published ? 'Yes' : 'No'}</td>
              <td><Link href={`/admin/content/${course.id}/documents/${d.id}`}>Edit</Link></td>
              <td>
                <form action={deleteDocument}>
                  <input type="hidden" name="docId" value={d.id} />
                  <DeleteButton label="Delete" confirmText={`Delete document "${d.title}"?`} />
                </form>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <h4>Add a document</h4>
      <form action={createDocument} className="admin-form">
        <input type="hidden" name="courseId" value={course.id} />
        <div className="form-row">
          <label>Kind<input name="kind" required placeholder="quizzes / project / exam / appendices / overview" /></label>
          <label>Title<input name="title" required /></label>
        </div>
        <label>Body (Markdown)<textarea name="body" rows={6} /></label>
        <button type="submit" className="btn btn-primary btn-sm">Create document</button>
      </form>
    </>
  );
}
