-- Drop tables in reverse order (respecting foreign keys)
DROP TABLE IF EXISTS workflow.transition_log;
DROP TABLE IF EXISTS workflow.marking;
DROP TABLE IF EXISTS workflow.guard;
DROP TABLE IF EXISTS workflow.transition;
DROP TABLE IF EXISTS workflow.place;
DROP TABLE IF EXISTS workflow.definition;

-- Drop schema
DROP SCHEMA IF EXISTS workflow CASCADE;
