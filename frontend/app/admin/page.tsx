"use client";
import Link from "next/link";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useAuth } from "@/app/providers";
import AdminNav from "@/components/AdminNav";
import GearImage from "@/components/GearImage";
import { api, errMsg } from "@/lib/api";
import { rupiah } from "@/lib/format";
import { hasGearImage } from "@/lib/gearImage";
import { toReviewPhotoBlob } from "@/lib/image";
import { validatePhotoFile } from "@/lib/reviewPhoto";
import { gearSchema } from "@/lib/schemas";
import type { Category, Gear } from "@/lib/types";

type Status = "active" | "archived" | "all";
type Form = { category_id: number; name: string; description: string; daily_price: number; stock: number };
const EMPTY: Form = { category_id: 0, name: "", description: "", daily_price: 0, stock: 1 };
const TABS: { key: Status; label: string }[] = [
  { key: "active", label: "Aktif" },
  { key: "archived", label: "Diarsipkan" },
  { key: "all", label: "Semua" },
];

export default function AdminPage() {
  const { user, loading } = useAuth();
  const [gears, setGears] = useState<Gear[] | null>(null);
  const [cats, setCats] = useState<Category[]>([]);
  const [status, setStatus] = useState<Status>("active");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [form, setForm] = useState<Form>(EMPTY);
  const [editing, setEditing] = useState<Gear | null>(null);
  const [edit, setEdit] = useState<Form>(EMPTY);
  const editRef = useRef<HTMLFormElement>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const [photoBusy, setPhotoBusy] = useState(false);
  const isAdmin = user?.role === "admin";
  const isStaff = isAdmin || user?.role === "staff";
  const catName = useMemo(() => new Map(cats.map((c) => [c.id, c.name])), [cats]);

  const load = useCallback(async () => {
    try {
      const [g, c] = await Promise.all([api<Gear[]>(`/admin/gears?status=${status}&limit=100`), api<Category[]>("/categories")]);
      setGears(g); setCats(c);
    } catch (e) { setGears([]); setMsg({ ok: false, text: errMsg(e) }); }
  }, [status]);

  useEffect(() => { if (isStaff) { setGears(null); load(); } }, [isStaff, load]);

  async function run(fn: () => Promise<unknown>, okText: string): Promise<boolean> {
    try { await fn(); setMsg({ ok: true, text: okText }); await load(); return true; }
    catch (e) { setMsg({ ok: false, text: errMsg(e) }); return false; }
  }

  function startEdit(g: Gear) {
    setEditing(g);
    setEdit({ category_id: g.category_id, name: g.name, description: g.description, daily_price: g.daily_price, stock: g.stock });
    setMsg(null);
    setTimeout(() => editRef.current?.scrollIntoView({ behavior: "smooth", block: "center" }), 0);
  }

  async function saveEdit(e: React.FormEvent) {
    e.preventDefault();
    if (!editing) return;
    const parsed = gearSchema.safeParse(edit);
    if (!parsed.success) return setMsg({ ok: false, text: parsed.error.issues[0].message });
    if (await run(() => api(`/gears/${editing.id}`, { method: "PUT", json: parsed.data }), `“${parsed.data.name}” diperbarui`)) setEditing(null);
  }

  // The photo is saved right away (separately from "Simpan perubahan"), like the profile picture.
  async function uploadPhoto(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = ""; // allow picking the same file again
    if (!file || !editing) return;
    const problem = validatePhotoFile(file, 0);
    if (problem) return setMsg({ ok: false, text: problem });
    setPhotoBusy(true);
    try {
      const blob = await toReviewPhotoBlob(file);
      const updated = await api<Gear>(`/gears/${editing.id}/image`, { method: "PUT", raw: blob, headers: { "Content-Type": blob.type || "image/jpeg" } });
      setEditing(updated);
      setMsg({ ok: true, text: "Foto alat diperbarui" });
      await load();
    } catch (err) { setMsg({ ok: false, text: errMsg(err) }); }
    finally { setPhotoBusy(false); }
  }

  async function removePhoto() {
    if (!editing) return;
    setPhotoBusy(true);
    try {
      setEditing(await api<Gear>(`/gears/${editing.id}/image`, { method: "DELETE" }));
      setMsg({ ok: true, text: "Foto alat dihapus" });
      await load();
    } catch (err) { setMsg({ ok: false, text: errMsg(err) }); }
    finally { setPhotoBusy(false); }
  }

  if (loading) return <p role="status">Memuat…</p>;
  if (!isStaff) return <p className="err">Halaman ini hanya untuk staf. <Link href="/" className="underline">Kembali</Link></p>;

  const numberInput = (value: number, set: (n: number) => void) => (e: React.ChangeEvent<HTMLInputElement>) => set(Number(e.target.value));

  return (
    <div className="space-y-8">
      <h1 className="text-3xl font-extrabold">Kelola SewaGear</h1>
      <AdminNav />
      {msg && <p className={msg.ok ? "ok" : "err"} role="status">{msg.text}</p>}

      {editing && (
        <form ref={editRef} onSubmit={saveEdit} className="card space-y-4 border-forest-600" aria-labelledby="edit-title">
          <h2 id="edit-title" className="text-xl font-bold">Edit alat: {editing.name}</h2>
          <div className="grid gap-4 md:grid-cols-2">
            <div><label className="label" htmlFor="e-name">Nama alat</label>
              <input id="e-name" className="input" autoFocus value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></div>
            <div><label className="label" htmlFor="e-cat">Kategori alat</label>
              <select id="e-cat" className="input" value={edit.category_id} onChange={(e) => setEdit({ ...edit, category_id: Number(e.target.value) })}>
                {cats.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select></div>
            <div><label className="label" htmlFor="e-price">Harga per hari (Rp)</label>
              <input id="e-price" type="number" min={0} step={1000} className="input" value={edit.daily_price} onChange={numberInput(edit.daily_price, (n) => setEdit({ ...edit, daily_price: n }))} /></div>
            <div><label className="label" htmlFor="e-stock">Stok</label>
              <input id="e-stock" type="number" min={0} className="input" value={edit.stock} onChange={numberInput(edit.stock, (n) => setEdit({ ...edit, stock: n }))} /></div>
          </div>
          <div><label className="label" htmlFor="e-desc">Deskripsi</label>
            <textarea id="e-desc" rows={3} className="input" value={edit.description} onChange={(e) => setEdit({ ...edit, description: e.target.value })} /></div>
          <div className="flex flex-wrap items-center gap-4" role="group" aria-label="Foto alat">
            <GearImage gear={editing} decorative className="h-28 w-40 rounded-xl" placeholderClass="text-4xl" />
            <div className="space-y-2">
              <p className="text-sm font-semibold">Foto alat</p>
              <div className="flex flex-wrap gap-2">
                <button type="button" className="btn-ghost" disabled={photoBusy} onClick={() => fileRef.current?.click()}>{hasGearImage(editing) ? "Ganti foto" : "Unggah foto"}</button>
                {hasGearImage(editing) && <button type="button" className="btn-ghost text-red-700" disabled={photoBusy} onClick={removePhoto}>Hapus foto</button>}
              </div>
              <p className="text-xs text-stone-600">JPG, PNG, atau WebP; otomatis diperkecil. Foto langsung tersimpan tanpa menekan “Simpan perubahan”.</p>
            </div>
            <input ref={fileRef} data-testid="gear-photo-input" type="file" accept="image/jpeg,image/png,image/webp" className="hidden" tabIndex={-1} aria-hidden="true" onChange={uploadPhoto} />
          </div>
          <div className="flex flex-wrap gap-2">
            <button className="btn-primary">Simpan perubahan</button>
            <button type="button" className="btn-ghost" onClick={() => setEditing(null)}>Batal</button>
          </div>
        </form>
      )}

      <section className="space-y-3" aria-labelledby="add-title">
        <h2 id="add-title" className="text-xl font-bold">Tambah alat</h2>
        <form className="card grid gap-3 md:grid-cols-6" onSubmit={(e) => {
          e.preventDefault();
          const parsed = gearSchema.safeParse(form);
          if (!parsed.success) return setMsg({ ok: false, text: parsed.error.issues[0].message });
          run(() => api("/gears", { method: "POST", json: parsed.data }), "Alat ditambahkan").then((ok) => ok && setForm(EMPTY));
        }}>
          <select className="input md:col-span-2" value={form.category_id} onChange={(e) => setForm({ ...form, category_id: Number(e.target.value) })} aria-label="Kategori">
            <option value={0}>Pilih kategori</option>{cats.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
          <input className="input md:col-span-2" placeholder="Nama alat" aria-label="Nama alat baru" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          <input className="input" type="number" min={0} placeholder="Harga/hari" aria-label="Harga per hari baru" value={form.daily_price} onChange={numberInput(form.daily_price, (n) => setForm({ ...form, daily_price: n }))} />
          <input className="input" type="number" min={0} placeholder="Stok" aria-label="Stok baru" value={form.stock} onChange={numberInput(form.stock, (n) => setForm({ ...form, stock: n }))} />
          <input className="input md:col-span-5" placeholder="Deskripsi" aria-label="Deskripsi baru" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
          <button className="btn-primary">Tambah alat</button>
        </form>
      </section>

      <section className="space-y-3" aria-labelledby="list-title">
        <div className="flex flex-wrap items-center gap-3">
          <h2 id="list-title" className="text-xl font-bold">Daftar alat</h2>
          <div role="group" aria-label="Filter status alat" className="flex flex-wrap gap-2">
            {TABS.map((t) => (
              <button key={t.key} type="button" aria-pressed={status === t.key} onClick={() => setStatus(t.key)}
                className={status === t.key ? "btn bg-forest-700 text-white" : "btn-ghost"}>{t.label}</button>
            ))}
          </div>
        </div>
        {!isAdmin && <p className="text-sm text-stone-600">Mengarsipkan dan memulihkan alat hanya dapat dilakukan admin.</p>}
        {!gears && <p role="status">Memuat…</p>}
        {gears?.length === 0 && <p className="text-stone-600">{status === "archived" ? "Tidak ada alat yang diarsipkan." : "Belum ada alat."}</p>}
        {gears && gears.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <caption className="sr-only">Daftar alat dan statusnya</caption>
              <thead className="text-stone-600">
                <tr><th scope="col" className="p-2">Foto</th><th scope="col">Nama</th><th scope="col">Kategori</th><th scope="col">Harga/hari</th><th scope="col">Stok</th><th scope="col">Status</th><th scope="col">Aksi</th></tr>
              </thead>
              <tbody>
                {gears.map((g) => (
                  <tr key={g.id} className={`border-t ${g.active ? "" : "bg-stone-100 text-stone-600"}`}>
                    <td className="p-2"><GearImage gear={g} decorative className="h-10 w-14 rounded-lg" placeholderClass="text-xl" /></td>
                    <td className="font-medium">{g.name}</td>
                    <td>{catName.get(g.category_id) ?? "—"}</td>
                    <td>{rupiah(g.daily_price)}</td>
                    <td>{g.stock}</td>
                    <td><span className={`rounded-full px-2 py-0.5 text-xs font-semibold ${g.active ? "bg-forest-100 text-forest-900" : "bg-stone-200 text-stone-700"}`}>{g.active ? "Aktif" : "Diarsipkan"}</span></td>
                    <td className="space-x-3 whitespace-nowrap">
                      {g.active && <button className="font-semibold text-forest-700 hover:underline" onClick={() => startEdit(g)}>Edit<span className="sr-only"> {g.name}</span></button>}
                      {isAdmin && g.active && (
                        <button className="text-red-700 hover:underline" onClick={() => run(() => api(`/gears/${g.id}`, { method: "DELETE" }), `“${g.name}” diarsipkan`)}>Arsipkan<span className="sr-only"> {g.name}</span></button>
                      )}
                      {isAdmin && !g.active && (
                        <button className="font-semibold text-forest-700 hover:underline" onClick={() => run(() => api(`/gears/${g.id}/restore`, { method: "POST" }), `“${g.name}” kembali tampil di katalog`)}>Pulihkan<span className="sr-only"> {g.name}</span></button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
