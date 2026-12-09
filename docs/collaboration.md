# Collaboration & Version Control (C10)

## Alur kerja
1. Ambil task dari GitHub Projects (kolom *Todo → In progress → In review → Done*); setiap kartu **di-assign ke satu anggota**.
2. Buat branch `feat/<task>`, `fix/<task>`, atau `docs/<task>` dari `main`.
3. Commit kecil dengan pesan jelas (`feat(rental): add pickup requires payment`).
4. Buka Pull Request memakai template; minimal **1 reviewer anggota lain** harus approve.
5. CI harus hijau (lint, vet, test -race, coverage gate, audit, build, Playwright) → *Squash and merge*.
6. Merge ke `main` otomatis memicu deploy (lihat README → Deployment).

## Pengaturan branch protection (Settings → Branches → `main`)
- ✅ Require a pull request before merging — *Required approvals: 1*, dismiss stale approvals
- ✅ Require status checks to pass: `backend`, `frontend`, `e2e`
- ✅ Require branches to be up to date; ✅ Do not allow bypassing the above settings
- ✅ Block force pushes; ✅ Automatically delete head branches

## GitHub Projects
Board: `https://github.com/<org>/<repo>/projects/1` *(isi URL)*. Field wajib: Assignee, Status, Milestone (M1–M6).

## Kontribusi individu
Setiap anggota harus punya commit dan PR yang di-merge secara rutin. Riwayat commit + PR dipakai untuk menilai kontribusi; hindari satu orang mengerjakan semuanya lalu "mengatasnamakan".
