// Admin server actions for the Go path (Phase 6, Worker 2). Mirrors
// src/app/admin/actions.ts, but every write goes through the gateway
// and every permission check runs against the JWT grants (the services
// re-check them too). Throws on failure, like the legacy actions.
//
// Not ported (no endpoint exists — see the Phase 6 report): delete user,
// reset user progress, currency editing, contact-submission reads.
'use server';

import { revalidatePath } from 'next/cache';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import { getGoViewer } from '@/lib/api/viewer';
import { listAdminUsers, listSettings } from '@/lib/api/learning';
import { isValidPixelId, parseMetaPixels, serialiseMetaPixels, type MetaPixelEntry } from '@/lib/meta-pixels';
import {
  PERMISSION,
  SIMPLE_PERMISSIONS,
  canCreateProgramme,
  canManagePricing,
  canManageProgramme,
  canManageSettings,
  canManageUsers,
  type Viewer,
} from '@/lib/permissions';

async function requireViewer(): Promise<Viewer> {
  const viewer = await getGoViewer();
  if (!viewer || !viewer.staff) throw new Error('Staff only');
  return viewer;
}

async function requireSuperAdmin(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!viewer.superAdmin) throw new Error('Super admin only');
  return viewer;
}

async function requireUsers(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManageUsers(viewer)) throw new Error('Missing the manage-users grant.');
  return viewer;
}

async function requirePricing(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManagePricing(viewer)) throw new Error('Missing the manage-pricing grant.');
  return viewer;
}

async function requireSettings(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManageSettings(viewer)) throw new Error('Missing the manage-settings grant.');
  return viewer;
}

/** Staff with MANAGE_USERS may not touch super-admin accounts. */
async function guardTargetNotSuperAdmin(viewer: Viewer, targetId: string) {
  if (viewer.superAdmin) return;
  const users = await listAdminUsers(100);
  const target = users.find((u) => u.id === targetId);
  if (target?.role === 'ADMIN') throw new Error('Staff cannot modify super-admin accounts.');
}

async function adminCount(): Promise<number> {
  const users = await listAdminUsers(100);
  return users.filter((u) => u.role === 'ADMIN').length;
}

function toError(e: unknown, fallback: string): Error {
  const err = e as ApiError;
  return new Error(err?.message || fallback);
}

// ---------- Users ----------

export async function setUserRole(formData: FormData) {
  const me = await requireSuperAdmin();
  const id = String(formData.get('userId'));
  const role = String(formData.get('role')) === 'ADMIN' ? 'ADMIN' : 'USER';
  if (role === 'USER') {
    if ((await adminCount()) <= 1) throw new Error('Cannot demote the last admin.');
    if (id === me.id) throw new Error('You cannot demote yourself.');
  }
  try {
    await gatewayFetch(`/api/v1/identity/admin/users/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: { role },
    });
  } catch (e) {
    throw toError(e, 'Could not change the role.');
  }
  revalidatePath('/admin/users');
  revalidatePath(`/admin/users/${id}`);
}

export async function setUserAccess(formData: FormData) {
  const viewer = await requireUsers();
  const id = String(formData.get('userId'));
  await guardTargetNotSuperAdmin(viewer, id);
  const access = String(formData.get('access')) === 'true';
  try {
    await gatewayFetch(`/api/v1/identity/admin/users/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: { access },
    });
  } catch (e) {
    throw toError(e, 'Could not change access.');
  }
  revalidatePath('/admin/users');
  revalidatePath(`/admin/users/${id}`);
}

export async function setStaffPermissions(formData: FormData) {
  await requireSuperAdmin();
  const targetId = String(formData.get('userId') || '');
  const permissions: { permission: string; programme_id: string | null }[] = [];
  for (const p of SIMPLE_PERMISSIONS) {
    if (formData.get(`perm_${p.key}`)) permissions.push({ permission: p.key, programme_id: null });
  }
  if (formData.get('programmes_all')) {
    permissions.push({ permission: PERMISSION.MANAGE_COURSES, programme_id: null });
  } else {
    for (const pid of formData.getAll('programmeIds')) {
      permissions.push({ permission: PERMISSION.MANAGE_COURSES, programme_id: String(pid) });
    }
  }
  try {
    await gatewayFetch(`/api/v1/identity/admin/users/${encodeURIComponent(targetId)}/permissions`, {
      method: 'PUT',
      body: { permissions },
    });
  } catch (e) {
    throw toError(e, 'Could not save staff access.');
  }
  revalidatePath(`/admin/users/${targetId}`);
}

// ---------- Content: programmes ----------

export async function createProgramme(formData: FormData) {
  await requireViewer();
  const viewer = await getGoViewer();
  if (!viewer || !canCreateProgramme(viewer)) {
    throw new Error('Creating a programme needs the all-programmes grant.');
  }
  const title = String(formData.get('title') || '').trim();
  const slugRaw = String(formData.get('slug') || '').trim();
  const slug = slugRaw || title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
  const description = String(formData.get('description') || '');
  const published = formData.get('published') === 'on';
  if (!title || !slug) throw new Error('A title is required.');
  try {
    await gatewayFetch('/api/v1/catalogue/programmes', {
      method: 'POST',
      body: { slug, title, description, published },
    });
  } catch (e) {
    throw toError(e, 'Could not create the programme.');
  }
  revalidatePath('/admin/content');
}

export async function updateProgrammePrice(formData: FormData) {
  await requirePricing();
  const slug = String(formData.get('programmeSlug') || '');
  const price = Number(formData.get('price'));
  if (!slug || !Number.isFinite(price) || price < 0) throw new Error('A valid price is required.');
  try {
    await gatewayFetch(`/api/v1/catalogue/programmes/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: { price },
    });
  } catch (e) {
    throw toError(e, 'Could not update the price.');
  }
  revalidatePath('/admin/pricing');
  revalidatePath('/admin/content');
}

// ---------- Pricing: discount codes ----------

export async function createDiscountCode(formData: FormData) {
  await requirePricing();
  const code = String(formData.get('code') || '').trim().toUpperCase();
  const type = String(formData.get('type') || 'PERCENT') === 'FIXED' ? 'FIXED' : 'PERCENT';
  const value = Number(formData.get('value'));
  const programmeId = String(formData.get('programmeId') || '') || undefined;
  const expiresRaw = String(formData.get('expiresAt') || '');
  const maxRaw = String(formData.get('maxRedemptions') || '');
  if (!code || !Number.isFinite(value) || value < 0) throw new Error('A code and a valid value are required.');
  try {
    await gatewayFetch('/api/v1/commerce/admin/discounts', {
      method: 'POST',
      body: {
        code,
        type,
        value,
        ...(programmeId ? { programme_id: programmeId } : {}),
        ...(expiresRaw ? { expires_at: new Date(expiresRaw).toISOString() } : {}),
        ...(maxRaw ? { max_redemptions: Number(maxRaw) } : {}),
      },
    });
  } catch (e) {
    throw toError(e, 'Could not create the discount code.');
  }
  revalidatePath('/admin/pricing');
}

export async function setDiscountActive(formData: FormData) {
  await requirePricing();
  const id = String(formData.get('discountId') || '');
  const active = String(formData.get('active')) === 'true';
  try {
    await gatewayFetch(`/api/v1/commerce/admin/discounts/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: { active },
    });
  } catch (e) {
    throw toError(e, 'Could not update the discount code.');
  }
  revalidatePath('/admin/pricing');
}

export async function deleteDiscountCode(formData: FormData) {
  // Delete = deactivate, per the catalogue convention (never a hard delete).
  await requirePricing();
  const id = String(formData.get('discountId') || '');
  try {
    await gatewayFetch(`/api/v1/commerce/admin/discounts/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  } catch (e) {
    throw toError(e, 'Could not deactivate the discount code.');
  }
  revalidatePath('/admin/pricing');
}

// ---------- Content: blog / announcements / waitlist ----------

export async function unpublishBlogPost(formData: FormData) {
  const viewer = await requireViewer();
  if (!viewer.superAdmin) throw new Error('Super admin only');
  const slug = String(formData.get('slug') || '');
  try {
    await gatewayFetch(`/api/v1/content/blog/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: { status: 'draft' },
    });
  } catch (e) {
    throw toError(e, 'Could not unpublish the post.');
  }
  revalidatePath('/admin/content');
}

export async function createBlogPost(formData: FormData) {
  const viewer = await requireViewer();
  if (!viewer.superAdmin) throw new Error('Super admin only');
  const slug = String(formData.get('slug') || '').trim();
  const title = String(formData.get('title') || '').trim();
  const excerpt = String(formData.get('excerpt') || '').trim();
  const body = String(formData.get('body') || '');
  const category = String(formData.get('category') || 'Engineering');
  if (!slug || !title || !excerpt || !body) throw new Error('Slug, title, excerpt and body are required.');
  try {
    await gatewayFetch('/api/v1/content/blog', {
      method: 'POST',
      body: { slug, title, excerpt, body, category, status: 'draft' },
    });
  } catch (e) {
    throw toError(e, 'Could not create the draft post.');
  }
  revalidatePath('/admin/content');
}

export async function createAnnouncement(formData: FormData) {
  const viewer = await requireViewer();
  const programmeSlug = String(formData.get('programmeSlug') || '');
  const title = String(formData.get('title') || '').trim();
  const body = String(formData.get('body') || '').trim();
  if (!title || !body) throw new Error('Title and body are required.');
  // Programme boards need a MANAGE_COURSES grant for that programme (or
  // ADMIN); the general board needs ADMIN or MANAGE_SETTINGS. The content
  // service enforces the exact grant; the check here only shapes the UI.
  if (!viewer.superAdmin) {
    if (programmeSlug) {
      const programmes = await import('@/lib/api/catalogue').then((m) => m.listProgrammes());
      const programme = programmes.find((p) => p.slug === programmeSlug);
      if (!programme || !canManageProgramme(viewer, programme.id)) {
        throw new Error('That programme board is outside your granted scope.');
      }
    } else if (!viewer.permissions.has(PERMISSION.MANAGE_SETTINGS)) {
      throw new Error('The general board needs the manage-settings grant.');
    }
  }
  try {
    await gatewayFetch('/api/v1/content/announcements', {
      method: 'POST',
      body: { programme_slug: programmeSlug || undefined, title, body, published: true },
    });
  } catch (e) {
    throw toError(e, 'Could not create the announcement.');
  }
  revalidatePath('/admin/content');
}

export async function deleteAnnouncement(formData: FormData) {
  await requireViewer();
  const id = String(formData.get('announcementId') || '');
  try {
    await gatewayFetch(`/api/v1/content/announcements/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  } catch (e) {
    throw toError(e, 'Could not unpublish the announcement.');
  }
  revalidatePath('/admin/content');
}

// ---------- Platform: settings ----------

/** Known settings keys (platform service closed set). Values are never
 *  echoed back to the UI; an empty field leaves the key unchanged. */
const KNOWN_SETTING_KEYS = [
  'adsense_publisher_id',
  'adsense_slot_blog_list',
  'adsense_slot_blog_post',
  'meta_pixel_id',
  'meta_capi_token',
  'meta_test_event_code',
  'resend_api_key',
  'support_email',
] as const;

export async function updateSettings(formData: FormData) {
  await requireSettings();
  const settings: { key: string; value: string }[] = [];
  for (const key of KNOWN_SETTING_KEYS) {
    const value = String(formData.get(`setting_${key}`) || '');
    if (value) settings.push({ key, value });
  }
  if (settings.length === 0) return;
  try {
    await gatewayFetch('/api/v1/platform/admin/settings', {
      method: 'PUT',
      body: { settings },
    });
  } catch (e) {
    throw toError(e, 'Could not update settings.');
  }
  revalidatePath('/admin/system');
}

// ---------- Platform: Google AdSense ----------

/**
 * Switch Google AdSense advertising on or off. Writes the
 * adsense_enabled flag only — the publisher ID stays stored, so
 * switching off never loses the ID and switching back on needs no
 * re-entry. Advertising is off by default; an ID alone never turns
 * ads on. The change is live on the next page load — no rebuild, no
 * redeploy. MANAGE_SETTINGS only; the service re-checks the grant
 * too.
 *
 * Form field: adsense_enabled ("true" | "false").
 */
export async function setAdSenseEnabled(formData: FormData) {
  await requireSettings();
  const value = String(formData.get('adsense_enabled') || '');
  if (value !== 'true' && value !== 'false') {
    throw new Error('Invalid advertising switch value.');
  }
  try {
    await gatewayFetch('/api/v1/platform/admin/settings', {
      method: 'PUT',
      body: { settings: [{ key: 'adsense_enabled', value }] },
    });
  } catch (e) {
    throw toError(e, 'Could not change the advertising switch.');
  }
  revalidatePath('/admin/system');
}

// ---------- Platform: ad pixels (meta_pixels list) ----------

/**
 * Manage one entry of the meta_pixels settings list (add, update,
 * enable, disable, remove). The action re-reads the current list
 * from the platform service and merges the change server-side, so a
 * token already stored is never exposed to the browser: a blank
 * token field keeps the stored value. MANAGE_SETTINGS only; the
 * service re-checks the grant too.
 *
 * Form fields: pixel_action (add|update|enable|disable|remove),
 * pixel_id, label, capi_access_token, enabled. For add, `enabled`
 * is a checkbox ('on' when checked). For update it is a select:
 * '' keeps the current state, 'enabled'/'disabled' set it.
 * The list takes effect immediately — no rebuild, no redeploy.
 */
export async function manageMetaPixel(formData: FormData) {
  await requireSettings();
  const action = String(formData.get('pixel_action') || '');
  const pixelId = String(formData.get('pixel_id') || '').trim();
  if (!isValidPixelId(pixelId)) throw new Error('Pixel ID must be the numeric ID from Meta Events Manager.');
  if (!['add', 'update', 'enable', 'disable', 'remove'].includes(action)) {
    throw new Error('Unknown pixel action.');
  }
  let list: MetaPixelEntry[] = [];
  try {
    const settings = await listSettings();
    const row = settings.find((s) => s.key === 'meta_pixels');
    list = parseMetaPixels(row?.value);
  } catch (e) {
    throw toError(e, 'Could not read the current pixel list.');
  }
  const idx = list.findIndex((p) => p.pixelId === pixelId);
  if (action === 'add') {
    if (idx >= 0) throw new Error('That Pixel ID is already in the list.');
    const label = String(formData.get('label') || '').trim();
    const token = String(formData.get('capi_access_token') || '');
    if (!label || label.length > 64) throw new Error('Label is required (max 64 characters).');
    if (!token) throw new Error('A CAPI access token is required for a new pixel.');
    list.push({ pixelId, hasToken: true, label, enabled: formData.get('enabled') === 'on', token });
  } else if (idx < 0) {
    throw new Error('That Pixel ID is not in the list.');
  } else if (action === 'remove') {
    list = list.filter((p) => p.pixelId !== pixelId);
  } else if (action === 'enable') {
    list[idx].enabled = true;
  } else if (action === 'disable') {
    list[idx].enabled = false;
  } else {
    // update: blank label/token keep the stored values; enabled
    // only changes when the select names a state.
    const label = String(formData.get('label') || '').trim();
    const token = String(formData.get('capi_access_token') || '');
    if (label) {
      if (label.length > 64) throw new Error('Label is too long (max 64 characters).');
      list[idx].label = label;
    }
    if (token) {
      list[idx].token = token;
      list[idx].hasToken = true;
    }
    const enabledRaw = String(formData.get('enabled') || '');
    if (enabledRaw === 'enabled') list[idx].enabled = true;
    else if (enabledRaw === 'disabled') list[idx].enabled = false;
  }
  try {
    await gatewayFetch('/api/v1/platform/admin/settings', {
      method: 'PUT',
      body: { settings: [{ key: 'meta_pixels', value: serialiseMetaPixels(list) }] },
    });
  } catch (e) {
    throw toError(e, 'Could not update ad pixels.');
  }
  revalidatePath('/admin/system');
}
