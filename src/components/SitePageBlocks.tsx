// Renders a content-service site page (title + structured blocks) with
// the site's standard page shell. A block with an empty heading renders
// its body as a plain paragraph.
import type { SitePageBlock } from '@/lib/api/types';

export default function SitePageBlocks({ title, blocks }: { title: string; blocks: SitePageBlock[] }) {
  return (
    <div className="container page">
      <div className="page-head">
        <h1>{title}</h1>
      </div>
      <div className="faq-text">
        {blocks.map((b, i) => (
          <div key={i}>
            {b.heading ? <h2>{b.heading}</h2> : null}
            {b.body ? <p>{b.body}</p> : null}
          </div>
        ))}
      </div>
    </div>
  );
}
