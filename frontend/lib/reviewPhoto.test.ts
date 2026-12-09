import { describe, expect, it } from "vitest";
import { REVIEW_PHOTO_MAX, REVIEW_PHOTO_PICK_MAX_BYTES, fitWithin, photoSlotsLeft, validatePhotoFile } from "./reviewPhoto";

describe("review photo rules", () => {
  it("keeps small photos as they are", () => {
    expect(fitWithin(800, 600)).toEqual({ width: 800, height: 600 });
    expect(fitWithin(1280, 720)).toEqual({ width: 1280, height: 720 });
  });
  it("scales large photos so the longest side is 1280 px, keeping the aspect ratio", () => {
    expect(fitWithin(4000, 3000)).toEqual({ width: 1280, height: 960 });
    expect(fitWithin(3000, 4000)).toEqual({ width: 960, height: 1280 });
    expect(fitWithin(10000, 1)).toEqual({ width: 1280, height: 1 });
    expect(fitWithin(2000, 1000, 500)).toEqual({ width: 500, height: 250 });
  });
  it("accepts JPG, PNG and WebP up to 10 MB", () => {
    for (const type of ["image/jpeg", "image/png", "image/webp"]) {
      expect(validatePhotoFile({ type, size: 1000 }, 0)).toBeNull();
    }
    expect(validatePhotoFile({ type: "image/png", size: REVIEW_PHOTO_PICK_MAX_BYTES }, 0)).toBeNull();
  });
  it("rejects other formats and oversized files", () => {
    expect(validatePhotoFile({ type: "image/gif", size: 1000 }, 0)).toBe("Format foto harus JPG, PNG, atau WebP.");
    expect(validatePhotoFile({ type: "text/plain", size: 10 }, 0)).toBe("Format foto harus JPG, PNG, atau WebP.");
    expect(validatePhotoFile({ type: "image/png", size: REVIEW_PHOTO_PICK_MAX_BYTES + 1 }, 0)).toBe("Ukuran foto maksimal 10 MB.");
  });
  it("allows at most three photos per review", () => {
    expect(REVIEW_PHOTO_MAX).toBe(3);
    expect(validatePhotoFile({ type: "image/png", size: 10 }, 2)).toBeNull();
    expect(validatePhotoFile({ type: "image/png", size: 10 }, 3)).toBe("Maksimal 3 foto per ulasan.");
    expect(photoSlotsLeft(0)).toBe(3);
    expect(photoSlotsLeft(2)).toBe(1);
    expect(photoSlotsLeft(5)).toBe(0);
  });
});
