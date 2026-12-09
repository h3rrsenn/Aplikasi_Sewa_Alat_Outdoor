import Link from "next/link";

/** Prev/next links built from the current query so search and filter survive paging. */
export default function Pagination({ page, hasNext, params }: { page: number; hasNext: boolean; params: Record<string, string | undefined> }) {
  const href = (p: number) => {
    const qs = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => v && qs.set(k, v));
    if (p > 1) qs.set("page", String(p));
    const s = qs.toString();
    return s ? `/?${s}` : "/";
  };
  if (page === 1 && !hasNext) return null;
  return (
    <nav aria-label="Halaman katalog" className="flex items-center justify-center gap-4">
      {page > 1 ? <Link className="btn-ghost" href={href(page - 1)} rel="prev">← Sebelumnya</Link> : <span />}
      <span className="text-sm text-stone-600" aria-current="page">Halaman {page}</span>
      {hasNext ? <Link className="btn-ghost" href={href(page + 1)} rel="next">Berikutnya →</Link> : <span />}
    </nav>
  );
}
