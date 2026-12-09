"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useAuth } from "@/app/providers";
import StatusBadge from "@/components/StatusBadge";
import { api, errMsg } from "@/lib/api";
import { dateOnly, rupiah, statusLabel } from "@/lib/format";
import { reservationCode } from "@/lib/reservation";
import type { Rental } from "@/lib/types";

export default function RentalsPage() {
  const { user, loading } = useAuth();
  const [rentals, setRentals] = useState<Rental[] | null>(null);
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const [page, setPage] = useState(1);
  const SIZE = 10;

  useEffect(() => {
    if (!user) return;
    setRentals(null);
    api<Rental[]>(`/rentals?limit=${SIZE + 1}&offset=${(page - 1) * SIZE}${status ? `&status=${status}` : ""}`).then(setRentals).catch((e) => setError(errMsg(e)));
  }, [user, status, page]);

  if (loading) return <p>Memuat…</p>;
  if (!user) return <p>Silakan <Link href="/login" className="font-semibold underline">masuk</Link>.</p>;
  const staff = user.role !== "customer";

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-3xl font-extrabold">{staff ? "Semua Penyewaan" : "Penyewaan Saya"}</h1>
        <select className="input w-auto!" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1); }} aria-label="Filter status">
          <option value="">Semua status</option>
          {Object.entries(statusLabel).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
        </select>
      </div>
      {error && <p className="err" role="alert">{error}</p>}
      {!rentals && !error && <p role="status">Memuat…</p>}
      {rentals?.length === 0 && <p className="text-stone-600">Belum ada penyewaan.</p>}
      <div className="space-y-3">
        {rentals?.slice(0, SIZE).map((r) => (
          <Link key={r.id} href={`/rentals/${r.id}`} className="card flex flex-wrap items-center gap-4 hover:shadow-md">
            <span className="font-bold">{reservationCode(r.id)}</span>
            <span className="text-sm text-stone-600">{dateOnly(r.start_date)} → {dateOnly(r.end_date)} · ambil {r.pickup_time}</span>
            <span className="font-semibold text-forest-700">{rupiah(r.total_price)}</span>
            <span className="ml-auto"><StatusBadge status={r.status} /></span>
          </Link>
        ))}
      </div>
      {(page > 1 || (rentals?.length ?? 0) > SIZE) && (
        <nav aria-label="Halaman penyewaan" className="flex items-center justify-center gap-4">
          <button className="btn-ghost" disabled={page === 1} onClick={() => setPage(page - 1)}>← Sebelumnya</button>
          <span className="text-sm text-stone-600">Halaman {page}</span>
          <button className="btn-ghost" disabled={(rentals?.length ?? 0) <= SIZE} onClick={() => setPage(page + 1)}>Berikutnya →</button>
        </nav>
      )}
    </div>
  );
}
