-- down: encrypt_answer_columns
--
-- Best-effort: ciphertext kemungkinan bukan UTF-8 valid, jadi down hanya
-- cocok untuk lingkungan uji tanpa data.

ALTER TABLE attempt_answers
    ALTER COLUMN answer_text TYPE TEXT USING convert_from(answer_text, 'UTF8');

ALTER TABLE questions
    ALTER COLUMN model_answer TYPE TEXT USING convert_from(model_answer, 'UTF8');
