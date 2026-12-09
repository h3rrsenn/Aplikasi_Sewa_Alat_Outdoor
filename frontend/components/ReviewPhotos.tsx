"use client";
import { useEffect, useState } from "react";
import type { ReviewImage } from "@/lib/types";

/** Thumbnails of a review's photos; clicking one opens it large. The author may remove a photo. */
export default function ReviewPhotos({ images, author, onDelete }: {
  images: ReviewImage[]; author: string; onDelete?: (img: ReviewImage) => void;
}) {
  const [open, setOpen] = useState<ReviewImage | null>(null);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") setOpen(null); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  if (images.length === 0) return null;
  return (
    <>
      <ul className="mt-2 flex flex-wrap gap-2" aria-label={`Foto dari ${author}`}>
        {images.map((img, i) => (
          <li key={img.id} className="relative">
            <button type="button" onClick={() => setOpen(img)} aria-label={`Lihat foto ${i + 1} dari ${author}`}
              className="block overflow-hidden rounded-xl border border-stone-200">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={img.url} alt={`Foto ulasan ${i + 1} oleh ${author}`} loading="lazy" className="h-20 w-20 object-cover" />
            </button>
            {onDelete && (
              <button type="button" onClick={() => onDelete(img)} aria-label={`Hapus foto ${i + 1}`}
                className="absolute -right-2 -top-2 grid h-6 w-6 place-items-center rounded-full bg-red-700 text-xs font-bold text-white shadow">✕</button>
            )}
          </li>
        ))}
      </ul>
      {open && (
        <div role="dialog" aria-modal="true" aria-label="Foto ulasan" onClick={() => setOpen(null)}
          className="fixed inset-0 z-50 grid place-items-center bg-black/80 p-4">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={open.url} alt={`Foto ulasan oleh ${author}`} className="max-h-[85vh] max-w-full rounded-xl object-contain" onClick={(e) => e.stopPropagation()} />
          <button type="button" autoFocus onClick={() => setOpen(null)} aria-label="Tutup foto"
            className="absolute right-4 top-4 rounded-full bg-white px-3 py-1 text-sm font-bold text-stone-900">✕ Tutup</button>
        </div>
      )}
    </>
  );
}
