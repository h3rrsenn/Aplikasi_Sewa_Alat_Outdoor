export default function Loading() {
  return (
    <div role="status" aria-live="polite" className="space-y-4">
      <p className="text-stone-600">Memuat…</p>
      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {[0, 1, 2].map((i) => <div key={i} className="card h-64 animate-pulse bg-stone-100" />)}
      </div>
    </div>
  );
}
