-- slot_at = the template slot a session was generated for. It stays fixed when the coach moves the class,
-- so the generator doesn't recreate the original slot (which would offer the same class twice).
ALTER TABLE class_sessions ADD COLUMN slot_at TIMESTAMPTZ;
UPDATE class_sessions SET slot_at = starts_at WHERE template_id IS NOT NULL;
DROP INDEX class_sessions_template_start_key;
CREATE UNIQUE INDEX class_sessions_template_slot_key ON class_sessions (template_id, slot_at) WHERE template_id IS NOT NULL;
