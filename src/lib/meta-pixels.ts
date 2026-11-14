// The runtime ad-pixel list — the meta_pixels platform setting value
// (a JSON array) as the admin UI reads and writes it. Tokens are
// never displayed: the admin UI shows only whether a token is set,
// and a blank token field keeps the stored value.
//
// Shape (platform service, services/platform/capi.go):
//   [{pixel_id, capi_access_token, label, enabled}]

export interface MetaPixelEntry {
  pixelId: string;
  /** Whether a CAPI access token is stored (the value itself is never returned to the UI). */
  hasToken: boolean;
  label: string;
  enabled: boolean;
  /** The stored token — only ever present in the server action that
   *  merges an edit; never passed to a page component. */
  token?: string;
}

/** Parse a meta_pixels settings value; a malformed value is no list. */
export function parseMetaPixels(raw: string | undefined): MetaPixelEntry[] {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw) as unknown;
    if (!Array.isArray(parsed)) return [];
    const out: MetaPixelEntry[] = [];
    for (const p of parsed) {
      const obj = p as { pixel_id?: unknown; capi_access_token?: unknown; label?: unknown; enabled?: unknown };
      const pixelId = typeof obj?.pixel_id === 'string' ? obj.pixel_id : '';
      if (pixelId === '') continue;
      out.push({
        pixelId,
        hasToken: typeof obj?.capi_access_token === 'string' && obj.capi_access_token !== '',
        label: typeof obj?.label === 'string' ? obj.label : '',
        enabled: obj?.enabled === undefined ? true : obj.enabled === true,
        ...(typeof obj?.capi_access_token === 'string' && obj.capi_access_token !== ''
          ? { token: obj.capi_access_token }
          : {}),
      });
    }
    return out;
  } catch {
    return [];
  }
}

/** Serialise a list back to the settings value (tokens included). */
export function serialiseMetaPixels(list: MetaPixelEntry[]): string {
  return JSON.stringify(
    list.map((p) => ({
      pixel_id: p.pixelId,
      capi_access_token: p.token ?? '',
      label: p.label,
      enabled: p.enabled,
    })),
  );
}

/** Meta Pixel IDs are numeric (15–16 digits in practice). */
export function isValidPixelId(value: string): boolean {
  return /^\d{1,32}$/.test(value);
}
