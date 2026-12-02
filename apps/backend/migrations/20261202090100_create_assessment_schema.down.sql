-- down: create_assessment_schema

DROP TABLE IF EXISTS attempt_answer_choices;
DROP TABLE IF EXISTS attempt_answers;
DROP TABLE IF EXISTS attempts;
DROP TABLE IF EXISTS question_choices;
DROP TABLE IF EXISTS questions;
DROP TABLE IF EXISTS assessment_sections;
DROP TABLE IF EXISTS assessments;
DROP TABLE IF EXISTS courses;

DROP TYPE IF EXISTS attempt_status;
DROP TYPE IF EXISTS question_type;
DROP TYPE IF EXISTS assessment_status;
