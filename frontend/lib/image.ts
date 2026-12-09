import { REVIEW_PHOTO_MAX_BYTES, REVIEW_PHOTO_QUALITIES, fitWithin } from "./reviewPhoto";

/** Centre-crops an image to a square and downsizes it to a small JPEG (about 30 KB) before upload. */
export async function toAvatarBlob(file: File, size = 256): Promise<Blob> {
  const bitmap = await createImageBitmap(file);
  const side = Math.min(bitmap.width, bitmap.height);
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("Browser tidak mendukung pemrosesan gambar.");
  ctx.fillStyle = "#ffffff"; // JPEG has no transparency
  ctx.fillRect(0, 0, size, size);
  ctx.drawImage(bitmap, (bitmap.width - side) / 2, (bitmap.height - side) / 2, side, side, 0, 0, size, size);
  bitmap.close();
  return new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("Gagal memproses gambar."))), "image/jpeg", 0.85),
  );
}

const toJpeg = (canvas: HTMLCanvasElement, quality: number) =>
  new Promise<Blob>((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("Gagal memproses foto."))), "image/jpeg", quality),
  );

/**
 * Downsizes a review photo (longest side 1280 px) and re-encodes it as JPEG, lowering the quality
 * and then the size until it fits the 512 KiB limit of the API. Keeps the original aspect ratio.
 */
export async function toReviewPhotoBlob(file: File): Promise<Blob> {
  const bitmap = await createImageBitmap(file);
  try {
    let { width, height } = fitWithin(bitmap.width, bitmap.height);
    for (let shrink = 0; shrink < 4; shrink++) {
      const canvas = document.createElement("canvas");
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext("2d");
      if (!ctx) throw new Error("Browser tidak mendukung pemrosesan gambar.");
      ctx.fillStyle = "#ffffff"; // JPEG has no transparency
      ctx.fillRect(0, 0, width, height);
      ctx.drawImage(bitmap, 0, 0, width, height);
      for (const q of REVIEW_PHOTO_QUALITIES) {
        const blob = await toJpeg(canvas, q);
        if (blob.size <= REVIEW_PHOTO_MAX_BYTES) return blob;
      }
      width = Math.max(1, Math.round(width * 0.75));
      height = Math.max(1, Math.round(height * 0.75));
    }
  } finally {
    bitmap.close();
  }
  throw new Error("Foto terlalu besar, pilih foto lain.");
}
