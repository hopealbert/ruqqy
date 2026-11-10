'use client';

export default function DeleteButton({ label, confirmText }: { label: string; confirmText: string }) {
  return (
    <button
      type="submit"
      className="btn btn-danger btn-sm"
      onClick={(e) => {
        if (!window.confirm(confirmText)) e.preventDefault();
      }}
    >
      {label}
    </button>
  );
}
