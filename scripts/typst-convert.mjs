// Shared Typst -> Markdown converter for the curriculum packs.
// Faithful, mechanical conversion: headings, emphasis, code fences, lists,
// callout boxes (#keybox/#labbox/#warnbox), links and simple tables.
// Anything purely presentational in Typst (page breaks, spacing, alignment
// wrappers, text styling) is unwrapped or dropped; the words are kept.
import fs from 'node:fs';
import path from 'node:path';

/** Find the index of the ']' matching the '[' at start (start points at '['). */
function matchBracket(s, start) {
  let depth = 0;
  for (let i = start; i < s.length; i++) {
    const c = s[i];
    if (c === '\\') { i++; continue; }
    if (c === '[') depth++;
    else if (c === ']') { depth--; if (depth === 0) return i; }
  }
  return -1;
}

/** Find the index of the ')' matching the '(' at start. */
function matchParen(s, start) {
  let depth = 0;
  for (let i = start; i < s.length; i++) {
    const c = s[i];
    if (c === '\\') { i++; continue; }
    if (c === '"') { // skip string literal
      i++;
      while (i < s.length && s[i] !== '"') { if (s[i] === '\\') i++; i++; }
      continue;
    }
    if (c === '(') depth++;
    else if (c === ')') { depth--; if (depth === 0) return i; }
  }
  return -1;
}

/** Split a Typst argument list on top-level commas. */
function splitArgs(s) {
  const parts = [];
  let depth = 0, cur = '', inStr = false;
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (inStr) {
      cur += c;
      if (c === '\\') { cur += s[++i] ?? ''; }
      else if (c === '"') inStr = false;
      continue;
    }
    if (c === '"') { inStr = true; cur += c; continue; }
    if (c === '(' || c === '[' || c === '{') depth++;
    if (c === ')' || c === ']' || c === '}') depth--;
    if (c === ',' && depth === 0) { parts.push(cur); cur = ''; continue; }
    cur += c;
  }
  if (cur.trim() !== '') parts.push(cur);
  return parts;
}

const BOX_TITLES = { keybox: 'Key points', labbox: 'Guided lab', warnbox: 'Watch out' };

function convertTable(argsSrc, convert) {
  const args = splitArgs(argsSrc);
  let cols = 0;
  const cells = [];
  for (const a of args) {
    const t = a.trim();
    const m = t.match(/^columns\s*:\s*(.+)$/s);
    if (m) {
      const v = m[1].trim();
      if (/^\d+$/.test(v)) cols = parseInt(v, 10);
      else if (v.startsWith('(')) cols = splitArgs(v.slice(1, -1)).length;
      continue;
    }
    if (/^[a-z-]+\s*:/.test(t) || /^table\.(header|footer)/.test(t)) {
      // named arg or header wrapper: if header wrapper, unwrap its cells
      const inner = t.match(/^table\.(?:header|footer)\s*\((.*)\)$/s);
      if (inner) for (const c of splitArgs(inner[1])) cells.push(c);
      continue;
    }
    cells.push(a);
  }
  const cellText = cells.map((c) => {
    const t = c.trim();
    const body = t.startsWith('[') && t.endsWith(']') ? t.slice(1, -1) : t;
    return convert(body).replace(/\s*\n\s*/g, ' ').replace(/\|/g, '\\|').trim();
  });
  if (!cols || cellText.length === 0) {
    return cellText.map((c) => `- ${c}`).join('\n');
  }
  const rows = [];
  for (let i = 0; i < cellText.length; i += cols) rows.push(cellText.slice(i, i + cols));
  const head = rows[0];
  while (head.length < cols) head.push('');
  const out = [
    `| ${head.join(' | ')} |`,
    `| ${head.map(() => '---').join(' | ')} |`,
    ...rows.slice(1).map((r) => {
      while (r.length < cols) r.push('');
      return `| ${r.join(' | ')} |`;
    }),
  ];
  return out.join('\n');
}

/**
 * Convert Typst markup (a whole file's text) to Markdown.
 * resolveInclude(relativePath) -> converted markdown string | null
 */
export function typstToMarkdown(src, resolveInclude) {
  const convert = (text) => processMarkup(text);
  function processMarkup(text) {
    let out = '';
    let i = 0;
    const lines = text.split('\n');
    // Work line-aware for headings/lists/fences, but constructs can span lines;
    // first pass: handle multi-line constructs on the raw string.
    return processRaw(text);
  }

  function processRaw(text) {
    let result = '';
    let i = 0;
    const n = text.length;
    while (i < n) {
      // Fenced code block: pass through verbatim
      if (text.startsWith('```', i)) {
        const end = text.indexOf('```', i + 3);
        if (end === -1) { result += text.slice(i); break; }
        result += text.slice(i, end + 3);
        i = end + 3;
        continue;
      }
      // Inline raw `...`
      if (text[i] === '`') {
        const end = text.indexOf('`', i + 1);
        if (end !== -1) { result += text.slice(i, end + 1); i = end + 1; continue; }
      }
      if (text[i] === '#') {
        const rest = text.slice(i);
        let m;
        if ((m = rest.match(/^#(keybox|labbox|warnbox)(?:\s*\((?:[^()]|\([^()]*\))*\))?\s*\[/))) {
          const openIdx = i + m[0].length - 1;
          const close = matchBracket(text, openIdx);
          if (close !== -1) {
            const titleMatch = m[0].match(/\("([^"]+)"\)/);
            const title = titleMatch ? titleMatch[1] : BOX_TITLES[m[1]];
            const body = processRaw(text.slice(openIdx + 1, close));
            result += `\n\n> **${title}.**\n>\n${body.split('\n').map((l) => '> ' + l).join('\n')}\n\n`;
            i = close + 1;
            continue;
          }
        }
        if ((m = rest.match(/^#link\s*\(/))) {
          const openP = i + m[0].length - 1;
          const closeP = matchParen(text, openP);
          if (closeP !== -1) {
            const url = text.slice(openP + 1, closeP).replace(/^"|"$/g, '').trim();
            let label = url;
            let j = closeP + 1;
            if (text[j] === '[') {
              const closeB = matchBracket(text, j);
              if (closeB !== -1) { label = processRaw(text.slice(j + 1, closeB)); j = closeB + 1; }
            }
            result += `[${label}](${url})`;
            i = j;
            continue;
          }
        }
        if ((m = rest.match(/^#table\s*\(/))) {
          const openP = i + m[0].length - 1;
          const closeP = matchParen(text, openP);
          if (closeP !== -1) {
            result += '\n\n' + convertTable(text.slice(openP + 1, closeP), processRaw) + '\n\n';
            i = closeP + 1;
            continue;
          }
        }
        if ((m = rest.match(/^#include\s+"([^"]+)"\s*$/m))) {
          // handled at line stage below; leave marker
          result += `\n@@INCLUDE:${m[1]}@@\n`;
          i += m[0].length;
          continue;
        }
        if ((m = rest.match(/^#(text|align|block|quote|emph|strong|smallcaps)(?:\s*\((?:[^()]|\([^()]*\))*\))?\s*\[/))) {
          const openIdx = i + m[0].length - 1;
          const close = matchBracket(text, openIdx);
          if (close !== -1) {
            const inner = processRaw(text.slice(openIdx + 1, close));
            result += m[1] === 'quote' ? '\n> ' + inner.replace(/\n/g, '\n> ') + '\n' : inner;
            i = close + 1;
            continue;
          }
        }
        if ((m = rest.match(/^#(import|set|let|show|pagebreak|v|h|line|figure|image)\b[^\n]*$/m))) {
          // drop presentational / structural directives (whole line)
          const nl = text.indexOf('\n', i);
          i = nl === -1 ? n : nl + 1;
          continue;
        }
        if ((m = rest.match(/^#(v|h)\s*\([^)]*\)/))) { result += ' '; i += m[0].length; continue; }
        if ((m = rest.match(/^#pagebreak\s*\(\s*\)/))) { i += m[0].length; continue; }
        // Unknown #construct: drop the #name and any (...) group, keep bracket body
        if ((m = rest.match(/^#[a-zA-Z][a-zA-Z0-9.-]*(?:\s*\((?:[^()]|\([^()]*\))*\))?\s*(\[)?/))) {
          if (m[1]) {
            const openIdx = i + m[0].length - 1;
            const close = matchBracket(text, openIdx);
            if (close !== -1) { result += processRaw(text.slice(openIdx + 1, close)); i = close + 1; continue; }
          }
          i += m[0].length;
          continue;
        }
        result += text[i];
        i++;
        continue;
      }
      result += text[i];
      i++;
    }
    return result;
  }

  let md = processRaw(src);

  // Resolve include markers (recursive, relative to the including file)
  md = md.replace(/@@INCLUDE:([^@]+)@@/g, (_, rel) => {
    const inc = resolveInclude ? resolveInclude(rel.trim()) : null;
    return inc ?? '';
  });

  // Line-level cleanup: headings, emphasis, escapes
  const outLines = [];
  let inFence = false;
  for (let line of md.split('\n')) {
    if (line.trimStart().startsWith('```')) inFence = !inFence;
    if (inFence || line.trimStart().startsWith('```')) { outLines.push(line); continue; }
    const h = line.match(/^(=+)\s+(.*)$/);
    if (h) {
      line = '#'.repeat(Math.min(h[1].length + 1, 6)) + ' ' + h[2];
    }
    // Unescape Typst escapes
    line = line.replace(/\\([#*_`\[\]@<>()$~\\-])/g, '$1');
    // Emphasis: *strong* -> **strong**, _em_ -> *em* (outside inline code)
    line = line.split(/(`[^`]*`)/g).map((seg, idx) => {
      if (idx % 2 === 1) return seg;
      return seg
        .replace(/\*([^*\n]+)\*/g, '**$1**')
        .replace(/(?<![\w])_([^_\n]+)_(?![\w])/g, '*$1*');
    }).join('');
    outLines.push(line);
  }
  return outLines.join('\n').replace(/\n{4,}/g, '\n\n\n').trim() + '\n';
}

/** Convert one .typ file, resolving #include relative to its own directory. */
export function convertFile(filePath, depth = 0) {
  const src = fs.readFileSync(filePath, 'utf8');
  const dir = path.dirname(filePath);
  return typstToMarkdown(src, (rel) => {
    if (depth > 3) return '';
    const target = path.join(dir, rel);
    if (fs.existsSync(target)) return convertFile(target, depth + 1);
    return '';
  });
}
