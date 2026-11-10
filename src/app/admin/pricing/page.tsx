import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { getCurrency } from '@/lib/payments';
import { createDiscountCode, deleteDiscountCode, setDiscountActive, updateCurrency, updateProgrammePrice } from '../actions';
import { canManagePricing, getViewer } from '@/lib/permissions';
import DeleteButton from '@/components/DeleteButton';

export const dynamic = 'force-dynamic';

const fmtDate = (d: Date) => d.toISOString().slice(0, 10);

export default async function AdminPricingPage() {
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!canManagePricing(viewer)) redirect('/admin');
  const [currency, programmes, codes, orders] = await Promise.all([
    getCurrency(),
    prisma.programme.findMany({ orderBy: { ordering: 'asc' }, select: { id: true, slug: true, title: true, price: true, published: true } }),
    prisma.discountCode.findMany({ orderBy: { createdAt: 'desc' }, include: { programme: { select: { title: true } } } }),
    prisma.order.findMany({
      orderBy: { createdAt: 'desc' },
      take: 50,
      include: { user: { select: { email: true } }, discountCode: { select: { code: true } }, programme: { select: { title: true } } },
    }),
  ]);
  return (
    <>
      <h2>Pricing & discounts</h2>
      <p className="form-note">
        Pricing is per programme: each programme carries its own price and its own checkout, and a
        completed order enrols the learner in that programme, opening every module inside it.
        While a programme price is 0, its checkout completes with no payment. The charge step lives
        in one place (processCharge in the payments library) — that is where a payment processor
        will be wired in later.
      </p>

      <h3>Programme prices ({currency})</h3>
      <div className="price-list">
        {programmes.map((p) => (
          <form key={p.id} action={updateProgrammePrice} className="price-row">
            <span className="price-course">
              <strong>{p.title}</strong> (/{p.slug}){p.published ? '' : ' (unpublished)'}
            </span>
            <label>
              Price
              <input name="price" type="number" step="0.01" min={0} defaultValue={Number(p.price).toFixed(2)} />
            </label>
            <input type="hidden" name="programmeId" value={p.id} />
            <button type="submit" className="btn btn-secondary btn-sm">Save</button>
          </form>
        ))}
        {programmes.length === 0 && <p>No programmes yet.</p>}
      </div>

      <h3>Currency</h3>
      <form action={updateCurrency} className="admin-form">
        <div className="form-row">
          <label>Currency (one for all programmes)<input name="currency" defaultValue={currency} maxLength={3} /></label>
        </div>
        <button type="submit" className="btn btn-primary btn-sm">Save currency</button>
      </form>

      <h3>Discount codes</h3>
      <p className="form-note">A code with no programme scope works on every programme; a scoped code works only at that programme's checkout.</p>
      {codes.length === 0 ? <p>No discount codes yet.</p> : (
        <table className="table">
          <thead><tr><th>Code</th><th>Scope</th><th>Type</th><th>Value</th><th>Active</th><th>Expires</th><th>Max</th><th>Redeemed</th><th></th><th></th></tr></thead>
          <tbody>
            {codes.map((c) => (
              <tr key={c.id}>
                <td>{c.code}</td>
                <td>{c.programme ? c.programme.title : 'All programmes'}</td>
                <td>{c.type}</td>
                <td>{c.type === 'PERCENT' ? `${c.value}%` : c.value.toFixed(2)}</td>
                <td>{c.active ? 'Yes' : 'No'}</td>
                <td>{c.expiresAt ? fmtDate(c.expiresAt) : '—'}</td>
                <td>{c.maxRedemptions ?? '—'}</td>
                <td>{c.redeemedCount}</td>
                <td>
                  <form action={setDiscountActive}>
                    <input type="hidden" name="discountId" value={c.id} />
                    <input type="hidden" name="active" value={c.active ? 'false' : 'true'} />
                    <button type="submit" className="btn btn-secondary btn-sm">{c.active ? 'Deactivate' : 'Activate'}</button>
                  </form>
                </td>
                <td>
                  <form action={deleteDiscountCode}>
                    <input type="hidden" name="discountId" value={c.id} />
                    <DeleteButton label="Delete" confirmText={`Delete discount code ${c.code}?`} />
                  </form>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <h4>Create a discount code</h4>
      <form action={createDiscountCode} className="admin-form">
        <div className="form-row">
          <label>Code<input name="code" required placeholder="e.g. LAUNCH25" /></label>
          <label>Type
            <select name="type">
              <option value="PERCENT">Percent off</option>
              <option value="FIXED">Fixed amount off</option>
            </select>
          </label>
          <label>Value<input name="value" type="number" step="0.01" min={0} required /></label>
        </div>
        <div className="form-row">
          <label>Scope
            <select name="programmeId" defaultValue="">
              <option value="">All programmes</option>
              {programmes.map((p) => (
                <option key={p.id} value={p.id}>{p.title}</option>
              ))}
            </select>
          </label>
          <label>Expires (optional)<input name="expiresAt" type="date" /></label>
          <label>Max redemptions (optional)<input name="maxRedemptions" type="number" min={1} /></label>
        </div>
        <button type="submit" className="btn btn-primary btn-sm">Create code</button>
      </form>

      <h3>Recent orders</h3>
      {orders.length === 0 ? <p>No orders yet.</p> : (
        <table className="table">
          <thead><tr><th>Date</th><th>User</th><th>Programme</th><th>Subtotal</th><th>Code</th><th>Discount</th><th>Total</th><th>Status</th></tr></thead>
          <tbody>
            {orders.map((o) => (
              <tr key={o.id}>
                <td>{o.createdAt.toISOString().slice(0, 16).replace('T', ' ')}</td>
                <td>{o.user.email}</td>
                <td>{o.programme.title}</td>
                <td>{o.currency} {o.subtotal.toFixed(2)}</td>
                <td>{o.discountCode?.code || '—'}</td>
                <td>{o.discountAmount ? `−${o.discountAmount.toFixed(2)}` : '—'}</td>
                <td>{o.currency} {o.total.toFixed(2)}</td>
                <td>{o.status}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}
