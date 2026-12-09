# Security & Privacy

## Kontrol keamanan (C7)
| Ancaman | Kontrol | Bukti |
|---|---|---|
| Rahasia bocor | Semua secret lewat env; `.env.example` di `/backend` dan `/frontend`; `.env*` di `.gitignore`; token deploy hanya di GitHub Secrets | `backend/.env.example`, `frontend/.env.example` |
| SQL injection | Hanya query sqlc/parameterized; tidak ada string concatenation SQL | `internal/concepts/*/query.sql` |
| XSS | React meng-escape output; tidak ada `dangerouslySetInnerHTML`; CSP `default-src 'none'` di API, `frame-ancestors/object-src` di Next.js | `grep -r dangerouslySetInnerHTML frontend` → kosong |
| CSRF | Cookie `SameSite=Lax` + `HttpOnly` + `Secure` **dan** pengecekan `Origin`/`Sec-Fetch-Site` pada semua request mutasi | `middleware.go: originCheck`, tes `TestCSRFOriginCheck` |
| Broken access control | Role dicek di Go per endpoint (`requireRole`), kepemilikan dicek di syncs; tabel di `permissions.md` | tes `TestRentalAuthorization`, `TestCatalogEndpoints` |
| Brute force / abuse | Rate limit per IP: auth 10/mnt, tulis 60/mnt, umum 300/mnt (env-configurable) → 429 | `TestAuthRateLimit` |
| Credential theft | argon2id + salt; pesan login seragam; token sesi disimpan sebagai hash SHA-256 | `user/password.go`, `TestTokenIsHashedAtRest` |
| DoS ringan | `ReadHeaderTimeout 5s`, `ReadTimeout 15s`, `WriteTimeout 30s`, body maks 1 MiB | `cmd/api/main.go`, `TestSecurityHeadersAndBodyLimit` |
| Header | `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, `HSTS` (saat `COOKIE_SECURE=true`) | `securityHeaders` |
| Pembajakan akun lewat profil | Ganti email/password wajib memasukkan password saat ini; ganti password mengeluarkan semua perangkat lain; endpoint dibatasi rate limit auth | `TestProfileEmailAndPassword` |
| Unggahan berbahaya | Tipe file ditentukan dari isi (JPEG/PNG/WebP saja, SVG ditolak), maks 512 KiB, disajikan dengan `nosniff` dan hanya ke pemiliknya | `TestProfileAvatar` |
| Dependensi rentan | `govulncheck` + `npm audit --audit-level=high` di CI, Dependabot mingguan | `.github/workflows/ci.yml`, `.github/dependabot.yml` |

Catatan rate limit: limiter berada di memori per instance dan memakai IP dari `X-Forwarded-For` (chi `RealIP`) — aman selama API hanya dapat diakses lewat proxy platform (Fly/Vercel).

## Minimisasi data (selaras Part A)
SewaGear hanya menyimpan: **nama**, **email**, **hash password**, **foto profil opsional** (diunggah pengguna sendiri, dikecilkan ke 256×256, hanya dapat dilihat pemiliknya), dan riwayat sewa/pembayaran/ulasan yang dibuat pengguna sendiri. Tidak ada nomor telepon, alamat, KTP, lokasi, atau pelacak pihak ketiga; tidak ada integrasi eksternal yang menerima data pribadi. Pembayaran adalah catatan sandbox, bukan data kartu. Ulasan hanya menampilkan nama tampilan. *(Sesuaikan kalimat ini dengan nilai-nilai di analisis Part A timmu.)*
