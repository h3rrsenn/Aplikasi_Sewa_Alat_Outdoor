"use client";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useAuth } from "@/app/providers";
import AdminNav from "@/components/AdminNav";
import { api, errMsg } from "@/lib/api";
import type { User } from "@/lib/types";

export default function AdminUsers() {
  const { user, loading } = useAuth();
  const [users, setUsers] = useState<User[] | null>(null);
  const [error, setError] = useState("");
  const isAdmin = user?.role === "admin";

  const load = useCallback(() => api<User[]>("/users?limit=100").then(setUsers).catch((e) => setError(errMsg(e))), []);
  useEffect(() => { if (isAdmin) load(); }, [isAdmin, load]);

  if (loading) return <p role="status">Memuat…</p>;
  if (!isAdmin) return <p className="err">Halaman ini hanya untuk admin. <Link href="/" className="underline">Kembali</Link></p>;

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold">Daftar Pengguna</h1>
      <AdminNav />
      {error && <p className="err" role="alert">{error}</p>}
      {!users && !error && <p role="status">Memuat…</p>}
      {users?.length === 0 && <p className="text-stone-600">Belum ada pengguna.</p>}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <caption className="sr-only">Daftar pengguna dan role</caption>
          <thead className="text-stone-600"><tr><th scope="col" className="p-2">Nama</th><th scope="col">Email</th><th scope="col">Role</th></tr></thead>
          <tbody>
            {users?.map((u) => (
              <tr key={u.id} className="border-t">
                <td className="p-2">{u.name}</td><td>{u.email}</td>
                <td>{u.role}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
