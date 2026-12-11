"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useAuth, useCart } from "@/app/providers";
import { api, errMsg } from "@/lib/api";
import { rupiah } from "@/lib/format";
import { addDays, daysBetween, estimateTotal, todayISO } from "@/lib/rental";
import { DEFAULT_PICKUP, NOTES_MAX, OPEN_TIME, CLOSE_TIME, PICKUP_SLOTS } from "@/lib/reservation";
import { rentalSchema } from "@/lib/schemas";
import type { RentalDetail } from "@/lib/types";

export default function CartPage() {
  const { user, loading } = useAuth();
  const { items, setQty, remove, clear } = useCart();
  const router = useRouter();
  const [start, setStart] = useState(addDays(todayISO(), 1));
  const [end, setEnd] = useState(addDays(todayISO(), 3));
  const [pickup, setPickup] = useState(DEFAULT_PICKUP);
  const [notes, setNotes] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  if (loading) return <p>Memuat…</p>;
  if (user?.role !== "customer") return <p>Silakan <Link href="/login" className="font-semibold underline">masuk sebagai pelanggan</Link> untuk melihat keranjang.</p>;

  const total = estimateTotal(start, end, items.map((i) => ({ price: i.gear.daily_price, quantity: i.quantity })));

  async function submit() {
    const parsed = rentalSchema.safeParse({ start_date: start, end_date: end, items: items.map((i) => ({ gear_id: i.gear.id, quantity: i.quantity })), pickup_time: pickup, notes: notes.trim() });
    if (!parsed.success) return setError(parsed.error.issues[0].message);
    setBusy(true); setError("");
    try {
      const r = await api<RentalDetail>("/rentals", { method: "POST", json: parsed.data });
      clear();
      router.push(`/rentals/${r.id}`);
    } catch (e) { setError(errMsg(e)); } finally { setBusy(false); }
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold">Keranjang &amp; Reservasi</h1>
      {items.length === 0 ? (
        <p>Keranjang kosong. <Link href="/" className="font-semibold text-forest-700 underline">Cari alat</Link></p>
      ) : (
        <div className="grid gap-6 md:grid-cols-3">
          <div className="space-y-3 md:col-span-2">
            {items.map(({ gear, quantity }) => (
              <div key={gear.id} className="card flex flex-wrap items-center gap-3 sm:gap-4">
                <div className="min-w-40 flex-1"><p className="font-bold">{gear.name}</p><p className="text-sm text-stone-600">{rupiah(gear.daily_price)} / hari</p></div>
                <input type="number" min={1} max={Math.min(gear.stock, 20)} value={quantity} aria-label={`Jumlah ${gear.name}`}
                  className="input w-20!" onChange={(e) => setQty(gear.id, Number(e.target.value) || 1)} />
                <button className="btn-ghost" onClick={() => remove(gear.id)}>Hapus</button>
              </div>
            ))}
          </div>
          <div className="card h-fit space-y-4">
            <div><label className="label" htmlFor="start">Mulai</label><input id="start" type="date" className="input" min={todayISO()} value={start} onChange={(e) => setStart(e.target.value)} /></div>
            <div><label className="label" htmlFor="end">Selesai</label><input id="end" type="date" className="input" min={start} value={end} onChange={(e) => setEnd(e.target.value)} /></div>
            <div>
              <label className="label" htmlFor="pickup">Jam ambil di gudang</label>
              <select id="pickup" className="input" value={pickup} onChange={(e) => setPickup(e.target.value)}>
                {PICKUP_SLOTS.map((t) => <option key={t} value={t}>{t}</option>)}
              </select>
              <p className="mt-1 text-xs text-stone-600">Gudang buka {OPEN_TIME}–{CLOSE_TIME}. Alat ditahan untuk tanggal yang dipilih sejak pengajuan.</p>
            </div>
            <div>
              <label className="label" htmlFor="notes">Catatan untuk petugas (opsional)</label>
              <textarea id="notes" className="input" rows={3} maxLength={NOTES_MAX} value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Mis. mohon siapkan rain cover" />
              <p className="mt-1 text-right text-xs text-stone-600">{notes.length}/{NOTES_MAX}</p>
            </div>
            <p className="text-sm text-stone-600">{daysBetween(start, end)} hari</p>
            <p className="text-xl font-extrabold text-forest-700">Estimasi: {rupiah(total)}</p>
            {error && <p className="err" role="alert">{error}</p>}
            <button className="btn-primary w-full" onClick={submit} disabled={busy}>{busy ? "Memproses…" : "Ajukan penyewaan"}</button>
            <p className="text-xs text-stone-600">Harga akhir dan stok diverifikasi server saat pengajuan.</p>
          </div>
        </div>
      )}
    </div>
  );
}
