// Convert the curriculum packs into native web content.
//   node scripts/convert-content.mjs
// Sources (read-only): ~/workspace/projects/go-backend-curriculum/deliverables/
// Output: content/courses/<CODE>/*.md, content/programme/*.md, src/data/videos.json
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { convertFile } from './typst-convert.mjs';

const ROOT = path.dirname(fileURLToPath(import.meta.url)) + '/..';
const DELIV = path.join(process.env.HOME, 'workspace/projects/go-backend-curriculum/deliverables');
const PACKS = path.join(DELIV, 'packs-work');
const CODES = ['GO101','GO102','GO103','GO104','GO105','GO106','GO201','GO202','GO203','GO204','GO205','GO206'];

let sessionCount = 0;
for (const code of CODES) {
  const packDir = path.join(PACKS, code);
  const outDir = path.join(ROOT, 'content/courses', code);
  fs.mkdirSync(outDir, { recursive: true });

  for (let n = 1; n <= 24; n++) {
    const f = path.join(packDir, 'chapters', `ch${String(n).padStart(2, '0')}.typ`);
    if (!fs.existsSync(f)) throw new Error(`Missing chapter: ${f}`);
    fs.writeFileSync(path.join(outDir, `session-${String(n).padStart(2, '0')}.md`), convertFile(f));
    sessionCount++;
  }

  const extras = {
    'overview.md': ['front.typ'],
    'quizzes.md': ['quizzes.typ'],
    'project.md': ['project.typ', 'milestones.typ'],
    'exam.md': ['exam.typ'],
    'appendices.md': ['appendices.typ', 'appendix_code.typ', 'solutions_generated.typ', 'casebook.typ'],
  };
  for (const [outName, candidates] of Object.entries(extras)) {
    const parts = [];
    for (const c of candidates) {
      const f = path.join(packDir, c);
      // appendices.typ already #includes solutions_generated/appendix files in
      // some packs; skip a candidate if another candidate includes it.
      if (!fs.existsSync(f)) continue;
      if (c === 'solutions_generated.typ' && fs.existsSync(path.join(packDir, 'appendices.typ')) &&
          fs.readFileSync(path.join(packDir, 'appendices.typ'), 'utf8').includes('solutions_generated')) continue;
      if (c === 'appendix_code.typ' && fs.existsSync(path.join(packDir, 'appendices.typ')) &&
          fs.readFileSync(path.join(packDir, 'appendices.typ'), 'utf8').includes('appendix_code')) continue;
      parts.push(convertFile(f));
    }
    if (parts.length) fs.writeFileSync(path.join(outDir, outName), parts.join('\n\n'));
  }
}
console.log(`Sessions converted: ${sessionCount}`);

// Programme documents (already Markdown in the deliverables)
const progDir = path.join(ROOT, 'content/programme');
fs.mkdirSync(progDir, { recursive: true });
const progMap = {
  'readme.md': 'README.md',
  'master-plan.md': '00-Master-Plan.md',
  'outlines.md': '01-Course-Outlines.md',
  'study-calendar.md': '02-Study-Calendar.md',
  'capstone-brief.md': '03-Capstone-Brief.md',
  'video-index.md': '04-Video-Index.md',
};
for (const [out, src] of Object.entries(progMap)) {
  fs.copyFileSync(path.join(DELIV, src), path.join(progDir, out));
}
console.log('Programme documents copied: ' + Object.keys(progMap).length);

// Videos: parse the "Assignments by session" tables of 04-Video-Index.md
const idx = fs.readFileSync(path.join(DELIV, '04-Video-Index.md'), 'utf8');
const videos = {};
const sections = idx.split(/^## (GO\d{3}) — /m).slice(1);
for (let i = 0; i < sections.length; i += 2) {
  const code = sections[i];
  const body = sections[i + 1];
  const perSession = {};
  const seen = new Set();
  for (const line of body.split('\n')) {
    if (!line.startsWith('|')) continue;
    const rawCells = line.replace(/\\\|/g, '').split('|').map((c) => c.trim().replace(//g, '|'));
    // GO203's table leads with a video id (| V1 | 2, 3, 24 | Title | ... | URL |):
    // normalise it to the common shape.
    const cells = /^V\d+$/.test(rawCells[1] || '')
      ? ['', rawCells[2], rawCells[3], rawCells[4], rawCells[5], '', rawCells[6]]
      : rawCells;
    // Session cell: "3", "1, 6, 17" or a range "13–16"; a later cell holds the URL.
    if (!/^[\d\s,–—-]+$/.test(cells[1] || '') || !/\d/.test(cells[1] || '')) continue;
    const urlCell = cells.find((c) => c.includes('youtube.com/watch'));
    if (!urlCell) continue;
    const url = (urlCell.match(/https?:\/\/\S+/) || [])[0];
    if (!url) continue;
    const sessions = new Set();
    for (const part of cells[1].split(',')) {
      const range = part.trim().match(/^(\d+)\s*[–—-]\s*(\d+)$/);
      if (range) { for (let s = +range[1]; s <= +range[2]; s++) sessions.add(s); }
      else { const n = parseInt(part, 10); if (Number.isInteger(n)) sessions.add(n); }
    }
    for (const sessionNo of sessions) {
      if (sessionNo < 1 || sessionNo > 24) continue;
      const key = `${sessionNo}|${url}`;
      if (seen.has(key)) continue;
      seen.add(key);
      (perSession[sessionNo] ||= []).push({
        title: cells[2], creator: cells[3], duration: cells[4],
        watch: cells.length >= 7 ? cells[5] : '', url,
      });
    }
  }
  videos[code] = perSession;
}
let placements = 0;
for (const code of Object.keys(videos)) for (const s of Object.values(videos[code])) placements += s.length;
fs.mkdirSync(path.join(ROOT, 'src/data'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'src/data/videos.json'), JSON.stringify(videos, null, 1));
console.log(`Video placements parsed: ${placements} across ${Object.keys(videos).length} courses`);
