"use client";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { useAuth } from "@/app/providers";
import Avatar from "@/components/Avatar";
import { api, errMsg } from "@/lib/api";
import { dateOnly } from "@/lib/format";
import { toAvatarBlob } from "@/lib/image";
import { EMAIL_CHANGED_PARAM, rememberLoginEmail } from "@/lib/loginNotice";
import { changeEmailSchema, changePasswordSchema, nameSchema } from "@/lib/schemas";
import type { User } from "@/lib/types";

type Msg = { ok: boolean; text: string } | null;
const ALLOWED = ["image/jpeg", "image/png", "image/webp"];

function Notice({ msg }: { msg: Msg }) {
  return msg ? <p className={msg.ok ? "ok" : "err"} role={msg.ok ? "status" : "alert"}>{msg.text}</p> : null;
}

export default function ProfilePage() {
  const { user, loading, setUser } = useAuth();
  const fileInput = useRef<HTMLInputElement>(null);
  const [photoMsg, setPhotoMsg] = useState<Msg>(null);
  const [photoBusy, setPhotoBusy] = useState(false);
  const [name, setName] = useState("");
  const [nameMsg, setNameMsg] = useState<Msg>(null);
  const [email, setEmail] = useState("");
  const [emailPw, setEmailPw] = useState("");
  const [emailMsg, setEmailMsg] = useState<Msg>(null);
  const [pw, setPw] = useState({ current_password: "", new_password: "", confirm: "" });
  const [pwMsg, setPwMsg] = useState<Msg>(null);

  useEffect(() => { if (user) { setName(user.name); setEmail(user.email); } }, [user]);

  if (loading) return <p role="status">Memuat…</p>;
  if (!user) return <p>Silakan <Link href="/login" className="font-semibold underline">masuk</Link>.</p>;

  async function onPick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = ""; // allow picking the same file again
    if (!file) return;
    if (!ALLOWED.includes(file.type)) return setPhotoMsg({ ok: false, text: "Format foto harus JPG, PNG, atau WebP." });
    if (file.size > 10 * 1024 * 1024) return setPhotoMsg({ ok: false, text: "Ukuran foto maksimal 10 MB." });
    setPhotoBusy(true); setPhotoMsg(null);
    try {
      const blob = await toAvatarBlob(file);
      setUser(await api<User>("/users/me/avatar", { method: "PUT", raw: blob, headers: { "Content-Type": "image/jpeg" } }));
      setPhotoMsg({ ok: true, text: "Foto profil diperbarui." });
    } catch (err) { setPhotoMsg({ ok: false, text: errMsg(err) }); } finally { setPhotoBusy(false); }
  }

  async function removePhoto() {
    setPhotoBusy(true); setPhotoMsg(null);
    try { setUser(await api<User>("/users/me/avatar", { method: "DELETE" })); setPhotoMsg({ ok: true, text: "Foto profil dihapus." }); }
    catch (err) { setPhotoMsg({ ok: false, text: errMsg(err) }); } finally { setPhotoBusy(false); }
  }

  async function saveName(e: React.FormEvent) {
    e.preventDefault();
    const parsed = nameSchema.safeParse(name);
    if (!parsed.success) return setNameMsg({ ok: false, text: parsed.error.issues[0].message });
    try { setUser(await api<User>("/users/me", { method: "PATCH", json: { name: parsed.data } })); setNameMsg({ ok: true, text: "Nama diperbarui." }); }
    catch (err) { setNameMsg({ ok: false, text: errMsg(err) }); }
  }

  async function saveEmail(e: React.FormEvent) {
    e.preventDefault();
    const parsed = changeEmailSchema.safeParse({ email, password: emailPw });
    if (!parsed.success) return setEmailMsg({ ok: false, text: parsed.error.issues[0].message });
    try {
      const updated = await api<User>("/users/me/email", { method: "PATCH", json: parsed.data });
      // The server has closed every session, this device included: sign in again with the new email.
      rememberLoginEmail(updated.email);
      setEmailPw("");
      // Full page load: the session is gone, so the app restarts signed out on the login page.
      window.location.assign(`/login?${EMAIL_CHANGED_PARAM}=1`);
    } catch (err) { setEmailMsg({ ok: false, text: errMsg(err) }); }
  }

  async function savePassword(e: React.FormEvent) {
    e.preventDefault();
    const parsed = changePasswordSchema.safeParse(pw);
    if (!parsed.success) return setPwMsg({ ok: false, text: parsed.error.issues[0].message });
    try {
      await api("/users/me/password", { method: "PUT", json: { current_password: pw.current_password, new_password: pw.new_password } });
      setPw({ current_password: "", new_password: "", confirm: "" });
      setPwMsg({ ok: true, text: "Password diubah. Perangkat lain telah dikeluarkan." });
    } catch (err) { setPwMsg({ ok: false, text: errMsg(err) }); }
  }

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <h1 className="text-3xl font-extrabold">Profil</h1>

      <section className="card space-y-4" aria-labelledby="photo-title">
        <h2 id="photo-title" className="text-xl font-bold">Foto profil</h2>
        <div className="flex flex-wrap items-center gap-5">
          <Avatar user={user} className="h-24 w-24 text-3xl" label="Foto profil" />
          <div className="space-y-2">
            <input ref={fileInput} data-testid="avatar-input" type="file" accept="image/jpeg,image/png,image/webp" className="hidden" onChange={onPick} tabIndex={-1} aria-hidden="true" />
            <div className="flex flex-wrap gap-2">
              <button type="button" className="btn-primary" disabled={photoBusy} onClick={() => fileInput.current?.click()}>{photoBusy ? "Memproses…" : "Ganti foto"}</button>
              {user.avatar_url && <button type="button" className="btn-ghost" disabled={photoBusy} onClick={removePhoto}>Hapus foto</button>}
            </div>
            <p className="text-xs text-stone-600">JPG, PNG, atau WebP. Foto dipotong persegi dan dikecilkan otomatis.</p>
          </div>
        </div>
        <Notice msg={photoMsg} />
      </section>

      <section className="card space-y-3" aria-labelledby="info-title">
        <h2 id="info-title" className="text-xl font-bold">Informasi akun</h2>
        <dl className="grid grid-cols-[auto,1fr] gap-x-4 gap-y-1 text-sm">
          <dt className="font-semibold">Role</dt><dd>{user.role}</dd>
          <dt className="font-semibold">Bergabung</dt><dd>{dateOnly(user.created_at)}</dd>
        </dl>
        <form onSubmit={saveName} className="space-y-3">
          <div><label className="label" htmlFor="name">Nama</label><input id="name" className="input" value={name} onChange={(e) => setName(e.target.value)} autoComplete="name" /></div>
          <Notice msg={nameMsg} />
          <button className="btn-primary">Simpan nama</button>
        </form>
      </section>

      <form onSubmit={saveEmail} className="card space-y-3" aria-labelledby="email-title">
        <h2 id="email-title" className="text-xl font-bold">Ganti email</h2>
        <div><label className="label" htmlFor="email">Email</label><input id="email" type="email" className="input" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" /></div>
        <div><label className="label" htmlFor="email-pw">Konfirmasi dengan password</label>
          <input id="email-pw" type="password" className="input" value={emailPw} onChange={(e) => setEmailPw(e.target.value)} autoComplete="current-password" /></div>
        <Notice msg={emailMsg} />
        <button className="btn-primary">Simpan email</button>
        <p className="text-xs text-stone-600">Setelah email diganti, kamu keluar dari semua perangkat dan perlu masuk kembali dengan email baru.</p>
      </form>

      <form onSubmit={savePassword} className="card space-y-3" aria-labelledby="pw-title">
        <h2 id="pw-title" className="text-xl font-bold">Ganti password</h2>
        <div><label className="label" htmlFor="pw-cur">Password saat ini</label>
          <input id="pw-cur" type="password" className="input" value={pw.current_password} onChange={(e) => setPw({ ...pw, current_password: e.target.value })} autoComplete="current-password" /></div>
        <div><label className="label" htmlFor="pw-new">Password baru (min. 8 karakter)</label>
          <input id="pw-new" type="password" className="input" value={pw.new_password} onChange={(e) => setPw({ ...pw, new_password: e.target.value })} autoComplete="new-password" /></div>
        <div><label className="label" htmlFor="pw-confirm">Ulangi password baru</label>
          <input id="pw-confirm" type="password" className="input" value={pw.confirm} onChange={(e) => setPw({ ...pw, confirm: e.target.value })} autoComplete="new-password" /></div>
        <Notice msg={pwMsg} />
        <button className="btn-primary">Simpan password</button>
        <p className="text-xs text-stone-600">Setelah password diganti, semua perangkat lain akan keluar otomatis.</p>
      </form>

      <p className="text-xs text-stone-600">SewaGear hanya menyimpan nama, email, hash password, dan foto profil opsional kamu.</p>
    </div>
  );
}
