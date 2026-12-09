# Lighthouse (C6)

Target: **Accessibility ≥ 90** dan **Performance ≥ 80** pada beranda dan halaman utama tiap fitur kunci.

## Cara mengukur
1. *Hangatkan* layanan free-tier (frontend, API, database) — `scripts/lighthouse.sh` melakukan 3× request pemanasan.
2. `scripts/lighthouse.sh https://<url-frontend-live>`
3. Simpan screenshot laporan HTML ke folder ini dan isi tabel.

| Halaman | Accessibility | Performance | Screenshot |
|---|---|---|---|
| Beranda `/` | _isi_ | _isi_ | `home.png` |
| Detail alat `/gears/1` | _isi_ | _isi_ | `gear.png` |
| Keranjang `/cart` | _isi_ | _isi_ | `cart.png` |
| Daftar sewa `/rentals` | _isi_ | _isi_ | `rentals.png` |
| Kelola `/admin` | _isi_ | _isi_ | `admin.png` |

> Skor di atas **harus diisi dari pengukuran nyata** pada deployment publik; file ini sengaja belum berisi angka.
