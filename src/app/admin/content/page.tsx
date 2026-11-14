import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { createProgramme } from '../actions';
import { canCreateProgramme, getViewer, hasAnyProgrammeScope } from '@/lib/permissions';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { getProgramme, listProgrammes } from '@/lib/api/catalogue';
import { listBlogPosts, getSitePage, listGeneralBoard, getProgrammeBoard } from '@/lib/api/content';
import { listWaitlist } from '@/lib/api/learning';
import {
  createAnnouncement,
  createBlogPost,
  createProgramme as createProgrammeGo,
  deleteAnnouncement,
  unpublishBlogPost,
} from '../go-actions';
import WaitlistExport from '@/components/WaitlistExport';
import DeleteButton from '@/components/DeleteButton';

export const dynamic = 'force-dynamic';

const PAGE_SLUGS = ['faq', 'why-ruqqy', 'about', 'contact'];

export default async function AdminContentPage() {
  if (apiEnabled('ADMIN_CONTENT')) return <GoAdminContentPage />;
  return <LegacyAdminContentPage />;
}

// --- New path: catalogue programmes + content blog/pages/boards/waitlist ----
// Known gaps (API, not UI): the catalogue list shows published
// programmes only (unpublished ones are invisible here); the blog list
// shows published posts only (drafts are invisible — publish/unpublish
// of a draft is impossible without knowing its slug); course-document
// counts have no read endpoint; site-page editing is not wired yet.
async function GoAdminContentPage() {
  const viewer = await getGoViewer();
  if (!viewer || !hasAnyProgrammeScope(viewer)) redirect('/admin');
  const programmes = await listProgrammes();
  const inScope = viewer.programmeScope === 'ALL'
    ? programmes
    : programmes.filter((p) => viewer.programmeScope.includes(p.id));
  const details = new Map<string, Awaited<ReturnType<typeof getProgramme>>>();
  await Promise.all(
    inScope.map(async (p) => {
      details.set(p.slug, await getProgramme(p.slug));
    }),
  );
  const canCreate = canCreateProgramme(viewer);
  const [posts, pages, generalBoard, waitlist] = await Promise.all([
    listBlogPosts(),
    Promise.all(PAGE_SLUGS.map((slug) => getSitePage(slug))),
    listGeneralBoard(),
    listWaitlist(),
  ]);
  const programmeBoards = new Map<string, Awaited<ReturnType<typeof getProgrammeBoard>>>();
  await Promise.all(
    inScope.map(async (p) => {
      try {
        programmeBoards.set(p.slug, await getProgrammeBoard(p.slug));
      } catch {
        programmeBoards.set(p.slug, null);
      }
    }),
  );
  return (
    <>
      <h2>Content — programmes & modules</h2>
      <p className="form-note">
        A programme is the product a learner enrols in; its modules hold the lessons and
        documents. Content access for staff is granted per programme.
      </p>
      {inScope.map((p) => {
        const detail = details.get(p.slug);
        const modules = detail?.modules ?? [];
        return (
          <section key={p.id}>
            <h3>{p.title}</h3>
            <p className="form-note">
              /{p.slug} · {p.published ? 'Published' : 'Unpublished'} · price set under Pricing & discounts
            </p>
            <table className="table">
              <thead><tr><th>Code</th><th>Module</th><th>Lessons</th><th>Published</th></tr></thead>
              <tbody>
                {modules.map((c) => (
                  <tr key={c.id}>
                    <td>{c.code}</td>
                    <td>{c.title}</td>
                    <td>{c.lesson_count ?? '—'}</td>
                    <td>{c.published ? 'Yes' : 'No'}</td>
                  </tr>
                ))}
                {modules.length === 0 && (
                  <tr><td colSpan={4}>No modules yet.</td></tr>
                )}
              </tbody>
            </table>
          </section>
        );
      })}
      {inScope.length === 0 && <p>No programmes are in your granted scope.</p>}

      {canCreate && (<>
      <h3>Add a programme</h3>
      <form action={createProgrammeGo} className="admin-form">
        <label>Title<input name="title" required /></label>
        <label>Slug (optional — derived from the title)<input name="slug" /></label>
        <label>Description<textarea name="description" rows={3} /></label>
        <label className="check"><input type="checkbox" name="published" defaultChecked /> Published</label>
        <button type="submit" className="btn btn-primary btn-sm">Create programme</button>
      </form>
      </>)}

      <h2>Blog</h2>
      <p className="form-note">
        Published posts only — drafts are not listed by the content API yet. New posts start as drafts.
      </p>
      {posts.length === 0 ? <p>No published posts.</p> : (
        <table className="table">
          <thead><tr><th>Title</th><th>Category</th><th>Status</th><th>Published</th><th></th></tr></thead>
          <tbody>
            {posts.map((post) => (
              <tr key={post.id}>
                <td>{post.title}<small className="cell-sub">/{post.slug}</small></td>
                <td>{post.category}</td>
                <td>{post.status}</td>
                <td>{post.published_at ? post.published_at.slice(0, 10) : '—'}</td>
                <td>
                  <form action={unpublishBlogPost}>
                    <input type="hidden" name="slug" value={post.slug} />
                    <button type="submit" className="btn btn-secondary btn-sm">Unpublish</button>
                  </form>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <h3>New draft post</h3>
      <form action={createBlogPost} className="admin-form">
        <div className="form-row">
          <label>Title<input name="title" required /></label>
          <label>Slug<input name="slug" required placeholder="e.g. my-first-post" /></label>
          <label>Category
            <select name="category">
              <option>Engineering</option>
              <option>Creator</option>
              <option>Marketing</option>
              <option>Business</option>
            </select>
          </label>
        </div>
        <label>Excerpt<input name="excerpt" required /></label>
        <label>Body (Markdown)<textarea name="body" rows={6} required /></label>
        <button type="submit" className="btn btn-primary btn-sm">Create draft</button>
      </form>

      <h2>Marketing pages</h2>
      <p className="form-note">Page editing is not wired yet — the list below is read-only for now.</p>
      <table className="table">
        <thead><tr><th>Page</th><th>Title</th><th>Blocks</th></tr></thead>
        <tbody>
          {pages.map((page, i) => (
            <tr key={PAGE_SLUGS[i]}>
              <td>/{PAGE_SLUGS[i]}</td>
              <td>{page ? page.title : '—'}</td>
              <td>{page ? page.blocks.length : '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>

      <h2>Information boards</h2>
      <h3>General board</h3>
      {generalBoard.length === 0 ? <p>No announcements.</p> : (
        <ul className="plain-list">
          {generalBoard.map((a) => (
            <li key={a.id}>
              <strong>{a.title}</strong> — {a.published_at ? a.published_at.slice(0, 10) : 'unpublished'}
              <form action={deleteAnnouncement} style={{ display: 'inline', marginLeft: '0.5rem' }}>
                <input type="hidden" name="announcementId" value={a.id} />
                <DeleteButton label="Unpublish" confirmText={`Unpublish announcement "${a.title}"?`} />
              </form>
            </li>
          ))}
        </ul>
      )}
      {inScope.map((p) => {
        const board = programmeBoards.get(p.slug);
        return (
          <div key={p.id}>
            <h3>{p.title} board</h3>
            {!board ? <p>Board unavailable.</p> : board.length === 0 ? <p>No announcements.</p> : (
              <ul className="plain-list">
                {board.map((a) => (
                  <li key={a.id}>
                    <strong>{a.title}</strong> — {a.published_at ? a.published_at.slice(0, 10) : 'unpublished'}
                    <form action={deleteAnnouncement} style={{ display: 'inline', marginLeft: '0.5rem' }}>
                      <input type="hidden" name="announcementId" value={a.id} />
                      <DeleteButton label="Unpublish" confirmText={`Unpublish announcement "${a.title}"?`} />
                    </form>
                  </li>
                ))}
              </ul>
            )}
          </div>
        );
      })}
      <h3>New announcement</h3>
      <form action={createAnnouncement} className="admin-form">
        <div className="form-row">
          <label>Board
            <select name="programmeSlug" defaultValue="">
              <option value="">General board</option>
              {inScope.map((p) => (
                <option key={p.id} value={p.slug}>{p.title}</option>
              ))}
            </select>
          </label>
          <label>Title<input name="title" required /></label>
        </div>
        <label>Body<textarea name="body" rows={3} required /></label>
        <button type="submit" className="btn btn-primary btn-sm">Publish announcement</button>
      </form>

      <h2>Waitlist</h2>
      <p className="form-note">{waitlist.length} signup{waitlist.length === 1 ? '' : 's'}.</p>
      <WaitlistExport signups={waitlist} />
      {waitlist.length === 0 ? <p>No waitlist signups yet.</p> : (
        <table className="table">
          <thead><tr><th>Email</th><th>Programme</th><th>Signed up</th></tr></thead>
          <tbody>
            {waitlist.map((s) => (
              <tr key={s.id}>
                <td>{s.email}</td>
                <td>{s.programme}</td>
                <td>{s.created_at.slice(0, 10)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminContentPage() {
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
