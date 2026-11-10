import Link from 'next/link';
import { notFound } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { canManageCourse, getViewer } from '@/lib/permissions';
import { updateDocument } from '../../../../actions';
import MarkdownEditor from '@/components/MarkdownEditor';

export const dynamic = 'force-dynamic';

export default async function AdminDocumentPage({ params }: { params: Promise<{ courseId: string; docId: string }> }) {
  const { courseId, docId } = await params;
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!(await canManageCourse(viewer, courseId))) notFound();
  const doc = await prisma.courseDocument.findUnique({ where: { id: docId }, include: { course: true } });
  if (!doc || doc.courseId !== courseId) notFound();
  return (
    <>
      <p className="crumb"><Link href="/admin/content">Content</Link> / <Link href={`/admin/content/${courseId}`}>{doc.course.code}</Link> / {doc.kind}</p>
      <h2>Edit document — {doc.title}</h2>
      <form action={updateDocument} className="admin-form">
        <input type="hidden" name="docId" value={doc.id} />
        <label>Title<input name="title" defaultValue={doc.title} required /></label>
        <MarkdownEditor name="body" initial={doc.body} />
        <label className="check"><input type="checkbox" name="published" defaultChecked={doc.published} /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Save document</button>
      </form>
    </>
  );
}
