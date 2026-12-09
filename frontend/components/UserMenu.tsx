"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useAuth } from "@/app/providers";
import Avatar from "@/components/Avatar";

/** Avatar button that opens an account dropdown (disclosure pattern: Tab-navigable, Esc closes). */
export default function UserMenu() {
  const { user, logout } = useAuth();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => { if (wrap.current && !wrap.current.contains(e.target as Node)) setOpen(false); };
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") { setOpen(false); button.current?.focus(); } };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => { document.removeEventListener("mousedown", onDown); document.removeEventListener("keydown", onKey); };
  }, [open]);

  if (!user) return null;
  const staff = user.role !== "customer";
  const item = "block w-full rounded-lg px-3 py-2 text-left text-sm text-stone-900 hover:bg-forest-50";

  return (
    <div ref={wrap} className="relative">
      <button ref={button} type="button" aria-label="Menu akun" aria-haspopup="true" aria-expanded={open} aria-controls="account-panel"
        onClick={() => setOpen((o) => !o)}
        className="flex items-center gap-2 rounded-full border border-white/30 py-1 pl-1 pr-3 hover:bg-white/10">
        <Avatar user={user} />
        <span className="hidden max-w-[8rem] truncate text-sm sm:inline">{user.name}</span>
        <svg aria-hidden="true" viewBox="0 0 20 20" className={`h-4 w-4 transition ${open ? "rotate-180" : ""}`} fill="currentColor"><path d="M5.5 7.5 10 12l4.5-4.5-1.4-1.4L10 9.2 6.9 6.1z" /></svg>
      </button>

      {open && (
        <div id="account-panel" className="absolute right-0 z-50 mt-2 w-64 rounded-2xl border border-stone-200 bg-white p-2 shadow-lg">
          <div className="border-b border-stone-200 px-3 pb-2 pt-1">
            <p className="truncate font-semibold text-stone-900">{user.name}</p>
            <p className="truncate text-xs text-stone-600">{user.email}</p>
            <span className="mt-1 inline-block rounded-full bg-forest-100 px-2 py-0.5 text-xs font-semibold text-forest-900">{user.role}</span>
          </div>
          <div className="py-1">
            <Link href="/profile" className={item} onClick={() => setOpen(false)}>Profil saya</Link>
            <Link href="/rentals" className={item} onClick={() => setOpen(false)}>{staff ? "Semua penyewaan" : "Sewa saya"}</Link>
            {staff && <Link href="/admin" className={item} onClick={() => setOpen(false)}>Kelola alat</Link>}
          </div>
          <div className="border-t border-stone-200 pt-1">
            <button type="button" className={`${item} text-red-700`}
              onClick={async () => { setOpen(false); await logout(); router.push("/login"); }}>Keluar</button>
          </div>
        </div>
      )}
    </div>
  );
}
