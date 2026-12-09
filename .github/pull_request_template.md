## Ringkasan
<!-- Apa yang berubah dan kenapa? Tautkan kartu GitHub Projects: Closes #123 -->

## Checklist
- [ ] Branch fitur → PR ke `main`, minimal 1 reviewer anggota lain
- [ ] Tes baru/diperbarui (unit / integration / e2e)
- [ ] `golangci-lint`, `go vet`, `go test -race`, lint & type check frontend hijau
- [ ] Tidak ada secret di diff; `.env.example` diperbarui bila ada env baru
- [ ] Dokumen di `/docs` diperbarui (OpenAPI / ERD / permission / weekly.md)
