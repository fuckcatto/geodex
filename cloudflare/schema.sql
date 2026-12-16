CREATE TABLE IF NOT EXISTS reservations (
 id TEXT PRIMARY KEY CHECK(length(id) BETWEEN 16 AND 20 AND id NOT GLOB '*[^0-9]*' AND substr(id,1,1)!='0'),
 token_hash TEXT NOT NULL UNIQUE CHECK(length(token_hash)=64),
 sha256 TEXT NOT NULL CHECK(length(sha256)=64),
 bytes INTEGER NOT NULL CHECK(bytes BETWEEN 4 AND 524288),
 metadata TEXT NOT NULL CHECK(json_valid(metadata) AND length(CAST(metadata AS BLOB))<=1024),
 issued_at INTEGER NOT NULL,
 upload_until INTEGER NOT NULL,
 expires_at INTEGER NOT NULL,
 deleting INTEGER NOT NULL DEFAULT 0 CHECK(deleting IN (0,1)),
 state TEXT NOT NULL DEFAULT 'reserved' CHECK(state IN ('reserved','claimed','published'))
);
CREATE UNIQUE INDEX IF NOT EXISTS reservation_source_sha ON reservations(sha256);
CREATE INDEX IF NOT EXISTS reservation_expiry ON reservations(expires_at);
CREATE INDEX IF NOT EXISTS reservation_issued ON reservations(issued_at);
CREATE TRIGGER IF NOT EXISTS guard_reservation BEFORE INSERT ON reservations
BEGIN
 SELECT CASE WHEN NEW.issued_at<unixepoch()-60 OR NEW.issued_at>unixepoch()+60 OR NEW.upload_until<=unixepoch() OR NEW.upload_until>unixepoch()+900 OR NEW.expires_at<=NEW.upload_until OR NEW.expires_at>unixepoch()+86400+60 OR NEW.expires_at<unixepoch()+86400-60 THEN RAISE(ABORT,'invalid retention') END;
 SELECT CASE WHEN (SELECT coalesce(sum(bytes+2048),0) FROM reservations)+NEW.bytes+2048>700000000 THEN RAISE(ABORT,'storage quota') END;
 SELECT CASE WHEN (SELECT count(*) FROM reservations WHERE issued_at>=unixepoch()-86400)>=200 THEN RAISE(ABORT,'daily reservation quota') END;
END;
