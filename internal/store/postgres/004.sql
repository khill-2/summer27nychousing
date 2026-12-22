ALTER TABLE candidates ADD COLUMN dismissed INTEGER NOT NULL DEFAULT 0;
CREATE INDEX pending_candidates ON candidates(dismissed, id);
