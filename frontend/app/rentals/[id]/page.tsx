"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { useAuth } from "@/app/providers";
import QrisPanel from "@/components/QrisPanel";
import StatusBadge from "@/components/StatusBadge";
import { api, ApiError, errMsg } from "@/lib/api";
import { dateOnly, dateTime, rupiah } from "@/lib/format";
import { methodLabel, minutesUntil, remainingText, reservationCode } from "@/lib/reservation";
import type { Payment, PaymentMethod, RentalDetail } from "@/lib/types";

export default function RentalDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { user, loading } = useAuth();
  const [rental, setRental] = useState<RentalDetail | null>(null);
  const [payment, setPayment] = useState<Payment | null>(null);
  const [method, setMethod] = useState<PaymentMethod>("transfer");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setRental(await api<RentalDetail>(`/rentals/${id}`));
      setPayment(await api<Payment>(`/rentals/${id}/payment`).catch((e) => { if (e instanceof ApiError && e.status === 404) return null; throw e; }));
    } catch (e) { setError(errMsg(e)); }
  }, [id]);

  useEffect(() => { if (user) load(); }, [user, load]);

  // While a QRIS payment waits for staff confirmation, refresh every 10 s so the customer sees it turn paid.
  const waitingQris = payment?.method === "qris" && payment.status === "pending";
  useEffect(() => {
    if (!waitingQris) return;
    const t = setInterval(load, 10_000);
    return () => clearInterval(t);
  }, [waitingQris, load]);

  async function act(path: string, json?: unknown) {
    setBusy(true); setError("");
    try { await api(`/rentals/${id}/${path}`, { method: "POST", json }); await load(); }
    catch (e) { setError(errMsg(e)); } finally { setBusy(false); }
  }

  if (loading) return <p>Memuat…</p>;
  if (!user) return <p>Silakan <Link href="/login" className="font-semibold underline">masuk</Link>.</p>;
  if (!rental) return error ? <p className="err">{error}</p> : <p>Memuat…</p>;

  const staff = user.role !== "customer";
  const owner = rental.customer_id === user.id;
  const s = rental.status;

  return (
    <div className="mx-auto max-w-2xl space-y-5">
      <Link href="/rentals" className="text-sm text-forest-700 hover:underline">← Daftar penyewaan</Link>
      <div className="card space-y-4">
        <div className="flex flex-wrap items-center gap-3"><h1 className="text-2xl font-extrabold">Reservasi {reservationCode(rental.id)}</h1><StatusBadge status={s} /></div>
        <dl className="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-2">
          <div><dt className="inline text-stone-600">Tanggal sewa: </dt><dd className="inline font-medium">{dateOnly(rental.start_date)} → {dateOnly(rental.end_date)}</dd></div>
          <div><dt className="inline text-stone-600">Jam ambil: </dt><dd className="inline font-medium">{rental.pickup_time}</dd></div>
          {rental.notes && <div className="sm:col-span-2"><dt className="inline text-stone-600">Catatan: </dt><dd className="inline">{rental.notes}</dd></div>}
        </dl>
        <ul className="divide-y">
          {rental.items.map((it) => (
            <li key={it.gear_id} className="flex justify-between py-2 text-sm">
              <span>{it.gear_name} × {it.quantity}</span><span>{rupiah(it.unit_price * it.quantity)} / hari</span>
            </li>
          ))}
        </ul>
        <p className="text-xl font-extrabold text-forest-700">Total: {rupiah(rental.total_price)}</p>
        {payment && <p className="ok">Pembayaran: {payment.status} via {payment.method}</p>}
        {s === "approved" && !payment && rental.payment_due_at && (
          <p className="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900" role="status">
            Bayar sebelum {dateTime(rental.payment_due_at)} ({remainingText(minutesUntil(rental.payment_due_at))}); setelah itu reservasi dibatalkan otomatis dan alat dilepas.
          </p>
        )}
        {payment?.method === "qris" && payment.status === "pending" && s === "approved" && (
          <>
            {owner && <QrisPanel payload={payment.qris_payload} amount={payment.amount} />}
            {staff && <p className="text-sm text-stone-700">Pelanggan memilih QRIS. Konfirmasi setelah dana {rupiah(payment.amount)} masuk ke rekening QRIS toko.</p>}
          </>
        )}
        {error && <p className="err" role="alert">{error}</p>}

        <div className="flex flex-wrap gap-2">
          {owner && s === "approved" && !payment && (
            <>
              <select className="input w-auto!" value={method} onChange={(e) => setMethod(e.target.value as PaymentMethod)} aria-label="Metode pembayaran">
                {(Object.keys(methodLabel) as PaymentMethod[]).map((m) => <option key={m} value={m}>{methodLabel[m]}</option>)}
              </select>
              <button className="btn-primary" disabled={busy} onClick={() => act("payment", { method })}>{method === "qris" ? "Bayar dengan QRIS" : "Bayar (sandbox)"}</button>
            </>
          )}
          {(owner || staff) && (s === "pending" || s === "approved") && (
            <button className="btn-ghost" disabled={busy} onClick={() => act("cancel")}>Batalkan</button>
          )}
          {staff && s === "pending" && (
            <>
              <button className="btn-primary" disabled={busy} onClick={() => act("approve")}>Setujui</button>
              <button className="btn-danger" disabled={busy} onClick={() => act("reject")}>Tolak</button>
            </>
          )}
          {staff && s === "approved" && payment?.method === "qris" && payment.status === "pending" && (
            <button className="btn-primary" disabled={busy} onClick={() => act("payment/confirm")}>Konfirmasi pembayaran QRIS</button>
          )}
          {staff && s === "approved" && <button className="btn-primary" disabled={busy} onClick={() => act("pickup")}>Serahkan alat</button>}
          {staff && s === "picked_up" && <button className="btn-primary" disabled={busy} onClick={() => act("return")}>Terima pengembalian</button>}
        </div>
      </div>
    </div>
  );
}
