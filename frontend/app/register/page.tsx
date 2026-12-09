"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useAuth } from "@/app/providers";
import Brand from "@/components/Brand";
import { api, errMsg } from "@/lib/api";
import { registerSchema } from "@/lib/schemas";
import type { User } from "@/lib/types";

export default function RegisterPage() {
  const { setUser } = useAuth();
  const router = useRouter();
  const [form, setForm] = useState({ name: "", email: "", password: "" });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.value });

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const parsed = registerSchema.safeParse(form);
    if (!parsed.success) return setError(parsed.error.issues[0].message);
    setBusy(true); setError("");
    try {
      setUser(await api<User>("/auth/register", { method: "POST", json: parsed.data }));
      router.push("/");
    } catch (err) { setError(errMsg(err)); } finally { setBusy(false); }
  }

  return (
    <div className="mx-auto max-w-md space-y-6 pt-4">
    <Brand />
    <form onSubmit={submit} className="card space-y-4">
      <h1 className="text-2xl font-extrabold">Daftar</h1>
      {error && <p className="err" role="alert">{error}</p>}
      <div><label className="label" htmlFor="name">Nama</label><input id="name" className="input" value={form.name} onChange={set("name")} /></div>
      <div><label className="label" htmlFor="email">Email</label><input id="email" type="email" className="input" value={form.email} onChange={set("email")} /></div>
      <div><label className="label" htmlFor="password">Password (min. 8 karakter)</label>
        <input id="password" type="password" className="input" value={form.password} onChange={set("password")} autoComplete="new-password" /></div>
      <button className="btn-primary w-full" disabled={busy}>{busy ? "Memproses…" : "Buat akun"}</button>
      <p className="text-sm text-stone-600">Sudah punya akun? <Link className="font-semibold text-forest-700 underline" href="/login">Masuk</Link></p>
    </form>
    </div>
  );
}
