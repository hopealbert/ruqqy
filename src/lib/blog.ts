import fs from 'node:fs';
import path from 'node:path';

// Blog posts are Markdown files under content/blog/ with a small YAML-ish
// frontmatter block (title, slug, date, category, excerpt, readMinutes).
// Deliberately file-based: the owner publishes by adding a file, no admin
// UI or database table needed.

export interface BlogPost {
  slug: string;
  title: string;
  date: string; // ISO yyyy-mm-dd
  category: string;
  excerpt: string;
  readMinutes: number;
  body: string;
}

const BLOG_DIR = path.join(process.cwd(), 'content/blog');

function parseFrontmatter(raw: string): { meta: Record<string, string>; body: string } {
  const match = raw.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  if (!match) return { meta: {}, body: raw };
  const meta: Record<string, string> = {};
  for (const line of match[1].split(/\r?\n/)) {
    const idx = line.indexOf(':');
    if (idx === -1) continue;
    const key = line.slice(0, idx).trim();
    let value = line.slice(idx + 1).trim();
    if ((value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))) {
      value = value.slice(1, -1);
    }
    meta[key] = value;
  }
  return { meta, body: raw.slice(match[0].length) };
}

function readPost(file: string): BlogPost | null {
  const raw = fs.readFileSync(path.join(BLOG_DIR, file), 'utf8');
  const { meta, body } = parseFrontmatter(raw);
  const slug = meta.slug || file.replace(/\.md$/, '');
  if (!meta.title || !meta.date) return null;
  return {
    slug,
    title: meta.title,
    date: meta.date,
    category: meta.category || 'Academy',
    excerpt: meta.excerpt || '',
    readMinutes: Number(meta.readMinutes) || 5,
    body: body.trim(),
  };
}

/** All posts, latest first. */
export function getAllPosts(): BlogPost[] {
  if (!fs.existsSync(BLOG_DIR)) return [];
  return fs
    .readdirSync(BLOG_DIR)
    .filter((f) => f.endsWith('.md'))
    .map(readPost)
    .filter((p): p is BlogPost => p !== null)
    .sort((a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0));
}

export function getPostBySlug(slug: string): BlogPost | null {
  return getAllPosts().find((p) => p.slug === slug) ?? null;
}

export function formatPostDate(iso: string): string {
  const d = new Date(`${iso}T00:00:00Z`);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });
}
