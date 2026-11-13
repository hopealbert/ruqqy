import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { getCurrency } from '@/lib/payments';
import { createDiscountCode, deleteDiscountCode, setDiscountActive, updateCurrency, updateProgrammePrice } from '../actions';
import { canManagePricing, getViewer } from '@/lib/permissions';
import DeleteButton from '@/components/DeleteButton';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { listProgrammes } from '@/lib/api/catalogue';
import { getPricing } from '@/lib/api/commerce';
import { listAdminUsers, listDiscounts, listOrders } from '@/lib/api/learning';
import {
  createDiscountCode as createDiscountCodeGo,
  deleteDiscountCode as deleteDiscountCodeGo,
  setDiscountActive as setDiscountActiveGo,
  updateProgrammePrice as updateProgrammePriceGo,
} from '../go-actions';

export const dynamic = 'force-dynamic';

const fmtDate = (d: string) => d.slice(0, 10);

export default async function AdminPricingPage() {
  if (apiEnabled('ADMIN_PRICING')) return <GoAdminPricingPage />;
  return <LegacyAdminPricingPage />;
}

// --- New path: catalogue prices + commerce discounts/orders -----------------
// Known gaps: currency has no admin write endpoint (shown read-only from
// the pricing read); order rows carry a user id, not an email — emails
// are resolved from the user list where available.
async function GoAdminPricingPage() {
  const viewer = await getGoViewer();
  if (!viewer || !canManagePricing(viewer)) redirect('/admin');
  const [programmes, codes, orders, users] = await Promise.all([
    listProgrammes(),
    listDiscounts(),
    listOrders(50),
    listAdminUsers(100),
  ]);
  const emailById = new Map(users.map((u) => [u.id, u.email]));
  const titleById = new Map(programmes.map((p) => [p.id, p.title]));
  const codeById = new Map(codes.map((c) => [c.id, c.code]));
  const currencyBySlug = new Map<string, string>();
  await Promise.all(
    programmes.map(async (p) => {
      const pr = await getPricing(p.slug);
      if (pr) currencyBySlug.set(p.slug, pr.currency);
    }),
  );
  const currency = currencyBySlug.values().next().value || 'USD';
  return (
    <>
      <h2>Pricing & discounts</h2>
      <p className="form-note">
        Pricing is per programme: each programme carries its own price and its own checkout, and a
        completed order enrols the learner in that programme, opening every module inside it.
        While a programme price is 0, its checkout completes with no payment. The charge step lives
        in the commerce service — that is where a payment processor will be wired in later.
      </p>

      <h3>Programme prices ({currency})</h3>
      <p className="form-note">Currency is read from the pricing API; there is no admin endpoint to change it yet.</p>
      <div className="price-list">
        {programmes.map((p) => (
          <form key={p.id} action={updateProgrammePriceGo} className="price-row">
            <span className="price-course">
              <strong>{p.title}</strong> (/{p.slug}){p.published ? '' : ' (unpublished)'}
            </span>
            <label>
              Price
              <input name="price" type="number" step="0.01" min={0} defaultValue={Number(p.price).toFixed(2)} />
            </label>
            <input type="hidden" name="programmeSlug" value={p.slug} />
            <button type="submit" className="btn btn-secondary btn-sm">Save</button>
          </form>
        ))}
        {programmes.length === 0 && <p>No programmes yet.</p>}
      </div>

      <h3>Discount codes</h3>
      <p className="form-note">A code with no programme scope works on every programme; a scoped code works only at that programme's checkout.</p>
      {codes.length === 0 ? <p>No discount codes yet.</p> : (
        <table className="table">
          <thead><tr><th>Code</th><th>Scope</th><th>Type</th><th>Value</th><th>Active</th><th>Expires</th><th>Max</th><th>Redeemed</th><th></th><th></th></tr></thead>
          <tbody>
            {codes.map((c) => (
              <tr key={c.id}>
                <td>{c.code}</td>
                <td>{c.programme_id ? (titleById.get(c.programme_id) || c.programme_id) : 'All programmes'}</td>
                <td>{c.type}</td>
                <td>{c.type === 'PERCENT' ? `${c.value}%` : Number(c.value).toFixed(2)}</td>
                <td>{c.active ? 'Yes' : 'No'}</td>
                <td>{c.expires_at ? fmtDate(c.expires_at) : '—'}</td>
                <td>{c.max_redemptions ?? '—'}</td>
                <td>{c.redeemed_count}</td>
                <td>
                  <form action={setDiscountActiveGo}>
                    <input type="hidden" name="discountId" value={c.id} />
                    <input type="hidden" name="active" value={c.active ? 'false' : 'true'} />
                    <button type="submit" className="btn btn-secondary btn-sm">{c.active ? 'Deactivate' : 'Activate'}</button>
                  </form>
                </td>
                <td>
                  <form action={deleteDiscountCodeGo}>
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
      <form action={createDiscountCodeGo} className="admin-form">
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
                <td>{o.created_at.slice(0, 16).replace('T', ' ')}</td>
                <td>{emailById.get(o.user_id) || o.user_id.slice(0, 8)}</td>
                <td>{titleById.get(o.programme_id) || o.programme_id.slice(0, 8)}</td>
                <td>{o.currency} {Number(o.subtotal).toFixed(2)}</td>
                <td>{o.discount_code_id ? (codeById.get(o.discount_code_id) || '—') : '—'}</td>
                <td>{o.discount_amount ? `−${Number(o.discount_amount).toFixed(2)}` : '—'}</td>
                <td>{o.currency} {Number(o.total).toFixed(2)}</td>
                <td>{o.status}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminPricingPage() {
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
                <td>{c.expiresAt ? c.expiresAt.toISOString().slice(0, 10) : '—'}</td>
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
