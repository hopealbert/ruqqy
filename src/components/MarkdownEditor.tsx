'use client';
import { useState } from 'react';
import Markdown from './Markdown';

export default function MarkdownEditor({ name, initial, rows = 24 }: { name: string; initial: string; rows?: number }) {
  const [value, setValue] = useState(initial);
  const [preview, setPreview] = useState(false);
  return (
    <div className="editor">
      <div className="editor-tabs">
        <button type="button" className={!preview ? 'tab active' : 'tab'} onClick={() => setPreview(false)} aria-pressed={!preview}>Write (Markdown)</button>
        <button type="button" className={preview ? 'tab active' : 'tab'} onClick={() => setPreview(true)} aria-pressed={preview}>Preview</button>
      </div>
      {preview ? (
        <div className="prose editor-preview">
          <Markdown>{value}</Markdown>
        </div>
      ) : (
        <textarea name={name} value={value} onChange={(e) => setValue(e.target.value)} rows={rows} className="editor-textarea" spellCheck={false} aria-label="Markdown content" />
      )}
      {preview && <input type="hidden" name={name} value={value} />}
    </div>
  );
}
