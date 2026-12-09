# SewaGear ⛺ — Aplikasi Sewa Alat Outdoor

SewaGear memudahkan pendaki dan pecinta alam menyewa tenda, carrier, kompor, sleeping bag, dan perlengkapan outdoor lain.
Pelanggan mencari alat, mengecek ketersediaan per tanggal, memesan, membayar (sandbox), dan memberi ulasan; petugas gudang
menyetujui pesanan serta mencatat serah-terima dan pengembalian; admin mengelola katalog dan pengguna.

**Reservasi & QRIS:** pelanggan memilih tanggal, jam ambil (08:00–17:00), dan catatan untuk petugas; alat langsung ditahan
sejak pengajuan. Setelah disetujui, pelanggan punya batas waktu bayar (default 24 jam) — lewat dari itu reservasi dibatalkan
otomatis dan stok dilepas. Pembayaran bisa lewat **QRIS** (kode QR dinamis dengan nominal pas) atau metode sandbox lainnya.

| | URL |
|---|---|
| **Frontend (live)** | _https://…vercel.app_ ← isi |
| **API (live)** | _https://….fly.dev_ — health: `/healthz` ← isi |
| **Repository** | _https://github.com/<org>/<repo>_ ← isi |

## Tim
| Nama | Peran | GitHub |
|---|---|---|
| _Nama 1_ | _mis. Backend / concept & syncs_ | @… |
| _Nama 2_ | _mis. Frontend & UX_ | @… |
| _Nama 3_ | _mis. Database, CI/CD, testing_ | @… |

## Teknologi
Go + chi · pgx + sqlc · goose · go-playground/validator · argon2id · PostgreSQL 17 · Next.js (App Router) + TypeScript + Tailwind + Zod · Playwright · Vitest · GitHub Actions · Docker · Fly.io / Vercel / Neon.

## Struktur repository
```
/backend    Go module
  cmd/api, cmd/seed
  internal/concepts/{user,session,category,gear,rental,payment,review}   1 concept = 1 package (+ query.sql, tests)
  internal/syncs      satu-satunya tempat concept digabung
  internal/api        handler HTTP tipis + middleware (auth, role, CSRF, rate limit, header)
  internal/{db,config,apperr,auth,testutil,integrations}
  migrations/         goose (dijalankan otomatis saat API start)
/frontend   Next.js app (presentation layer saja)
/docs       dokumen desain & teknis (lihat tautan di bawah)
/scripts    coverage gate, Lighthouse
/.github    CI/CD, Dependabot, PR template
```

## Menjalankan lokal

### Opsi A — semua dengan Docker (tanpa Go/Node/sqlc di komputer)
```bash
docker compose up --build                       # db + api (:8080) + web (:3000); sqlc generate & go mod tidy jalan di dalam build
docker compose --profile tools run --rm seed    # data demo
docker compose --profile tools run --rm test-api   # tes backend (butuh db yang hidup)
docker compose --profile tools run --rm test-web   # typecheck + tes unit frontend
```

### Opsi B — pengembangan
```bash
docker compose up -d db

# Backend
cd backend
cp .env.example .env && set -a && . ./.env && set +a
go mod tidy                 # pertama kali: membuat go.sum
sqlc generate               # membuat kode type-safe di internal/concepts/* (https://sqlc.dev)
go run ./cmd/seed           # migrasi + data demo
go run ./cmd/api            # http://localhost:8080/healthz

# Frontend (terminal lain)
cd frontend
cp .env.example .env.local
npm install                 # termasuk qrcode.react untuk menampilkan QR
npm run gen:api             # opsional: types dari docs/openapi.yaml
npm run dev                 # http://localhost:3000
```
Akun demo (password `Password123!`): `admin@sewagear.id`, `staff@sewagear.id`, `budi@sewagear.id` (customer).

### Mengganti role pengguna (manual)

Aplikasi tidak menyediakan fitur ganti role. Ubah langsung di database:

```bash
docker compose exec db psql -U sewagear -d sewagear
```

```sql
-- role yang valid: 'admin', 'staff', 'customer'
UPDATE users SET role = 'staff' WHERE email = 'budi@sewagear.id' RETURNING id, email, role;
```

Hasil `UPDATE 0` berarti email tidak ditemukan. Sisakan minimal satu admin. Pengguna cukup memuat ulang halaman.

## Environment variables
| Variabel | Di mana | Default | Keterangan |
|---|---|---|---|
| `DATABASE_URL` | backend | — (wajib) | koneksi PostgreSQL (Neon/Supabase di produksi) |
| `PORT` | backend | `8080` | |
| `FRONTEND_ORIGIN` | backend | `http://localhost:3000` | origin yang diizinkan CORS & pengecekan CSRF |
| `COOKIE_SECURE` | backend | `false` | **`true` di produksi** (juga mengaktifkan HSTS) |
| `COOKIE_SAMESITE` | backend | `lax` | `lax` \| `strict` \| `none` |
| `RESERVATION_PAYMENT_HOURS` | backend | `24` | batas bayar setelah reservasi disetujui; lewat dari itu dibatalkan otomatis |
| `QRIS_STATIC_PAYLOAD` | backend | kosong (sandbox) | string QRIS **statis** toko dari bank/penyedia pembayaran; kosong = QR sandbox yang ditolak aplikasi asli |
| `RATE_LIMIT_AUTH_PER_MIN` / `_WRITE_` / `_GENERAL_` | backend | `10` / `60` / `300` | batas per IP per menit |
| `TEST_DATABASE_URL` | backend (tes) | — | tes DB di-skip bila kosong |
| `API_URL` | frontend | `http://localhost:8080` | alamat API (dipakai server Next.js & rewrite `/api/*`) |

Tidak ada secret di repo: lihat `backend/.env.example` dan `frontend/.env.example`.

## Alur masuk
Aplikasi dibuka di halaman **login** (atau daftar). Setelah masuk/daftar, pengguna diarahkan ke katalog alat; halaman lain
yang dibuka tanpa sesi juga dialihkan ke login (`frontend/components/AuthGate.tsx`). Hak akses tetap dicek oleh API.

## Foto ulasan
Foto (maks. 3, JPG/PNG/WebP) hanya bisa dilampirkan **saat ulasan dikirim**. Setelah ulasan terkirim, tombol "Tambah foto" tidak
ada lagi, dan API menolak unggahan foto untuk ulasan yang lebih dari 5 menit (`409`). Penulis ulasan tetap bisa menghapus fotonya
sendiri, dan admin bisa menghapus foto apa pun.

## Foto alat
Setiap alat punya **satu foto**. Staff atau admin membukanya di **Kelola → Alat → Edit** lalu menekan **Unggah foto** / **Ganti foto**
(atau **Hapus foto**). Foto otomatis diperkecil di browser (maks. 512 KiB, JPG/PNG/WebP) dan langsung tersimpan tanpa menekan
"Simpan perubahan". Foto disimpan di PostgreSQL (tabel `gear_images`) dan tampil di katalog, detail alat, dan daftar kelola;
alat tanpa foto menampilkan ikon tenda. Endpoint: `GET/PUT/DELETE /api/v1/gears/{id}/image` (GET publik; PUT dan DELETE untuk staff/admin).

## Reservasi & pembayaran QRIS

**Alur:** pelanggan ajukan reservasi (tanggal + jam ambil + catatan) → stok ditahan → petugas setujui → pelanggan bayar sebelum
batas waktu → petugas serahkan alat (hanya jika sudah lunas) → kembali.

**QRIS:**
1. Minta *QRIS statis* toko ke bank/penyedia pembayaran Anda (string teks yang berawalan `000201…`, biasanya ada di balik gambar QR toko).
2. Isi `QRIS_STATIC_PAYLOAD` di environment backend. Untuk setiap reservasi, API mengubahnya menjadi QRIS **dinamis** (tag 01 = `12`,
   tag 54 = nominal, CRC16 dihitung ulang), sehingga nominal otomatis terisi di aplikasi e-wallet/m-banking pelanggan.
3. Pelanggan memilih **QRIS** di halaman reservasi → kode QR tampil → scan & bayar.
4. Petugas melihat dana masuk di rekening/dashboard QRIS toko lalu menekan **Konfirmasi pembayaran QRIS**. Sistem belum bisa
   mendeteksi pembayaran sendiri; itu butuh payment provider (mis. Midtrans/Xendit) dengan akun merchant dan webhook.
5. Tanpa `QRIS_STATIC_PAYLOAD`, QR yang tampil hanya contoh (sandbox) untuk pengembangan dan akan ditolak aplikasi pembayaran asli.

Catatan: reservasi yang sudah punya catatan pembayaran (mis. QRIS menunggu konfirmasi) tidak dibatalkan otomatis agar tidak
membatalkan pembayaran yang mungkin sudah masuk; petugas yang menyelesaikannya.

## Menjalankan tes
```bash
# Backend: unit (concept) + integration (syncs & HTTP) pada PostgreSQL asli
cd backend
export TEST_DATABASE_URL='postgres://sewagear:sewagear@localhost:5432/sewagear?sslmode=disable'
sqlc generate
go test -race -coverpkg=./... -coverprofile=cover.out ./...
../scripts/coverage.sh cover.out 'internal/(concepts|syncs)/' 60 "concepts+syncs"
../scripts/coverage.sh cover.out 'internal/api/' 70 "api handlers"
golangci-lint run ./... && go vet ./... && govulncheck ./...

# Frontend
cd frontend
npm run lint && npm run typecheck && npm test && npm audit --audit-level=high && npm run build
npm run e2e        # butuh API berjalan + data seed (Playwright)
```
CI (`.github/workflows/ci.yml`) menjalankan semuanya pada setiap pull request dan **gagal bila coverage di bawah ambang**.

### Ringkasan coverage terbaru
> Tempel hasil dari langkah *Coverage gates* di CI (ringkasan job `backend`) setiap kali ada perubahan besar.

| Kelompok paket | Coverage statement | Ambang (M3 → M6) |
|---|---|---|
| concepts + syncs | _isi_ % | 60 % → 80 % |
| API handlers | _isi_ % | — → 70 % |

## Deployment
Deploy otomatis dari branch `main` setelah CI hijau.
| Bagian | Platform | Cara |
|---|---|---|
| PostgreSQL | Neon / Supabase | salin connection string ke `DATABASE_URL` |
| Go API | Fly.io (`backend/Dockerfile`, `backend/fly.toml`) | job `deploy` di CI memakai secret `FLY_API_TOKEN`; `fly secrets set DATABASE_URL=… FRONTEND_ORIGIN=https://<frontend>`; health check `/healthz`; migrasi otomatis saat start |
| Next.js | Vercel (root `frontend`, Git integration pada `main`) | env `API_URL=https://<api>.fly.dev`; request `/api/*` di-proxy lewat rewrite sehingga cookie sesi tetap same-origin |

**Sebelum demo/pengukuran Lighthouse:** hangatkan layanan (free tier tidur) — `scripts/lighthouse.sh` melakukannya otomatis; atau set `min_machines_running = 1` sementara.

## Dokumen (`/docs`)
| Dokumen | Isi |
|---|---|
| [architecture.md](docs/architecture.md) | diagram arsitektur, aturan concept, tabel traceability sync → endpoint |
| [erd.md](docs/erd.md), [design/erd.svg](docs/design/erd.svg) | ERD final (Mermaid + gambar SVG) + kamus data (tabel → concept) |
| [design/](docs/design/README.md) | wireframe 15 layar (SVG, siap impor ke Figma) + pratinjau PNG |
| [openapi.yaml](docs/openapi.yaml) | kontrak API (37 endpoint) |
| [permissions.md](docs/permissions.md) | tabel role × aksi |
| [style-guide.md](docs/style-guide.md) | panduan desain visual (C6) |
| [security.md](docs/security.md) | kontrol keamanan & minimisasi data (C7) |
| [testing.md](docs/testing.md) | strategi tes, pemetaan fitur → tes, ambang coverage (C8) |
| [collaboration.md](docs/collaboration.md) | alur Git, branch protection, GitHub Projects (C10) |
| [lighthouse/](docs/lighthouse/README.md) | cara ukur + hasil & screenshot Lighthouse (C6) |
| [weekly.md](docs/weekly.md) | log keputusan mingguan & perubahan skema |
