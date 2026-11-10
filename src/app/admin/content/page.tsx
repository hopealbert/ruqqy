import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { createProgramme } from '../actions';
import { canCreateProgramme, getViewer, hasAnyProgrammeScope } from '@/lib/permissions';

export const dynamic = 'force-dynamic';

export default async function AdminContentPage() {
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!hasAnyProgrammeScope(viewer)) redirect('/admin');
  const programmes = await prisma.programme.findMany({
    where: viewer.programmeScope === 'ALL' ? undefined : { id: { in: viewer.programmeScope } },
    orderBy: { ordering: 'asc' },
    include: {
      courses: {
        orderBy: { ordering: 'asc' },
        include: { _count: { select: { lessons: true, documents: true } } },
      },
    },
  });
  const canCreate = canCreateProgramme(viewer);
  return (
    <>
      <h2>Content — programmes & modules</h2>
      <p className="form-note">
        A programme is the product a learner enrols in; its modules hold the lessons and
        documents. Content access for staff is granted per programme.
      </p>
      {programmes.map((p) => (
        <section key={p.id}>
          <h3>
            {p.title}{' '}
            <Link href={`/admin/content/programmes/${p.id}`}>Manage programme</Link>
          </h3>
          <p className="form-note">
            /{p.slug} · {p.published ? 'Published' : 'Unpublished'} · price set under Pricing & discounts
          </p>
          <table className="table">
            <thead><tr><th>Code</th><th>Module</th><th>Lessons</th><th>Documents</th><th>Published</th><th></th></tr></thead>
            <tbody>
              {p.courses.map((c) => (
                <tr key={c.id}>
                  <td>{c.code}</td>
                  <td>{c.title}</td>
                  <td>{c._count.lessons}</td>
                  <td>{c._count.documents}</td>
                  <td>{c.published ? 'Yes' : 'No'}</td>
                  <td><Link href={`/admin/content/${c.id}`}>Manage</Link></td>
                </tr>
              ))}
              {p.courses.length === 0 && (
                <tr><td colSpan={6}>No modules yet — add one from the programme page.</td></tr>
              )}
            </tbody>
          </table>
        </section>
      ))}
      {programmes.length === 0 && <p>No programmes are in your granted scope.</p>}

      {canCreate && (<>
      <h3>Add a programme</h3>
      <form action={createProgramme} className="admin-form">
        <label>Title<input name="title" required /></label>
        <label>Slug (optional — derived from the title)<input name="slug" /></label>
        <label>Description<textarea name="description" rows={3} /></label>
        <label className="check"><input type="checkbox" name="published" defaultChecked /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Create programme</button>
      </form>
      </>)}
    </>
  );
}
