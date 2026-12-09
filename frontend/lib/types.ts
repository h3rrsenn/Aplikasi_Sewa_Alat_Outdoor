export type Role = "admin" | "staff" | "customer";
export type RentalStatus = "pending" | "approved" | "rejected" | "picked_up" | "returned" | "cancelled";

export interface User { id: number; email: string; name: string; role: Role; created_at: string; avatar_url: string }
export interface Category { id: number; name: string; description: string }
export interface Gear {
  id: number; category_id: number; name: string; description: string;
  daily_price: number; stock: number; active: boolean; created_at: string;
  /** 0 = no photo; otherwise the photo exists and this number is the cache buster (see lib/gearImage.ts). */
  image_version: number;
}
/** A review photo; url is public and cacheable. */
export interface ReviewImage { id: number; url: string }
export interface Review {
  id: number; gear_id: number; user_id: number; author_name: string;
  rating: number; comment: string; created_at: string;
  /** Up to three photos (always an array, empty when none). */
  images: ReviewImage[];
}
export interface RentalItem { rental_id: number; gear_id: number; gear_name: string; quantity: number; unit_price: number }
export interface Rental {
  id: number; customer_id: number; start_date: string; end_date: string;
  status: RentalStatus; total_price: number; created_at: string;
  /** Reservation details: collection time (HH:MM), note for the warehouse, last status change. */
  pickup_time: string; notes: string; status_changed_at: string;
}
/** payment_due_at is only present while the reservation is approved and waiting for payment. */
export interface RentalDetail extends Rental { items: RentalItem[]; payment_due_at?: string }
export type PaymentMethod = "transfer" | "ewallet" | "cash" | "qris";
export interface Payment {
  id: number; rental_id: number; amount: number; method: PaymentMethod;
  status: "pending" | "paid" | "refunded"; created_at: string;
  /** Dynamic QRIS string to render as a QR code (empty for other methods). */
  qris_payload: string;
}
