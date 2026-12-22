ALTER TABLE candidates ADD COLUMN snapshot TEXT;
ALTER TABLE candidates ADD COLUMN seen_at BIGINT;
ALTER TABLE candidates ADD COLUMN dismissed_rent BIGINT;
CREATE TABLE lead_prices (
 id BIGSERIAL PRIMARY KEY,
 site TEXT NOT NULL,
 source_id TEXT NOT NULL,
 observed BIGINT NOT NULL,
 rent BIGINT NOT NULL CHECK (rent > 0),
 starting INTEGER NOT NULL
);
CREATE INDEX lead_prices_by_source ON lead_prices(site,source_id,id);
