-- up: add_question_explanation_answer
--
-- Pembahasan jawaban benar untuk semua tipe soal. Disimpan terenkripsi
-- AES-256-GCM (BYTEA) seperti model_answer dan hanya dikirim ke peserta
-- setelah attempt selesai (reveal).

ALTER TABLE questions
    ADD COLUMN explanation_answer BYTEA;
