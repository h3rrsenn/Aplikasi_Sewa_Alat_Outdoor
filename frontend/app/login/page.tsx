"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/app/providers";
import Brand from "@/components/Brand";
import { api, errMsg } from "@/lib/api";
import { EMAIL_CHANGED_PARAM, takeLoginEmail } from "@/lib/loginNotice";
import { loginSchema } from "@/lib/schemas";
import type { User } from "@/lib/types";

export default function LoginPage() {
  const { setUser } = useAuth();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [expired, setExpired] = useState(false);
  const [emailChanged, setEmailChanged] = useState(false);
  useEffect(() => {
    const q = new URLSearchParams(window.location.search);
    setExpired(q.get("expired") === "1");
    if (q.get(EMAIL_CHANGED_PARAM) === "1") {
      setEmailChanged(true);
      setEmail(takeLoginEmail()); // the new email, handed over by the profile page
    }
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const parsed = loginSchema.safeParse({ email, password });
    if (!parsed.success) return setError(parsed.error.issues[0].message);
    setBusy(true); setError("");
    try {
      setUser(await api<User>("/auth/login", { method: "POST", json: parsed.data }));
      router.push("/");
    } catch (err) { setError(errMsg(err)); } finally { setBusy(false); }
  }

  return (
    <div className="mx-auto max-w-md space-y-6 pt-4">
    <Brand />
    <form onSubmit={submit} className="card space-y-4">
      <h1 className="text-2xl font-extrabold">Masuk</h1>
      {expired && <p className="err" role="status">Sesi kamu telah berakhir. Silakan masuk lagi.</p>}
      {emailChanged && <p className="ok" role="status">Email berhasil diganti. Silakan masuk kembali dengan email baru.</p>}
      {error && <p className="err" role="alert">{error}</p>}
      <div><label className="label" htmlFor="email">Email</label>
        <input id="email" type="email" className="input" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" /></div>
      <div><label className="label" htmlFor="password">Password</label>
        <input id="password" type="password" className="input" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" /></div>
      <button className="btn-primary w-full" disabled={busy}>{busy ? "Memproses…" : "Masuk"}</button>
      <p className="text-sm text-stone-600">Belum punya akun? <Link className="font-semibold text-forest-700 underline" href="/register">Daftar</Link></p>
    </form>
    </div>
  );
}
