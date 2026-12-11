"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/app/providers";

export default function AdminNav() {
  const path = usePathname();
  const { user } = useAuth();
  const items = [
    { href: "/admin", label: "Alat" },
    { href: "/admin/categories", label: "Kategori" },
    ...(user?.role === "admin" ? [{ href: "/admin/users", label: "Pengguna" }] : []),
  ];
  return (
    <nav aria-label="Menu kelola" className="flex flex-wrap gap-2">
      {items.map((i) => (
        <Link key={i.href} href={i.href} aria-current={path === i.href ? "page" : undefined}
          className={path === i.href ? "btn bg-forest-700 text-white" : "btn-ghost"}>{i.label}</Link>
      ))}
    </nav>
  );
}
