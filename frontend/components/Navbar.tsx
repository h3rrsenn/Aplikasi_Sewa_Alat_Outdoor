"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth, useCart } from "@/app/providers";
import UserMenu from "@/components/UserMenu";

export default function Navbar() {
  const { user, loading } = useAuth();
  const { items } = useCart();
  const pathname = usePathname();

  // Login and register show the logo above the form instead, so they have no top bar.
  if (pathname === "/login" || pathname === "/register") return null;

  return (
    <header className="bg-forest-900 text-white">
      <nav aria-label="Navigasi utama" className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
        <Link href="/" className="text-xl font-extrabold tracking-tight">⛺ Sewa<span className="text-amber-300">Gear</span></Link>
        {user && <Link href="/" className="text-sm hover:underline">Katalog</Link>}
        {user?.role === "customer" && <Link href="/cart" className="text-sm hover:underline">Keranjang ({items.length})</Link>}
        {user && <Link href="/rentals" className="text-sm hover:underline">{user.role === "customer" ? "Sewa Saya" : "Semua Sewa"}</Link>}
        {user && user.role !== "customer" && <Link href="/admin" className="text-sm hover:underline">Kelola</Link>}
        <div className="ml-auto flex items-center gap-3 text-sm">
          {loading ? null : user ? (
            <UserMenu />
          ) : (
            <>
              <Link href="/login" className="hover:underline">Masuk</Link>
              <Link href="/register" className="rounded-lg bg-ember px-3 py-1 font-semibold text-white hover:opacity-90">Daftar</Link>
            </>
          )}
        </div>
      </nav>
    </header>
  );
}
