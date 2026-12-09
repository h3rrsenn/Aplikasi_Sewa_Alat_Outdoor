/** Reservation helpers. Opening hours mirror backend rental.OpenTime / rental.CloseTime. */
export const OPEN_TIME = "08:00";
export const CLOSE_TIME = "17:00";
export const DEFAULT_PICKUP = "09:00";
export const NOTES_MAX = 300;

/** Pickup slots every 30 minutes from opening to closing time (inclusive). */
export function pickupSlots(open = OPEN_TIME, close = CLOSE_TIME, stepMinutes = 30): string[] {
  const toMin = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5));
  const slots: string[] = [];
  for (let m = toMin(open); m <= toMin(close); m += stepMinutes) {
    slots.push(`${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`);
  }
  return slots;
}
export const PICKUP_SLOTS = pickupSlots();

export const isValidPickup = (t: string) => t.length === 5 && /^\d{2}:\d{2}$/.test(t) && t >= OPEN_TIME && t <= CLOSE_TIME;

/** Human-friendly reservation code derived from the rental id, e.g. 42 -> SG-000042. */
export const reservationCode = (id: number) => `SG-${String(id).padStart(6, "0")}`;

export const methodLabel: Record<string, string> = { transfer: "Transfer", ewallet: "E-wallet", cash: "Tunai", qris: "QRIS" };

/** Whole minutes left until an ISO timestamp; negative when it has passed. */
export function minutesUntil(iso: string, now = Date.now()): number {
  return Math.floor((Date.parse(iso) - now) / 60_000);
}

/** "5 jam 20 menit" / "35 menit" / "kurang dari 1 menit" style remaining-time text. */
export function remainingText(minutes: number): string {
  if (minutes <= 0) return "waktu habis";
  if (minutes < 1) return "kurang dari 1 menit";
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return h > 0 ? `${h} jam${m ? ` ${m} menit` : ""}` : `${m} menit`;
}
