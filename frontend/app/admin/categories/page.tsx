"use client";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useAuth } from "@/app/providers";
import AdminNav from "@/components/AdminNav";
import { api, errMsg } from "@/lib/api";
import type { Category } from "@/lib/types";

export default function AdminCategories() {
  const { user, loading } = useAuth();
  const [cats, setCats] = useState<Category[] | null>(null);
  const [name, setName] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const isAdmin = user?.role === "admin";
  const isStaff = isAdmin || user?.role === "staff";

  const load = useCallback(() => api<Category[]>("/categories").then(setCats).catch((e) => setMsg({ ok: false, text: errMsg(e) })), []);
  useEffect(() => { if (isStaff) load(); }, [isStaff, load]);

  async function run(fn: () => Promise<unknown>, ok: string) {
    try { await fn(); setMsg({ ok: true, text: ok }); await load(); } catch (e) { setMsg({ ok: false, text: errMsg(e) }); }
  }

  if (loading) return <p role="status">Memuat…</p>;
  if (!isStaff) return <p className="err">Halaman ini hanya untuk staf. <Link href="/" className="underline">Kembali</Link></p>;

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold">Kelola Kategori</h1>
      <AdminNav />
      {msg && <p className={msg.ok ? "ok" : "err"} role="status">{msg.text}</p>}
      <form className="flex max-w-md gap-2" onSubmit={(e) => {
        e.preventDefault();
        if (name.trim().length < 2) return setMsg({ ok: false, text: "Nama kategori minimal 2 karakter" });
        run(() => api("/categories", { method: "POST", json: { name, description: "" } }), "Kategori ditambahkan").then(() => setName(""));
      }}>
        <label htmlFor="cat" className="sr-only">Nama kategori baru</label>
        <input id="cat" className="input" placeholder="Kategori baru" value={name} onChange={(e) => setName(e.target.value)} />
        <button className="btn-primary">Tambah</button>
      </form>
      {!cats && <p role="status">Memuat…</p>}
      {cats?.length === 0 && <p className="text-stone-600">Belum ada kategori.</p>}
      <ul className="grid gap-2 sm:grid-cols-2">
        {cats?.map((c) => (
          <li key={c.id} className="card flex items-center justify-between !p-4">
            <span className="font-medium">{c.name}</span>
            {isAdmin && <button className="text-red-600 hover:underline" onClick={() => run(() => api(`/categories/${c.id}`, { method: "DELETE" }), "Kategori dihapus")}>Hapus<span className="sr-only"> {c.name}</span></button>}
          </li>
        ))}
      </ul>
    </div>
  );
}
