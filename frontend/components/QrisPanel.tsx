"use client";
import { QRCodeSVG } from "qrcode.react";
import { rupiah } from "@/lib/format";

/** Shows a dynamic QRIS code for one rental. Payment is confirmed by staff once the money arrives. */
export default function QrisPanel({ payload, amount }: { payload: string; amount: number }) {
  return (
    <section className="space-y-3 rounded-xl border border-forest-100 bg-forest-50 p-4" aria-label="Pembayaran QRIS">
      <h2 className="font-bold text-forest-900">Scan QRIS untuk membayar</h2>
      <div className="flex flex-wrap items-center gap-4">
        <div className="rounded-xl bg-white p-3 shadow-sm" data-testid="qris-qr">
          <QRCodeSVG value={payload} size={208} level="M" role="img" aria-label="Kode QRIS" />
        </div>
        <ol className="list-decimal space-y-1 pl-5 text-sm text-stone-700">
          <li>Buka aplikasi e-wallet atau mobile banking Anda.</li>
          <li>Pilih menu bayar/scan QRIS, lalu scan kode ini.</li>
          <li>Pastikan nominal <strong>{rupiah(amount)}</strong> sudah terisi, lalu konfirmasi.</li>
          <li>Petugas akan memverifikasi pembayaran; halaman ini diperbarui setelah dikonfirmasi.</li>
        </ol>
      </div>
    </section>
  );
}
