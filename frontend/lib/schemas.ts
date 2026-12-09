// Zod schemas are for form UX only. The Go API is the source of truth for validation.
import { z } from "zod";
import { daysBetween, todayISO } from "./rental";
import { DEFAULT_PICKUP, NOTES_MAX, isValidPickup } from "./reservation";

export const loginSchema = z.object({
  email: z.string().email("Email tidak valid"),
  password: z.string().min(1, "Password wajib diisi"),
});
export const registerSchema = z.object({
  name: z.string().trim().min(2, "Nama minimal 2 karakter").max(80),
  email: z.string().email("Email tidak valid"),
  password: z.string().min(8, "Password minimal 8 karakter").max(128),
});
export const rentalSchema = z
  .object({
    start_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal mulai wajib diisi"),
    end_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal selesai wajib diisi"),
    items: z.array(z.object({ gear_id: z.number().int().positive(), quantity: z.number().int().min(1).max(20) })).min(1, "Keranjang kosong"),
    pickup_time: z.string().refine(isValidPickup, "Jam ambil harus di antara 08:00 dan 17:00").default(DEFAULT_PICKUP),
    notes: z.string().max(NOTES_MAX, `Catatan maksimal ${NOTES_MAX} karakter`).default(""),
  })
  .refine((v) => v.start_date >= todayISO(), { message: "Tanggal mulai tidak boleh di masa lalu", path: ["start_date"] })
  .refine((v) => v.end_date >= v.start_date, { message: "Tanggal selesai harus setelah tanggal mulai", path: ["end_date"] })
  .refine((v) => daysBetween(v.start_date, v.end_date) <= 30, { message: "Maksimal sewa 30 hari", path: ["end_date"] });
export const reviewSchema = z.object({
  rating: z.number().int().min(1).max(5),
  comment: z.string().max(1000),
});
export const gearSchema = z.object({
  category_id: z.number().int().positive("Pilih kategori"),
  name: z.string().trim().min(2, "Nama minimal 2 karakter").max(120),
  description: z.string().max(2000),
  daily_price: z.number().int().min(0),
  stock: z.number().int().min(0).max(10000),
});

export const nameSchema = z.string().trim().min(2, "Nama minimal 2 karakter").max(80, "Nama maksimal 80 karakter");
export const changeEmailSchema = z.object({
  email: z.string().trim().email("Email tidak valid").max(254, "Email terlalu panjang"),
  password: z.string().min(1, "Masukkan password untuk konfirmasi"),
});
export const changePasswordSchema = z
  .object({
    current_password: z.string().min(1, "Password saat ini wajib diisi"),
    new_password: z.string().min(8, "Password baru minimal 8 karakter").max(128, "Password baru maksimal 128 karakter"),
    confirm: z.string(),
  })
  .refine((v) => v.new_password === v.confirm, { message: "Konfirmasi password tidak sama", path: ["confirm"] })
  .refine((v) => v.new_password !== v.current_password, { message: "Password baru harus berbeda dari yang lama", path: ["new_password"] });
