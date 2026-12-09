# Testing Strategy (C8)

| Level | Alat | Lokasi | Syarat |
|---|---|---|---|
| Unit (per concept) | `go test`, table-driven, PostgreSQL asli (skema terisolasi per tes) | `internal/concepts/*/actions_test.go` | ≥ 5 per concept; tiap aksi punya minimal satu kasus `requires_*` yang gagal; nama subtest = klausa (`Register/requires_unique_email`) |
| Integration | `httptest` + PostgreSQL asli | `internal/syncs/syncs_test.go`, `internal/api/integration_test.go` | ≥ 2 per fitur kunci, termasuk tes otorisasi (role salah → 403/401) |
| End-to-end | Playwright (Chromium) vs. frontend + API berjalan | `frontend/e2e/*.spec.ts` | ≥ 1 alur penuh per fitur kunci |
| Logika frontend | Vitest | `frontend/lib/*.test.ts` | hanya logika murni (harga, skema Zod) |

## Fitur kunci → tes
| Fitur | Unit | Integration | E2E |
|---|---|---|---|
| Autentikasi & sesi | `user`, `session` | `TestAuthEndpoints`, `TestAuthSyncs`, `TestChangeEmailSync`, `TestEndAll`, `TestProfileEmailAndPassword`, `TestAuthRateLimit`, `TestSessionCookieFlags` | `auth.spec.ts` |
| Katalog (cari/filter/paginasi, kelola) | `category`, `gear` | `TestCatalogEndpoints` | `catalog.spec.ts`, `admin.spec.ts` |
| Foto alat (1 per alat, unggah/ganti/hapus oleh staff & admin) | `gear` | `TestGearImage` (concept dan API) | `admin.spec.ts` |
| Penyewaan | `rental` | `TestPlaceRental`, `TestRentalLifecycle`, `TestRentalAuthorization`, `TestRentalVisibility` | `rental.spec.ts` |
| Pembayaran | `payment` | `TestPayAndPickup`, `TestPaymentRefundOnCancel`, `TestCancelRental` | `rental.spec.ts` |
| Reservasi (jam ambil, catatan, batas bayar) | `rental` | `TestCreateReservation`, `TestPaymentWindow`, `TestPlaceReservation`, `TestExpireUnpaidReservations`, `TestReservationAndQRIS` | `rental.spec.ts` |
| Pembayaran QRIS | `payment` + `integrations/qris` | `TestRecordQRIS`, `TestQRISPayment`, `qris_test.go`, `TestReservationAndQRIS` | `rental.spec.ts` |
| Ulasan | `review` | `TestReviewSyncs`, `TestReviewEndpoints` | `rental.spec.ts` |
| Foto ulasan | `review` | `TestImages`, `TestReviewImageSyncs`, `TestReviewImageWindow`, `TestReviewImages` | `rental.spec.ts`, `lib/reviewPhoto.test.ts` (unit) |
| Keamanan | — | `TestCSRFOriginCheck`, `TestSecurityHeadersAndBodyLimit` | — |

## Menjalankan
```bash
docker compose up -d db
cd backend && export TEST_DATABASE_URL='postgres://sewagear:sewagear@localhost:5432/sewagear?sslmode=disable'
go test -race -coverpkg=./... -coverprofile=cover.out ./...
../scripts/coverage.sh cover.out 'internal/(concepts|syncs)/' 60 "concepts+syncs"
../scripts/coverage.sh cover.out 'internal/api/' 70 "api handlers"
go tool cover -html=cover.out        # laporan HTML
```
Tanpa `TEST_DATABASE_URL`, tes database di-*skip* (bukan gagal) — CI selalu mengisinya sehingga tidak ada yang terlewat.

## Ambang coverage
M3: concept+syncs ≥ 60 %. M6: concept+syncs ≥ 80 %, API handlers ≥ 70 %. Ubah `COVERAGE_MIN_*` di `.github/workflows/ci.yml` saat naik milestone; CI gagal jika turun di bawah ambang.
