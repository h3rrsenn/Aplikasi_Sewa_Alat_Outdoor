const idr = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });
export const rupiah = (n: number) => idr.format(n);
export const dateOnly = (iso: string) => iso.slice(0, 10);
export const dateTime = (iso: string) =>
  new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" }).format(new Date(iso));

export const statusLabel: Record<string, string> = {
  pending: "Menunggu persetujuan",
  approved: "Disetujui",
  rejected: "Ditolak",
  picked_up: "Sedang dipinjam",
  returned: "Dikembalikan",
  cancelled: "Dibatalkan",
};
