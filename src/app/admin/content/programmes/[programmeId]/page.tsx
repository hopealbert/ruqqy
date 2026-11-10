import Link from 'next/link';
import { notFound } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { canCreateProgramme, canManageProgramme, getViewer } from '@/lib/permissions';
import { createCourse, deleteProgramme, updateProgramme } from '../../../actions';
import DeleteButton from '@/components/DeleteButton';

export const dynamic = 'force-dynamic';

export default async function AdminProgrammePage({ params }: { params: Promise<{ programmeId: string }> }) {
  const { programmeId } = await params;
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!canManageProgramme(viewer, programmeId)) notFound();
  const programme = await prisma.programme.findUnique({
    where: { id: programmeId },
    include: {
      courses: {
        orderBy: { ordering: 'asc' },
        include: { _count: { select: { lessons: true, documents: true } } },
      },
    },
  });
  if (!programme) notFound();
  const canCreate = canCreateProgramme(viewer);
  return (
    <>
      <p className="crumb"><Link href="/admin/content">Content</Link> / {programme.title}</p>
      <h2>{programme.title}</h2>
      <p className="form-note">
        Price: set under <Link href="/admin/pricing">Pricing & discounts</Link> (currently{' '}
        {Number(programme.price).toFixed(2)}). Enrolment in this programme opens every module below.
      </p>

      <h3>Programme settings</h3>
      <form action={updateProgramme} className="admin-form">
        <input type="hidden" name="programmeId" value={programme.id} />
        <label>Title<input name="title" defaultValue={programme.title} required /></label>
        <label>Slug<input name="slug" defaultValue={programme.slug} required /></label>
        <label>Description<textarea name="description" rows={4} defaultValue={programme.description} /></label>
        <div className="form-row">
          <label>Ordering<input name="ordering" type="number" defaultValue={programme.ordering} /></label>
        </div>
        <label className="check"><input type="checkbox" name="published" defaultChecked={programme.published} /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Save programme</button>
      </form>
      <form action={deleteProgramme}>
        <input type="hidden" name="programmeId" value={programme.id} />
        <DeleteButton
          label={`Delete ${programme.title}`}
          confirmText={`Delete the programme "${programme.title}"? It must have no modules and no orders. This cannot be undone.`}
        />
      </form>

      <h3>Modules in this programme</h3>
      <table className="table">
        <thead><tr><th>Code</th><th>Module</th><th>Lessons</th><th>Documents</th><th>Published</th><th></th></tr></thead>
        <tbody>
          {programme.courses.map((c) => (
            <tr key={c.id}>
              <td>{c.code}</td>
              <td>{c.title}</td>
              <td>{c._count.lessons}</td>
              <td>{c._count.documents}</td>
              <td>{c.published ? 'Yes' : 'No'}</td>
              <td><Link href={`/admin/content/${c.id}`}>Manage</Link></td>
            </tr>
          ))}
          {programme.courses.length === 0 && (
            <tr><td colSpan={6}>No modules yet.</td></tr>
          )}
        </tbody>
      </table>

      {canCreate && (<>
      <h4>Add a module to this programme</h4>
      <form action={createCourse} className="admin-form">
        <input type="hidden" name="programmeId" value={programme.id} />
        <label>Code (unique, e.g. YT101)<input name="code" required /></label>
        <label>Title<input name="title" required /></label>
        <label>Description<textarea name="description" rows={3} /></label>
        <label>Topics<input name="topics" /></label>
        <div className="form-row">
          <label>Semester<input name="semester" type="number" defaultValue={1} min={1} /></label>
          <label>Block<input name="block" type="number" defaultValue={1} min={1} /></label>
          <label>Slot<input name="slot" defaultValue="A" /></label>
        </div>
        <label className="check"><input type="checkbox" name="published" defaultChecked /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Create module</button>
      </form>
      </>)}
    </>
  );
}
