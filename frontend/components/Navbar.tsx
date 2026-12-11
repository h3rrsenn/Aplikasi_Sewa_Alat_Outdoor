"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth, useCart } from "@/app/providers";
import UserMenu from "@/components/UserMenu";
 

// upd navbar mobile
// min-h-11 = 44px touch target; whitespace-nowrap keeps each link on one line inside the scrolling row.
const link = "inline-flex min-h-11 shrink-0 items-center whitespace-nowrap rounded-lg px-3 text-sm hover:bg-white/10 hover:underline";

export default function Navbar() {
  const { user, loading } = useAuth();
  const { items } = useCart();
  const pathname = usePathname();

  // Login and register show the logo above the form instead, so they have no top bar.
  if (pathname === "/login" || pathname === "/register") return null;

  return (
    <header className="bg-forest-900 text-white">
      <nav aria-label="Navigasi utama" className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 px-4 py-2 md:flex-nowrap md:py-3">
        <Link href="/" className="shrink-0 text-xl font-extrabold tracking-tight">⛺ Sewa<span className="text-amber-300">Gear</span></Link>
        <div className="order-3 -mx-4 flex w-[calc(100%+2rem)] items-center gap-1 overflow-x-auto px-4 md:order-none md:mx-0 md:w-auto md:flex-1 md:overflow-visible md:px-0">
          {user && <Link href="/" className={link}>Katalog</Link>}
          {user?.role === "customer" && <Link href="/cart" className={link}>Keranjang ({items.length})</Link>}
          {user && <Link href="/rentals" className={link}>{user.role === "customer" ? "Sewa Saya" : "Semua Sewa"}</Link>}
          {user && user.role !== "customer" && <Link href="/admin" className={link}>Kelola</Link>}
        </div>
        <div className="ml-auto flex shrink-0 items-center gap-3 text-sm">
          {loading ? null : user ? (
            <UserMenu />
          ) : (
            <>
              <Link href="/login" className="py-2 hover:underline">Masuk</Link>
              <Link href="/register" className="rounded-lg bg-ember px-3 py-2 font-semibold text-white hover:opacity-90">Daftar</Link>
            </>
          )}
        </div>
      </nav>
    </header>
  );
}
