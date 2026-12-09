# SewaGear Style Guide

Tema: **alam & petualangan** — hijau hutan yang tenang dengan aksen oranye-amber hangat. Semua nilai ada di `frontend/app/globals.css` (`@theme` + kelas komponen).

## Warna
| Token | Nilai | Dipakai untuk | Kontras |
|---|---|---|---|
| `forest-900` | `#14351f` | navbar, hover tombol utama | putih 13:1 |
| `forest-700` | `#25613a` | tombol utama, harga, link | putih 7.6:1 |
| `forest-600` | `#2f7a47` | label kategori, fokus | putih 5.3:1 |
| `forest-50/100` | `#f0f7f1` / `#dcecde` | latar kartu, notifikasi sukses | teks `forest-900` > 10:1 |
| `ember` | `#b45309` | tombol aksen "Daftar", "Cari" | putih 5.0:1 |
| `stone-900 / 600` | Tailwind | teks utama / teks sekunder (min. `stone-600`, 7:1) | di atas `stone-50` |
| `red-600/700` | Tailwind | error, tombol destruktif | putih ≥ 4.8:1 |

Aturan: teks sekunder tidak boleh lebih muda dari `stone-600`; warna tidak menjadi satu-satunya penanda (status selalu ada label teks).

## Tipografi
Font sistem (`system-ui`, Tailwind default sans) → tanpa font eksternal agar cepat (skor performa).
| Peran | Kelas | Ukuran |
|---|---|---|
| H1 halaman | `text-3xl font-extrabold` (hero `md:text-5xl`) | 30 / 48 px |
| H2 seksi | `text-xl font-bold` | 20 px |
| Judul kartu | `text-lg font-bold` | 18 px |
| Isi | default | 16 px |
| Catatan | `text-sm` / `text-xs` | 14 / 12 px |

## Spasi & layout
Skala 4 px Tailwind. Konten `max-w-6xl`, padding `px-4`. Jarak antar-seksi `space-y-8`, antar-kartu `gap-5`. Grid katalog 1 → 2 (`sm`) → 3 (`lg`) kolom; form dan tabel mengikuti lebar kartu, tabel lebar dibungkus `overflow-x-auto`.

## Komponen
| Komponen | Kelas / file | Catatan |
|---|---|---|
| Tombol utama / ghost / bahaya | `.btn-primary` `.btn-ghost` `.btn-danger` | `disabled` = 50% opasitas + kursor terlarang |
| Input | `.input` + `<label class="label">` | setiap input punya label (atau `sr-only`) |
| Kartu | `.card` | radius 16 px, border `stone-200`, bayangan halus |
| Pesan | `.ok` / `.err` | `role="status"` / `role="alert"` |
| Badge status | `components/StatusBadge.tsx` | warna + teks Indonesia |
| Navigasi | `Navbar`, `AdminNav`, `Pagination` | `<nav aria-label=…>`, `aria-current` |
| Skip link | `.skip-link` | muncul saat Tab pertama |

## Aksesibilitas
HTML semantik (`header/nav/main/footer`, satu `h1` per halaman), `lang="id"`, fokus terlihat (`:focus-visible` outline 3 px), semua fitur dapat dioperasikan dengan keyboard, tabel memakai `caption`/`scope`.

## State data
Setiap tampilan data punya tiga state: **memuat** (`role="status"`), **kosong** (teks penjelas), **error** (`role="alert"` dengan pesan dari API). Sesi habis (401) → diarahkan ke `/login?expired=1`.
