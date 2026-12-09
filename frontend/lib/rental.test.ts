import { describe, expect, it } from "vitest";
import { addDays, daysBetween, estimateTotal } from "./rental";
import { changeEmailSchema, changePasswordSchema, loginSchema, rentalSchema, registerSchema } from "./schemas";

describe("rental maths", () => {
  it("counts days inclusively", () => {
    expect(daysBetween("2026-12-01", "2026-12-01")).toBe(1);
    expect(daysBetween("2026-12-01", "2026-12-04")).toBe(4);
    expect(daysBetween("2026-12-05", "2026-12-01")).toBe(0);
  });
  it("estimates the total", () => {
    const lines = [{ price: 50_000, quantity: 2 }, { price: 25_000, quantity: 1 }];
    expect(estimateTotal("2026-12-01", "2026-12-03", lines)).toBe(375_000);
  });
  it("adds days", () => expect(addDays("2026-12-30", 3)).toBe("2027-01-02"));
});

describe("zod schemas", () => {
  it("validates login", () => {
    expect(loginSchema.safeParse({ email: "a@b.id", password: "x" }).success).toBe(true);
    expect(loginSchema.safeParse({ email: "salah", password: "x" }).success).toBe(false);
  });
  it("requires strong-enough registration", () => {
    expect(registerSchema.safeParse({ name: "Budi", email: "a@b.id", password: "12345678" }).success).toBe(true);
    expect(registerSchema.safeParse({ name: "B", email: "a@b.id", password: "123" }).success).toBe(false);
  });
  it("rejects past or inverted rental dates", () => {
    const base = { items: [{ gear_id: 1, quantity: 1 }] };
    expect(rentalSchema.safeParse({ ...base, start_date: "2020-01-01", end_date: "2020-01-02" }).success).toBe(false);
    const t = new Date(Date.now() + 5 * 86_400_000).toISOString().slice(0, 10);
    const t2 = new Date(Date.now() + 6 * 86_400_000).toISOString().slice(0, 10);
    expect(rentalSchema.safeParse({ ...base, start_date: t2, end_date: t }).success).toBe(false);
    expect(rentalSchema.safeParse({ ...base, start_date: t, end_date: t2 }).success).toBe(true);
  });
});

describe("profile schemas", () => {
  it("validates email change", () => {
    expect(changeEmailSchema.safeParse({ email: "baru@x.id", password: "rahasia123" }).success).toBe(true);
    expect(changeEmailSchema.safeParse({ email: "baru", password: "rahasia123" }).success).toBe(false);
    expect(changeEmailSchema.safeParse({ email: "baru@x.id", password: "" }).success).toBe(false);
  });
  it("validates password change", () => {
    const ok = { current_password: "lama-12345", new_password: "baru-12345", confirm: "baru-12345" };
    expect(changePasswordSchema.safeParse(ok).success).toBe(true);
    expect(changePasswordSchema.safeParse({ ...ok, new_password: "short", confirm: "short" }).success).toBe(false);
    expect(changePasswordSchema.safeParse({ ...ok, confirm: "beda-12345" }).success).toBe(false);
    expect(changePasswordSchema.safeParse({ ...ok, new_password: "lama-12345", confirm: "lama-12345" }).success).toBe(false);
  });
});
