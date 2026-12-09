/** Review photo rules. They mirror the backend (review.MaxImagesPerReview / review.MaxImageBytes). */
export const REVIEW_PHOTO_MAX = 3;
export const REVIEW_PHOTO_MAX_BYTES = 512 * 1024;
/** Size of the file the user may pick; it is downsized in the browser before upload. */
export const REVIEW_PHOTO_PICK_MAX_BYTES = 10 * 1024 * 1024;
export const REVIEW_PHOTO_TYPES = ["image/jpeg", "image/png", "image/webp"];
export const REVIEW_PHOTO_MAX_SIDE = 1280;
/** JPEG qualities tried from best to smallest until the photo fits REVIEW_PHOTO_MAX_BYTES. */
export const REVIEW_PHOTO_QUALITIES = [0.85, 0.75, 0.65, 0.55, 0.45];

/** Scales (width, height) down so the longer side is at most maxSide; never scales up. */
export function fitWithin(width: number, height: number, maxSide = REVIEW_PHOTO_MAX_SIDE): { width: number; height: number } {
  const longest = Math.max(width, height);
  if (longest <= maxSide) return { width, height };
  const scale = maxSide / longest;
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
}

/** Returns an error message for a file the user picked, or null when it can be used. */
export function validatePhotoFile(file: { type: string; size: number }, alreadyPicked: number): string | null {
  if (alreadyPicked >= REVIEW_PHOTO_MAX) return `Maksimal ${REVIEW_PHOTO_MAX} foto per ulasan.`;
  if (!REVIEW_PHOTO_TYPES.includes(file.type)) return "Format foto harus JPG, PNG, atau WebP.";
  if (file.size > REVIEW_PHOTO_PICK_MAX_BYTES) return "Ukuran foto maksimal 10 MB.";
  return null;
}

/** How many more photos can be added to a review that already has `existing` photos. */
export const photoSlotsLeft = (existing: number) => Math.max(0, REVIEW_PHOTO_MAX - existing);
