# Bahan Laporan `Tugas12_NIM.pdf`

Peta isi laporan (sesuai Ketentuan Pengumpulan) ke berkas bukti.
Konversi ke PDF dan penamaan `Tugas12_NIM.pdf` dikerjakan mahasiswa.

## Tabel pemetaan

| Bagian laporan | Isi | Sumber |
|---|---|---|
| Halaman 1 | Link repository | *(diisi mahasiswa)* |
| D.1 | Berita Acara 9 baris + bukti | [laporan/berita_acara.md](berita_acara.md), `evidence/` |
| C.1 | Keluaran T1–T7 (+ `-race`) | `evidence/T1_after.txt`, `T2_after.txt`, `T3_after.txt`, `T4_after.txt`, `T5_mutation.txt`, `T6_mutation.txt`, `vet_after.txt` |
| C.2 | Keluaran 6 pemeriksaan Swagger | `evidence/C2_2_path_count.txt`, `C2_3_swagger_via_docker.txt`, `C2_5_enroll_schema.txt` + **screenshot** (dikerjakan mahasiswa) |
| C.3 | Keluaran 7 pemeriksaan Docker | `evidence/C3_1_config.txt`, `C3_2_up_ps_health_user.txt`, `C3_6_full_flow.txt`, `C3_7_persistence.txt`, `C3_8_seed_notifications.txt` |
| D.2 | Kode test baru + bukti mutation | `tests/integration/swap_drop_api_test.go`, `evidence/D2_new_tests.txt`, `D2_swap_mutation.txt`, `D2_drop_mutation.txt`, `D2_mutation_revert.txt` |
| D.3 | Screenshot Swagger UI + jumlah path | *(screenshot oleh mahasiswa)*; jumlah path = 23 (dari `docs/swagger.json`, commit `eebc915`) |
| D.4 | Jawaban (ditulis ulang sendiri) | [laporan/analisis_draft.md](analisis_draft.md) |

## Catatan

- **`docs/` di repo ini = output Swagger** (`docs.go`, `swagger.json`,
  `swagger.yaml`), bukan folder dokumentasi. Repo **wajib** memuat
  `docs/` dan `tests/` (C.2 & D.2), **tanpa** `.env`, `.env.test`,
  `logs/`, `coverage.out` — sudah dicakup `.gitignore`.
- **`evidence/` gitignored.** File teks bukti tersimpan di mesin
  lokal; untuk laporan, tempelkan isinya ke PDF atau ubah
  `.gitignore` bila dosen meminta bukti ikut repo.
- **Screenshot yang belum ada** (dikerjakan mahasiswa secara manual):
  - C.2-3/4: Swagger UI berjudul "API KRS Praktikum Backend Lanjut",
    `GET /courses` tanpa Authorize = 401 dan dengan token = 200,
    `POST /courses/{id}/enroll` menampilkan skema `Course`.
  - C.2-5: jumlah path di `docs/swagger.json` = 23.
  - D.3: Swagger UI menampilkan seluruh tag setelah anotasi sisa
    endpoint.
- **Jumlah path.** C.2-2 (sebelum D.3) = 10 path B2-essential,
  bukan 11 — repo tidak memuat modul review
  (`/courses/{id}/reviews` tidak ada). Setelah D.3
  (`eebc915`), total 23 path. Lihat catatan di
  [laporan/berita_acara.md](berita_acara.md).
- **T3 coverage = 3 fungsi 100%.** `NormalizeTags` tidak ada di
  repo ini (tanpa modul review). Yang 100%: `WithinCreditLimit`,
  `CreditsAfterSwap`, `BuildMessage` (+ `BuildQuotaMessage`).
- **T4 = 6/6 PASS** setelah perbaikan #4 (`dsn == ""`), bukan
  "dilewati" lagi. Lihat `evidence/T4_after.txt`.
- **`vet_after.txt` kosong (0 byte)** — `go vet ./...` bersih,
  tidak ada output. Ini hasil yang diharapkan, bukan error.
