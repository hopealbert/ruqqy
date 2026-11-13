'use client';

// Download the waitlist as CSV in the browser (the data is already on
// the page from the server; nothing new is fetched).
export default function WaitlistExport({ signups }: { signups: { email: string; programme: string; created_at: string }[] }) {
  function download() {
    const rows = [['email', 'programme', 'created_at'], ...signups.map((s) => [s.email, s.programme, s.created_at])];
    const csv = rows.map((r) => r.map((v) => `"${String(v).replace(/"/g, '""')}"`).join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'waitlist.csv';
    a.click();
    URL.revokeObjectURL(url);
  }
  return (
    <button type="button" className="btn btn-secondary btn-sm" onClick={download} disabled={signups.length === 0}>
      Download CSV
    </button>
  );
}
