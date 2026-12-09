import { describe, expect, it } from "vitest";
import { gearImageUrl, hasGearImage } from "./gearImage";

describe("gear image helpers", () => {
  it("has no photo while image_version is 0", () => {
    expect(hasGearImage({ image_version: 0 })).toBe(false);
    expect(hasGearImage({ image_version: 3 })).toBe(true);
  });
  it("builds a cache-busting URL", () => {
    expect(gearImageUrl({ id: 7, image_version: 2 })).toBe("/api/v1/gears/7/image?v=2");
  });
});
