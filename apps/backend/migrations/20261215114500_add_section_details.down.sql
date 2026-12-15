ALTER TABLE assessment_sections
  DROP COLUMN IF EXISTS topic,
  DROP COLUMN IF EXISTS points_per_question,
  DROP COLUMN IF EXISTS target_questions,
  DROP COLUMN IF EXISTS weight;
