import Link from "next/link";
import { api, errMsg } from "@/lib/api";
import GearImage from "@/components/GearImage";
import Pagination from "@/components/Pagination";
import { rupiah } from "@/lib/format";
import type { Category, Gear } from "@/lib/types";

export default async function Home({ searchParams }: { searchParams: Promise<{ q?: string; category?: string; page?: string }> }) {
  const sp = await searchParams;
  const PAGE_SIZE = 9;
  const page = Math.max(1, Number.parseInt(sp.page ?? "1", 10) || 1);
  // Ask for one extra row to know whether a next page exists.
  const qs = new URLSearchParams({ limit: String(PAGE_SIZE + 1), offset: String((page - 1) * PAGE_SIZE) });
  if (sp.q) qs.set("q", sp.q);
  if (sp.category) qs.set("category_id", sp.category);

  let gears: Gear[] = [];
  let categories: Category[] = [];
  let error = "";
  try {
    [gears, categories] = await Promise.all([api<Gear[]>(`/gears?${qs}`), api<Category[]>("/categories")]);
  } catch (e) {
    error = errMsg(e);
  }
  const hasNext = gears.length > PAGE_SIZE;
  gears = gears.slice(0, PAGE_SIZE);
  const catName = new Map(categories.map((c) => [c.id, c.name]));

  return (
    <div className="space-y-8">
      <section className="rounded-3xl bg-gradient-to-br from-forest-700 to-forest-900 p-5 text-white sm:p-8 md:p-12">
        <h1 className="text-2xl font-extrabold sm:text-3xl md:text-5xl">Sewa alat outdoor, tanpa ribet.</h1>
        <p className="mt-3 max-w-xl text-forest-100">Tenda, carrier, kompor, sleeping bag — pilih tanggal, booking, ambil, dan berangkat.</p>
        <form className="mt-5 flex max-w-xl gap-2" action="/">
          <label htmlFor="q" className="sr-only">Cari alat</label>
          <input id="q" name="q" defaultValue={sp.q} placeholder="Cari tenda, carrier, headlamp…" className="input min-w-0 flex-1 text-stone-900" />
          {sp.category && <input type="hidden" name="category" value={sp.category} />}
          <button className="btn shrink-0 bg-ember text-white hover:opacity-90">Cari</button>
        </form>
      </section>

      <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 sm:mx-0 sm:flex-wrap sm:overflow-visible sm:px-0">
        <Link href="/" className={`btn shrink-0 whitespace-nowrap ${!sp.category ? "bg-forest-700 text-white" : "btn-ghost"}`}>Semua</Link>
        {categories.map((c) => (
          <Link key={c.id} href={`/?category=${c.id}`}
            className={`btn shrink-0 whitespace-nowrap ${sp.category === String(c.id) ? "bg-forest-700 text-white" : "btn-ghost"}`}>{c.name}</Link>
        ))}
      </div>

      {error && <p className="err">Gagal memuat katalog: {error}</p>}
      {!error && gears.length === 0 && <p className="text-stone-600">Tidak ada alat yang cocok.</p>}

      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3" data-testid="gear-grid">
        {gears.map((g) => (
          <Link key={g.id} href={`/gears/${g.id}`} className="card transition hover:-translate-y-1 hover:shadow-md">
            <GearImage gear={g} className="mb-4 h-40 w-full rounded-xl sm:h-28" />
            <p className="text-xs font-semibold uppercase tracking-wide text-forest-600">{catName.get(g.category_id)}</p>
            <h2 className="mt-1 text-lg font-bold">{g.name}</h2>
            <p className="mt-1 line-clamp-2 text-sm text-stone-600">{g.description}</p>
            <p className="mt-3 font-bold text-forest-700">{rupiah(g.daily_price)} <span className="text-sm font-normal text-stone-600">/ hari</span></p>
            <p className="text-xs text-stone-600">Stok total: {g.stock}</p>
          </Link>
        ))}
      </div>
      <Pagination page={page} hasNext={hasNext} params={{ q: sp.q, category: sp.category }} />
    </div>
  );
}
