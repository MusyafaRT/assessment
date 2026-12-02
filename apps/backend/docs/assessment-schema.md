# Skema Database: Quiz, Assessment, dan Learning

Migrasi: `20261202090000_add_users_role`, `20261202090100_create_assessment_schema`.

## Diagram relasi

```
users ─┬─< courses ────< assessments (course_id, opsional)
       │                     │
       │                     └─< assessment_sections ─< questions ─< question_choices
       │                                                             │
       └─< attempts (assessment_id → versi tertentu)                 │
                │                                                    │
                └─< attempt_answers ──< attempt_answer_choices ──────┘
```

## Versioning assessment

Setiap **versi** assessment adalah satu baris di tabel `assessments`:

- `lineage_id` — id logika ujian, sama untuk semua versinya. Versi 1 dibuat
  dengan `lineage_id` baru; saat ujian yang sudah published diedit, sistem
  membuat baris baru dengan `lineage_id` yang sama dan `version + 1`,
  status `draft`.
- `id` — id baris (versi). **Attempt menunjuk `id` ini**, bukan `lineage_id`,
  sehingga riwayat nilai tidak pernah berubah ketika soal diedit.
- `UNIQUE (lineage_id, version)` menjaga nomor versi unik per lineage.
- Index parsial `(lineage_id, version DESC) WHERE status = 'published'`
  mempercepat pencarian "versi published terbaru" saat peserta memulai attempt.

## Keputusan atas pertanyaan terbuka (brief bagian 7)

| No  | Keputusan                                                                                                                                                        | Alasan                                                                                               |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| 1   | `assessment_sections.time_limit_minutes` **dipertahankan** (nullable). Jika nanti tidak jadi dipakai, drop kolomnya saja — tidak ada yang bergantung.            | Aman terhadap perubahan arah.                                                                        |
| 2   | Assessment **boleh mandiri**: `course_id` NULLable, FK ke tabel `courses` minimal.                                                                               | Sesuai brief bagian 3.                                                                               |
| 3   | Penilaian pilihan ganda: **all-or-nothing** (single & multiple). Semua pilihan benar dan tidak ada yang salah → `points_earned = points_possible`; selain itu 0. | Deterministik, mudah dijelaskan ke peserta; partial credit bisa ditambah nanti tanpa mengubah skema. |
| 4   | `passing_score` dalam **persen** `NUMERIC(5,2)` (0–100). `passed := total_score / max_score * 100 >= passing_score`.                                             | Tidak bergantung pada total poin ujian.                                                              |
| 5   | Soal **tidak diacak**. Urutan stabil lewat `questions.position` dan `question_choices.position`. Jika nanti perlu acak, tambah tabel urutan per attempt.         | Sesuai scope (bagian 2).                                                                             |
| 6   | Tidak ada bank soal bersama. `created_by` ada di `courses` dan `assessments`; soal mengikuti assessment.                                                         | Permission detail di luar scope.                                                                     |

## Penegakan aturan bisnis: DB vs aplikasi

### Dijaga di database

| Aturan                                           | Mekanisme                                                                            |
| ------------------------------------------------ | ------------------------------------------------------------------------------------ |
| 3. Nomor attempt berurutan per peserta per versi | `UNIQUE (assessment_id, user_id, attempt_number)` di `attempts`                      |
| Satu attempt berjalan per peserta per versi      | unique index parsial `uq_attempts_open` (`WHERE status = 'in_progress'`)             |
| 4. `deadline_at` masuk akal                      | `CHECK (deadline_at > started_at)`                                                   |
| 7. Snapshot poin                                 | `attempt_answers.points_possible` + `attempts.max_score` (diisi saat attempt dibuat) |
| Skor tidak melebihi poin soal                    | `CHECK (points_earned BETWEEN 0 AND points_possible)`                                |
| Attempt graded wajib punya skor                  | `ck_attempts_graded_scores`                                                          |
| `published_at` konsisten dengan status           | `ck_assessments_published_at`                                                        |
| `model_answer` hanya untuk isian/esai            | `ck_questions_model_answer_type`                                                     |
| Versi unik per lineage                           | `uq_assessments_lineage_version`                                                     |
| Satu jawaban per soal per attempt                | `UNIQUE (attempt_id, question_id)`                                                   |
| Satu pilihan terpilih sekali per jawaban         | PK komposit `attempt_answer_choices`                                                 |

### Dijaga di aplikasi (tidak bisa dinyatakan sebagai constraint lintas tabel)

1. **Attempt hanya untuk assessment `published`** — cek status versi sebelum
   INSERT attempt; kunci yang dipakai peserta adalah versi published terbaru
   dari `lineage_id`.
2. **Assessment published tidak boleh diubah** — handler/repository menolak
   UPDATE pada baris berstatus `published`; edit = insert versi `draft` baru.
3. **Submit hanya sebelum `deadline_at`** — server membandingkan `now()`
   (server) dengan `deadline_at`; lewat → set `status = 'expired'`,
   `expired_at = now()`. `submitted_at`/`expired_at` diisi server, bukan klien.
4. **Kunci jawaban tidak dikirim sebelum attempt selesai** — query untuk
   peserta **tidak boleh** mem-select `question_choices.is_correct` dan
   `questions.model_answer` selama `status` attempt masih `in_progress` /
   `submitted` (belum `graded` untuk soal manual). Paling aman: dua query
   berbeda — versi peserta dan versi penilai.
5. **Pilihan hanya untuk `single_choice`/`multiple_choice`** — validasi di
   service sebelum insert `question_choices`; `single_choice` wajib tepat
   satu `is_correct = true`.
6. **Penilaian otomatis (all-or-nothing)** — saat submit:
   set `is_correct = true` dan `points_earned = points_possible` hanya jika
   himpunan `attempt_answer_choices` peserta **identik** dengan himpunan
   `question_choices` yang `is_correct = true`; selain itu 0. Soal
   `short_answer`/`essay` dibiarkan NULL sampai dinilai manual; setelah semua
   dinilai, attempt → `graded`, hitung `total_score`, lalu `passed`.

## Endpoint API (implementasi)

Aturan "dijaga di aplikasi" di atas sudah diimplementasikan:

| Rute | Akses | Fungsi |
|---|---|---|
| `POST/GET /api/courses`, `GET/PATCH/DELETE /api/courses/:id` | instructor/admin | CRUD course |
| `POST/GET /api/assessments`, `GET/PATCH/DELETE /api/assessments/:id` | instructor/admin | CRUD assessment (edit/hapus hanya draft) |
| `POST /api/assessments/:id/publish` | instructor/admin | Validasi pohon soal + kunci versi |
| `POST /api/assessments/:id/new-version` | instructor/admin | Salin ke versi draft berikutnya |
| `POST/GET /api/assessments/:id/sections`, `GET/PATCH/DELETE /api/sections/:id` | instructor/admin | CRUD section |
| `POST/GET /api/sections/:id/questions`, `GET/PATCH/DELETE /api/questions/:id` | instructor/admin | CRUD soal |
| `POST/GET /api/questions/:id/choices`, `GET/PATCH/DELETE /api/choices/:id` | instructor/admin | CRUD pilihan |
| `POST /api/assessments/:id/attempts` | semua yang login | Mulai attempt (hanya versi published) |
| `GET /api/attempts`, `GET /api/attempts/:id` | peserta | Daftar/detail attempt milik sendiri (tanpa kunci sebelum selesai) |
| `PUT /api/attempts/:id/answers` | peserta | Simpan satu jawaban (choice_ids atau answer_text) |
| `POST /api/attempts/:id/submit` | peserta | Submit; lewat deadline → expired |
| `GET /api/assessments/:id/attempts`, `GET /api/attempts/:id/full` | instructor/admin | Daftar/detail lengkap dengan kunci |
| `POST /api/attempts/:id/answers/:answerId/grade` | instructor/admin | Nilai manual; otomatis graded saat lengkap |

Default deadline 24 jam jika assessment tanpa `time_limit_minutes`.

## Enkripsi jawaban (at-rest)

`attempt_answers.answer_text` (jawaban peserta) dan `questions.model_answer`
(kunci jawaban) disimpan **terenkripsi AES-256-GCM** di level aplikasi
(kolom `BYTEA`). Migrasi: `20261202110000_encrypt_answer_columns`.

- **Yang dienkripsi:** teks jawaban dan kunci jawaban — data paling sensitif
  saat database/backup bocor.
- **Yang tidak:** `attempt_answer_choices` (ID pilihan — dipakai validasi
  SQL dan penilaian set), `points*`/`total_score` (dipakai `SUM`), `feedback`,
  dan kolom operasional lain. `feedback` sengaja plaintext agar mudah
  ditinjau penilai; naikkan ke skema terenkripsi jika dianggap sensitif.
- **Kunci:** env `BE_ENCRYPTION_KEY` (hex 64 karakter = 32 byte). Wajib di
  production (server menolak start tanpa itu); tanpa env di environment
  lain dipakai kunci dev yang TIDAK aman ( ada peringatan di log).
- **Format ciphertext:** `versi-kunci(1) || nonce(12) || ciphertext+tag(16)`.
  Prefix versi memungkinkan rotasi kunci: tambahkan versi baru di
  `internal/crypto`, lalu jalankan skrip re-encrypt baris lama.
- **Batasan:** enkripsi app-level melindungi dari kebocoran DB/backup dan
  DBA yang iseng — BUKAN dari server aplikasi sendiri (dia memegang kunci),
  dan bukan pengganti kontrol akses API (aturan 6 tetap berlaku).
- Implementasi: `internal/crypto` (Cipher AES-GCM), dipakai di
  `QuestionRepository` (model_answer) dan `AttemptRepository` (answer_text).
  Gagal decrypt (kunci salah/data korup) menghasilkan error keras, bukan
  dikembalikan sebagai plaintext.

## Catatan kolom

- `attempts.max_score` — total `points_possible` semua soal pada versi saat
  attempt dibuat (di-snapshot, bukan dihitung ulang).
- `attempt_answers.answer_text` — untuk `short_answer`/`essay`; pilihan ganda
  memakai tabel `attempt_answer_choices`.
- `users.role` — enum `student | instructor | admin`, default `student`.
  Permission detail sengaja belum dibuat (brief bagian 2).
- `ON DELETE CASCADE` hanya pada relasi komposisi draf (assessment → section →
  question → choice, attempt → answer). `attempts` **tidak** cascade ke
  `assessments` supaya riwayat nilai tidak terhapus diam-diam; penghapusan
  ujian harus explicit dan ditolak app jika sudah ada attempt.
