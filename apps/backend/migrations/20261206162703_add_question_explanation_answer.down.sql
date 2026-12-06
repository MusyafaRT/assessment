-- down: add_question_explanation_answer

ALTER TABLE questions
    DROP COLUMN IF EXISTS explanation_answer;
