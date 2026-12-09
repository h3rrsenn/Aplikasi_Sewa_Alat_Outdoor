/** Inclusive day count between two YYYY-MM-DD dates (same day = 1). Mirrors backend rental.Days. */
export function daysBetween(start: string, end: string): number {
  const ms = Date.parse(end) - Date.parse(start);
  if (Number.isNaN(ms) || ms < 0) return 0;
  return Math.round(ms / 86_400_000) + 1;
}

export function estimateTotal(start: string, end: string, lines: { price: number; quantity: number }[]): number {
  const perDay = lines.reduce((sum, l) => sum + l.price * l.quantity, 0);
  return perDay * daysBetween(start, end);
}

export const todayISO = () => new Date().toISOString().slice(0, 10);
export function addDays(iso: string, n: number): string {
  const d = new Date(`${iso}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}
