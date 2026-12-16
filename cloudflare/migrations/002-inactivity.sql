ALTER TABLE reservations ADD COLUMN deleting INTEGER NOT NULL DEFAULT 0 CHECK(deleting IN (0,1));
DROP TRIGGER IF EXISTS guard_reservation;
CREATE TRIGGER IF NOT EXISTS guard_reservation BEFORE INSERT ON reservations
BEGIN
 SELECT CASE WHEN NEW.issued_at<unixepoch()-60 OR NEW.issued_at>unixepoch()+60 OR NEW.upload_until<=unixepoch() OR NEW.upload_until>unixepoch()+900 OR NEW.expires_at<=NEW.upload_until OR NEW.expires_at>unixepoch()+86400+60 OR NEW.expires_at<unixepoch()+86400-60 THEN RAISE(ABORT,'invalid retention') END;
 SELECT CASE WHEN (SELECT coalesce(sum(bytes+2048),0) FROM reservations)+NEW.bytes+2048>700000000 THEN RAISE(ABORT,'storage quota') END;
 SELECT CASE WHEN (SELECT count(*) FROM reservations WHERE issued_at>=unixepoch()-86400)>=200 THEN RAISE(ABORT,'daily reservation quota') END;
END;
