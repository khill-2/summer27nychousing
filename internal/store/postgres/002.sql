CREATE TABLE sessions (
 digest TEXT PRIMARY KEY,
 username TEXT NOT NULL,
 expires BIGINT NOT NULL
);
CREATE INDEX session_expiry ON sessions(expires);
