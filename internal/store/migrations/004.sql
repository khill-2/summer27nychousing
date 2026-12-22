ALTER TABLE candidates ADD COLUMN added_by TEXT NOT NULL DEFAULT '';
ALTER TABLE candidates ADD COLUMN site TEXT;
ALTER TABLE candidates ADD COLUMN source_id TEXT;
CREATE UNIQUE INDEX candidate_identity ON candidates(site, source_id);
CREATE INDEX sources_by_listing ON listing_sources(listing_id);
