CREATE SCHEMA workflow;
CREATE TYPE mood AS ENUM ('wait', 'Wait', 'w"ait', 'back\slash', '', 'can''t');
CREATE TYPE workflow.mood AS ENUM ('queued', 'done');
CREATE TYPE chosen_mood AS main.mood;
CREATE TYPE workflow.job_count AS INTEGER;
CREATE TYPE job_count AS workflow.job_count;
CREATE TYPE job_counts AS job_count[3];
CREATE TYPE score AS DECIMAL(9, 2);
CREATE TYPE preferences AS STRUCT(count job_count, label VARCHAR);
CREATE TYPE dynamic_mood AS ENUM (SELECT 'busy');

CREATE TABLE jobs (
  id job_count PRIMARY KEY,
  state chosen_mood NOT NULL,
  previous mood,
  workflow_state workflow.mood NOT NULL,
  numbers job_counts,
  states mood[],
  grade score,
  prefs preferences,
  dynamic_state dynamic_mood
);
