# Desain SewaGear: ERD & Wireframe

| File | Isi |
|---|---|
| `erd.drawio` | ERD yang bisa diedit di draw.io (diagrams.net): 11 tabel dengan kolom, tipe, PK/FK/UK, dan notasi kaki-gagak (crow's foot) antar tabel |
| `erd.svg` / `preview/erd.png` | ERD 11 tabel (warna = concept pemilik tabel), kardinalitas, constraint, kolom reservasi (`pickup_time`, `notes`, `status_changed_at`) QRIS (`qris_payload`), foto ulasan (`review_images`), dan foto alat (`gear_images`) |
| `wireframes-board.svg` | Semua 17 layar dalam satu kanvas (impor sekali) |
| `wireframes/*.svg` | Satu file per layar (01–17) |
| `preview/*.png` | Pratinjau PNG (dibuat dengan rasterizer sederhana, tampilan asli di Figma lebih tajam) |
| `generate_design.py` | Generator ERD SVG + wireframe. Ubah isi layar lalu jalankan `python3 generate_design.py` |
| `generate_drawio.py` | Generator `erd.drawio` (memakai definisi tabel yang sama dengan `generate_design.py`): `python3 generate_drawio.py` |

## Layar
01 Katalog · 02 Detail alat (ulasan dengan foto) · 03 Keranjang & reservasi (tanggal, jam ambil, catatan) · 04 Daftar sewa (kode SG-xxxxxx) · 05 Detail reservasi (batas bayar, aksi per role) · 06 Login (tanpa bilah atas, logo di atas form) · 07 Register · 08 Profil (foto, nama, email, password) · 09 Kelola alat (edit, arsip, pulihkan) · 10 Kelola kategori · 11 Daftar pengguna · 12 Menu avatar · 13 State data (memuat, kosong, error, 401) · 14–15 Mobile (390 px) · 16 Pembayaran QRIS (QR dinamis, tampilan pelanggan & staff) · 17 Alur masuk (login dulu → katalog)

## Impor ke Figma
1. Buka file Figma baru, lalu **drag & drop** `wireframes-board.svg` (atau `erd.svg`) ke kanvas. Semua elemen masuk sebagai vektor dan teks yang bisa diedit.
2. Setiap layar sudah berupa grup bernama (`01-home-katalog`, dst). Pilih grup lalu tekan **Ctrl/Cmd + Alt + G** (*Frame selection*) agar menjadi Frame.
3. Teks memakai font **Inter**. Pasang Inter atau biarkan Figma mengganti font. Simbol seperti ★ ✓ ▾ memakai font cadangan.
4. Untuk membuat prototipe, hubungkan antar-frame (Prototype → drag dari tombol ke frame tujuan). Alur utama: 06 → 01 → 02 → 03 → 05 → 16 → 04 (lihat 17).

## Membuka ERD di draw.io
Buka https://app.diagrams.net → **File → Open from → Device** → pilih `erd.drawio` (atau drag & drop). Setiap tabel adalah satu kontainer; baris kolom dan garis relasi bisa digeser dan diedit.

## Catatan
Wireframe berfidelitas rendah: kotak abu-abu = gambar, kotak kuning = catatan perilaku. Warna hijau mengikuti `docs/style-guide.md`.
