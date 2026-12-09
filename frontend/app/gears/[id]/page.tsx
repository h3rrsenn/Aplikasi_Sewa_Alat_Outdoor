"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { useAuth, useCart } from "@/app/providers";
import GearImage from "@/components/GearImage";
import ReviewPhotos from "@/components/ReviewPhotos";
import { api, errMsg } from "@/lib/api";
import { toReviewPhotoBlob } from "@/lib/image";
import { addDays, daysBetween, todayISO } from "@/lib/rental";
import { REVIEW_PHOTO_MAX, validatePhotoFile } from "@/lib/reviewPhoto";
import { reviewSchema } from "@/lib/schemas";
import { dateOnly, rupiah } from "@/lib/format";
import type { Gear, Review, ReviewImage } from "@/lib/types";

type PickedPhoto = { file: File; preview: string };

export default function GearDetail() {
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();
  const cart = useCart();
  const [gear, setGear] = useState<Gear | null>(null);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [error, setError] = useState("");
  const [start, setStart] = useState(addDays(todayISO(), 1));
  const [end, setEnd] = useState(addDays(todayISO(), 3));
  const [available, setAvailable] = useState<number | null>(null);
  const [qty, setQty] = useState(1);
  const [added, setAdded] = useState(false);
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [reviewMsg, setReviewMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [photos, setPhotos] = useState<PickedPhoto[]>([]);
  const [sending, setSending] = useState(false);
  const photoInput = useRef<HTMLInputElement>(null);
  const photosRef = useRef<PickedPhoto[]>([]);
  photosRef.current = photos;

  const loadReviews = useCallback(() => api<Review[]>(`/gears/${id}/reviews`).then(setReviews).catch(() => {}), [id]);

  useEffect(() => {
    api<Gear>(`/gears/${id}`).then(setGear).catch((e) => setError(errMsg(e)));
    loadReviews();
  }, [id, loadReviews]);

  useEffect(() => {
    if (!start || !end || end < start) { setAvailable(null); return; }
    api<{ available: number }>(`/gears/${id}/availability?start=${start}&end=${end}`)
      .then((r) => setAvailable(r.available)).catch(() => setAvailable(null));
  }, [id, start, end]);

  // Free the preview URLs when leaving the page.
  // eslint-disable-next-line react-hooks/exhaustive-deps -- photosRef is meant to hold the latest list at unmount
  useEffect(() => () => photosRef.current.forEach((p) => URL.revokeObjectURL(p.preview)), []);

  /** Validates picked files against the slots left; returns the usable ones (and reports the first problem). */
  function acceptFiles(list: FileList | null, already: number): File[] {
    const ok: File[] = [];
    for (const file of Array.from(list ?? [])) {
      const problem = validatePhotoFile(file, already + ok.length);
      if (problem) { setReviewMsg({ ok: false, text: problem }); break; }
      ok.push(file);
    }
    return ok;
  }

  function onPickPhotos(e: React.ChangeEvent<HTMLInputElement>) {
    setReviewMsg(null);
    const files = acceptFiles(e.target.files, photos.length);
    e.target.value = ""; // allow picking the same file again
    if (files.length) setPhotos((cur) => [...cur, ...files.map((file) => ({ file, preview: URL.createObjectURL(file) }))]);
  }

  function removePicked(i: number) {
    URL.revokeObjectURL(photos[i].preview);
    setPhotos((cur) => cur.filter((_, j) => j !== i));
  }

  /** Uploads one by one (each takes the next free slot); returns the error messages of the failed ones. */
  async function uploadPhotos(reviewId: number, files: File[]): Promise<string[]> {
    const errors: string[] = [];
    for (const file of files) {
      try {
        const blob = await toReviewPhotoBlob(file);
        await api(`/reviews/${reviewId}/images`, { method: "POST", raw: blob, headers: { "Content-Type": blob.type || "image/jpeg" } });
      } catch (err) { errors.push(errMsg(err)); }
    }
    return errors;
  }

  async function submitReview(e: React.FormEvent) {
    e.preventDefault();
    const parsed = reviewSchema.safeParse({ rating, comment });
    if (!parsed.success) return setReviewMsg({ ok: false, text: parsed.error.issues[0].message });
    setSending(true);
    setReviewMsg(null);
    try {
      const created = await api<Review>(`/gears/${id}/reviews`, { method: "POST", json: parsed.data });
      const failed = await uploadPhotos(created.id, photos.map((p) => p.file));
      photos.forEach((p) => URL.revokeObjectURL(p.preview));
      setPhotos([]);
      setComment("");
      setReviewMsg(failed.length === 0
        ? { ok: true, text: "Terima kasih atas ulasanmu!" }
        : { ok: false, text: `Ulasan terkirim, tetapi ${failed.length} foto gagal diunggah (${failed[0]}). Foto tidak bisa ditambahkan setelah ulasan terkirim.` });
      loadReviews();
    } catch (err) {
      setReviewMsg({ ok: false, text: errMsg(err) });
    } finally {
      setSending(false);
    }
  }

  async function deletePhoto(review: Review, img: ReviewImage) {
    try {
      await api(`/reviews/${review.id}/images/${img.id}`, { method: "DELETE" });
      setReviewMsg({ ok: true, text: "Foto dihapus." });
    } catch (err) { setReviewMsg({ ok: false, text: errMsg(err) }); }
    loadReviews();
  }

  if (error) return <p className="err">{error}</p>;
  if (!gear) return <p>Memuat…</p>;
  const days = daysBetween(start, end);
  const avg = reviews.length ? (reviews.reduce((s, r) => s + r.rating, 0) / reviews.length).toFixed(1) : null;
  const max = Math.max(1, Math.min(available ?? gear.stock, 20));

  return (
    <div className="grid gap-8 md:grid-cols-5">
      <div className="space-y-6 md:col-span-3">
        <Link href="/" className="text-sm text-forest-700 hover:underline">← Kembali ke katalog</Link>
        <GearImage gear={gear} className="h-56 w-full rounded-3xl md:h-72" placeholderClass="text-8xl" />
        <div>
          <h1 className="text-3xl font-extrabold">{gear.name}</h1>
          <p className="mt-1 text-xl font-bold text-forest-700">{rupiah(gear.daily_price)} <span className="text-base font-normal text-stone-600">/ hari</span></p>
          {avg && <p className="mt-1 text-sm text-stone-600">⭐ {avg} ({reviews.length} ulasan)</p>}
          <p className="mt-4 text-stone-700">{gear.description}</p>
        </div>

        <section className="space-y-3">
          <h2 className="text-xl font-bold">Ulasan</h2>
          {reviews.length === 0 && <p className="text-sm text-stone-600">Belum ada ulasan.</p>}
          {reviews.map((r) => (
            <div key={r.id} className="card p-4!">
              <p className="text-sm font-semibold">{r.author_name} · {"⭐".repeat(r.rating)}</p>
              <p className="text-sm text-stone-700">{r.comment}</p>
              <p className="text-xs text-stone-600">{dateOnly(r.created_at)}</p>
              <ReviewPhotos images={r.images} author={r.author_name} onDelete={user?.id === r.user_id ? (img) => deletePhoto(r, img) : undefined} />
            </div>
          ))}
          {user?.role === "customer" && (
            <form onSubmit={submitReview} className="card space-y-3">
              <p className="font-semibold">Tulis ulasan (hanya untuk alat yang pernah kamu sewa & kembalikan)</p>
              <select className="input" value={rating} onChange={(e) => setRating(Number(e.target.value))} aria-label="Rating">
                {[5, 4, 3, 2, 1].map((n) => <option key={n} value={n}>{n} bintang</option>)}
              </select>
              <textarea className="input" rows={3} value={comment} onChange={(e) => setComment(e.target.value)} placeholder="Bagaimana pengalamanmu?" />
              <div>
                <p className="label">Foto (opsional)</p>
                <input ref={photoInput} data-testid="review-photo-input" type="file" multiple accept="image/jpeg,image/png,image/webp" className="hidden" tabIndex={-1} aria-hidden="true" onChange={onPickPhotos} />
                <div className="flex flex-wrap items-center gap-3">
                  {photos.map((p, i) => (
                    <div key={p.preview} className="relative">
                      {/* eslint-disable-next-line @next/next/no-img-element */}
                      <img src={p.preview} alt={`Pratinjau foto ${i + 1}`} className="h-20 w-20 rounded-xl border border-stone-200 object-cover" />
                      <button type="button" onClick={() => removePicked(i)} aria-label={`Buang foto ${i + 1}`} disabled={sending}
                        className="absolute -right-2 -top-2 grid h-6 w-6 place-items-center rounded-full bg-red-700 text-xs font-bold text-white shadow">✕</button>
                    </div>
                  ))}
                  {photos.length < REVIEW_PHOTO_MAX && (
                    <button type="button" className="btn-ghost" disabled={sending} onClick={() => photoInput.current?.click()}>+ Tambah foto</button>
                  )}
                </div>
                <p className="mt-1 text-xs text-stone-600">Maks. {REVIEW_PHOTO_MAX} foto · JPG, PNG, atau WebP · otomatis dikecilkan sebelum dikirim</p>
              </div>
              {reviewMsg && <p className={reviewMsg.ok ? "ok" : "err"} role={reviewMsg.ok ? "status" : "alert"}>{reviewMsg.text}</p>}
              <button className="btn-primary" disabled={sending}>{sending ? "Mengirim…" : "Kirim ulasan"}</button>
            </form>
          )}
        </section>
      </div>

      <aside className="md:col-span-2">
        <div className="card sticky top-4 space-y-4">
          <h2 className="text-lg font-bold">Cek ketersediaan</h2>
          <div className="grid grid-cols-2 gap-3">
            <div><label className="label" htmlFor="start">Mulai</label>
              <input id="start" type="date" className="input" min={todayISO()} value={start} onChange={(e) => setStart(e.target.value)} /></div>
            <div><label className="label" htmlFor="end">Selesai</label>
              <input id="end" type="date" className="input" min={start} value={end} onChange={(e) => setEnd(e.target.value)} /></div>
          </div>
          <p className="text-sm" data-testid="availability">
            {available === null ? "Pilih tanggal yang valid." : available > 0 ? `✅ Tersedia ${available} unit untuk ${days} hari` : "❌ Habis pada tanggal tersebut"}
          </p>
          {user?.role === "customer" ? (
            <>
              <div><label className="label" htmlFor="qty">Jumlah</label>
                <input id="qty" type="number" min={1} max={max} className="input" value={qty}
                  onChange={(e) => setQty(Math.max(1, Math.min(Number(e.target.value) || 1, max)))} /></div>
              <button className="btn-primary w-full" disabled={!available}
                onClick={() => { cart.add(gear, qty); setAdded(true); }}>Tambah ke keranjang</button>
              {added && <p className="ok">Ditambahkan. <Link href="/cart" className="font-semibold underline">Lihat keranjang</Link></p>}
            </>
          ) : user ? (
            <p className="text-sm text-stone-600">Hanya akun pelanggan yang dapat menyewa.</p>
          ) : (
            <p className="text-sm"><Link href="/login" className="font-semibold text-forest-700 underline">Masuk</Link> untuk menyewa alat ini.</p>
          )}
        </div>
      </aside>
    </div>
  );
}
