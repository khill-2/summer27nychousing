CREATE TABLE listings (
 id INTEGER PRIMARY KEY,
 neighborhood TEXT NOT NULL,
 beds INTEGER NOT NULL CHECK (beds >= 0),
 start TEXT NOT NULL,
 end TEXT NOT NULL CHECK (end > start),
 note TEXT NOT NULL,
 added INTEGER NOT NULL DEFAULT (unixepoch()),
 added_by TEXT NOT NULL,
 revision INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE listing_sources (
 listing_id INTEGER NOT NULL REFERENCES listings,
 site TEXT NOT NULL,
 site_listing_id TEXT NOT NULL,
 url TEXT NOT NULL,
 UNIQUE(site, site_listing_id)
);
CREATE TABLE price_history (
 id INTEGER PRIMARY KEY,
 listing_id INTEGER NOT NULL REFERENCES listings,
 recorded INTEGER NOT NULL DEFAULT (unixepoch()),
 rent INTEGER NOT NULL CHECK (rent > 0),
 fees INTEGER NOT NULL CHECK (fees >= 0),
 cleaning INTEGER NOT NULL CHECK (cleaning >= 0),
 utilities INTEGER NOT NULL CHECK (utilities >= 0)
);
CREATE INDEX prices_by_listing ON price_history(listing_id, id);
CREATE TABLE user_actions (
 id INTEGER PRIMARY KEY,
 listing_id INTEGER NOT NULL REFERENCES listings,
 actor TEXT NOT NULL,
 recorded INTEGER NOT NULL DEFAULT (unixepoch()),
 action TEXT NOT NULL CHECK(action IN ('Shortlist','Contacted','Pass','Gone','Undo')),
 reverses INTEGER UNIQUE REFERENCES user_actions,
 CHECK ((action = 'Undo') = (reverses IS NOT NULL))
);
CREATE INDEX actions_by_listing ON user_actions(listing_id, id);
CREATE VIEW current_actions AS
 SELECT a.* FROM user_actions a WHERE a.reverses IS NULL
 AND NOT EXISTS (SELECT 1 FROM user_actions u WHERE u.reverses = a.id);
CREATE TABLE candidates (id INTEGER PRIMARY KEY, payload TEXT NOT NULL, received INTEGER NOT NULL DEFAULT (unixepoch()));
CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
