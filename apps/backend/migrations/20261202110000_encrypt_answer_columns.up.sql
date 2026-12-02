-- up: encrypt_answer_columns
--
-- answer_text (jawaban peserta) dan model_answer (kunci jawaban) disimpan
-- terenkripsi AES-256-GCM oleh aplikasi; kolomnya jadi BYTEA.
-- Pilihan (attempt_answer_choices), skor, dan feedback tetap plaintext
-- karena dipakai di query SQL (validasi, SUM, dsb.).
--
-- CATATAN: migrasi ini mengasumsikan belum ada data jawaban tersimpan
-- (skema baru). Jika sudah ada data plaintext, re-encrypt dulu di
-- aplikasi sebelum menjalankan migrasi ini.

ALTER TABLE attempt_answers
    ALTER COLUMN answer_text TYPE BYTEA USING answer_text::bytea;

ALTER TABLE questions
    ALTER COLUMN model_answer TYPE BYTEA USING model_answer::bytea;
