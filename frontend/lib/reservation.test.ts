import { describe, expect, it } from "vitest";
import { PICKUP_SLOTS, isValidPickup, methodLabel, minutesUntil, pickupSlots, remainingText, reservationCode } from "./reservation";
import { rentalSchema } from "./schemas";
import { addDays, todayISO } from "./rental";

describe("reservation helpers", () => {
  it("builds half-hour pickup slots inside opening hours", () => {
    expect(PICKUP_SLOTS[0]).toBe("08:00");
    expect(PICKUP_SLOTS.at(-1)).toBe("17:00");
    expect(PICKUP_SLOTS).toHaveLength(19);
    expect(pickupSlots("09:00", "10:00", 30)).toEqual(["09:00", "09:30", "10:00"]);
  });
  it("validates pickup times like the backend", () => {
    expect(isValidPickup("08:00")).toBe(true);
    expect(isValidPickup("17:00")).toBe(true);
    expect(isValidPickup("07:59")).toBe(false);
    expect(isValidPickup("17:01")).toBe(false);
    expect(isValidPickup("9:00")).toBe(false);
  });
  it("formats the reservation code and method labels", () => {
    expect(reservationCode(42)).toBe("SG-000042");
    expect(methodLabel.qris).toBe("QRIS");
  });
  it("describes the remaining payment time", () => {
    const now = Date.parse("2030-01-01T10:00:00Z");
    expect(minutesUntil("2030-01-01T15:20:00Z", now)).toBe(320);
    expect(remainingText(320)).toBe("5 jam 20 menit");
    expect(remainingText(120)).toBe("2 jam");
    expect(remainingText(35)).toBe("35 menit");
    expect(remainingText(0)).toBe("waktu habis");
  });
});

describe("rentalSchema reservation fields", () => {
  const base = { start_date: addDays(todayISO(), 1), end_date: addDays(todayISO(), 2), items: [{ gear_id: 1, quantity: 1 }] };
  it("accepts a pickup time and note", () => {
    expect(rentalSchema.safeParse({ ...base, pickup_time: "10:30", notes: "Siapkan rain cover" }).success).toBe(true);
  });
  it("rejects pickup outside opening hours", () => {
    expect(rentalSchema.safeParse({ ...base, pickup_time: "21:00", notes: "" }).success).toBe(false);
  });
  it("rejects notes that are too long", () => {
    expect(rentalSchema.safeParse({ ...base, pickup_time: "09:00", notes: "x".repeat(301) }).success).toBe(false);
  });
});
