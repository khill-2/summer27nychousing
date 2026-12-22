CREATE TABLE listings (
 id BIGSERIAL PRIMARY KEY,
 neighborhood TEXT NOT NULL,
 beds BIGINT NOT NULL CHECK (beds >= 0),
 start TEXT NOT NULL,
 "end" TEXT NOT NULL CHECK ("end" > start),
 note TEXT NOT NULL,
 added BIGINT NOT NULL DEFAULT (extract(epoch from now())::bigint),
 added_by TEXT NOT NULL,
 revision BIGINT NOT NULL DEFAULT 0
);
CREATE TABLE listing_sources (
 listing_id BIGINT NOT NULL REFERENCES listings,
 site TEXT NOT NULL,
 site_listing_id TEXT NOT NULL,
 url TEXT NOT NULL,
 UNIQUE(site, site_listing_id)
);
CREATE TABLE price_history (
 id BIGSERIAL PRIMARY KEY,
 listing_id BIGINT NOT NULL REFERENCES listings,
 recorded BIGINT NOT NULL DEFAULT (extract(epoch from now())::bigint),
 rent BIGINT NOT NULL CHECK (rent > 0),
 fees BIGINT NOT NULL CHECK (fees >= 0),
 cleaning BIGINT NOT NULL CHECK (cleaning >= 0),
 utilities BIGINT NOT NULL CHECK (utilities >= 0)
);
CREATE INDEX prices_by_listing ON price_history(listing_id, id);
CREATE TABLE user_actions (
 id BIGSERIAL PRIMARY KEY,
 listing_id BIGINT NOT NULL REFERENCES listings,
 actor TEXT NOT NULL,
 recorded BIGINT NOT NULL DEFAULT (extract(epoch from now())::bigint),
 action TEXT NOT NULL CHECK(action IN ('Shortlist','Contacted','Pass','Gone','Undo')),
 reverses BIGINT UNIQUE REFERENCES user_actions,
 CHECK ((action = 'Undo') = (reverses IS NOT NULL))
);
CREATE INDEX actions_by_listing ON user_actions(listing_id, id);
CREATE VIEW current_actions AS
 SELECT a.* FROM user_actions a WHERE a.reverses IS NULL
 AND NOT EXISTS (SELECT 1 FROM user_actions u WHERE u.reverses = a.id);
CREATE TABLE candidates (id BIGSERIAL PRIMARY KEY, payload TEXT NOT NULL, received BIGINT NOT NULL DEFAULT (extract(epoch from now())::bigint));
CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
ALTER TABLE listings ADD COLUMN address TEXT NOT NULL DEFAULT '';
ALTER TABLE listings ADD COLUMN lat DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE listings ADD COLUMN lng DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE listings ADD COLUMN edited_by TEXT NOT NULL DEFAULT '';
ALTER TABLE listings ADD COLUMN edited BIGINT;
ALTER TABLE price_history ADD COLUMN actor TEXT;
ALTER TABLE candidates ADD COLUMN added_by TEXT NOT NULL DEFAULT '';
ALTER TABLE candidates ADD COLUMN site TEXT;
ALTER TABLE candidates ADD COLUMN source_id TEXT;
CREATE UNIQUE INDEX candidate_identity ON candidates(site, source_id);
CREATE INDEX sources_by_listing ON listing_sources(listing_id);
