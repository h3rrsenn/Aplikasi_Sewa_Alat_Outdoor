import { statusLabel } from "@/lib/format";

const color: Record<string, string> = {
  pending: "bg-amber-100 text-amber-800",
  approved: "bg-sky-100 text-sky-800",
  picked_up: "bg-violet-100 text-violet-800",
  returned: "bg-forest-100 text-forest-900",
  rejected: "bg-red-100 text-red-800",
  cancelled: "bg-stone-200 text-stone-700",
};

export default function StatusBadge({ status }: { status: string }) {
  return <span className={`rounded-full px-3 py-1 text-xs font-semibold ${color[status] ?? "bg-stone-100"}`}>{statusLabel[status] ?? status}</span>;
}
