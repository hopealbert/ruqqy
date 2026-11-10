'use client';
import { useState } from 'react';

export default function Reveal({ label, children }: { label: string; children: React.ReactNode }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="reveal">
      <button type="button" className="btn btn-secondary btn-sm" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
        {open ? `Hide ${label}` : `Show ${label}`}
      </button>
      {open && <div className="reveal-body">{children}</div>}
    </div>
  );
}
