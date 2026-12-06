-- Disconnected F3 fixture contract; not an upgrade of schema-v1.
CREATE TABLE checkpoint (
    request_id TEXT PRIMARY KEY NOT NULL,
    state TEXT NOT NULL DEFAULT 'AUTHORIZED' CHECK (state IN
        ('AUTHORIZED','PRECHECK','PREPARED','APPLYING','VERIFYING','COMMITTED','ROLLING_BACK','ROLLED_BACK','NEEDS_INTERVENTION')),
    revision INTEGER NOT NULL DEFAULT 1 CHECK (revision >= 1)
) STRICT;
CREATE TABLE checkpoint_lock (
    request_id TEXT PRIMARY KEY NOT NULL REFERENCES checkpoint(request_id)
) STRICT;
CREATE TABLE checkpoint_audit (
    request_id TEXT NOT NULL REFERENCES checkpoint(request_id),
    revision INTEGER NOT NULL,
    state TEXT NOT NULL,
    PRIMARY KEY(request_id, revision)
) STRICT;
CREATE TRIGGER checkpoint_initial BEFORE INSERT ON checkpoint
WHEN NEW.state <> 'AUTHORIZED' OR NEW.revision <> 1
BEGIN SELECT RAISE(ABORT,'invalid initial checkpoint'); END;
CREATE TRIGGER checkpoint_reserve AFTER INSERT ON checkpoint
BEGIN
    INSERT INTO checkpoint_lock VALUES(NEW.request_id);
    INSERT INTO checkpoint_audit VALUES(NEW.request_id,NEW.revision,NEW.state);
END;
CREATE TRIGGER checkpoint_guard BEFORE UPDATE ON checkpoint
WHEN NEW.request_id <> OLD.request_id OR NEW.revision <> OLD.revision + 1
    OR NOT EXISTS (SELECT 1 FROM checkpoint_lock WHERE request_id=OLD.request_id)
    OR NOT (
        (OLD.state='AUTHORIZED' AND NEW.state IN ('PRECHECK','ROLLING_BACK')) OR
        (OLD.state='PRECHECK' AND NEW.state IN ('PREPARED','ROLLING_BACK')) OR
        (OLD.state='PREPARED' AND NEW.state IN ('APPLYING','ROLLING_BACK')) OR
        (OLD.state='APPLYING' AND NEW.state IN ('VERIFYING','ROLLING_BACK','NEEDS_INTERVENTION')) OR
        (OLD.state='VERIFYING' AND NEW.state IN ('COMMITTED','ROLLING_BACK','NEEDS_INTERVENTION')) OR
        (OLD.state='ROLLING_BACK' AND NEW.state IN ('ROLLED_BACK','NEEDS_INTERVENTION'))
    )
BEGIN SELECT RAISE(ABORT,'invalid checkpoint transition'); END;
CREATE TRIGGER checkpoint_record AFTER UPDATE ON checkpoint
BEGIN
    INSERT INTO checkpoint_audit VALUES(NEW.request_id,NEW.revision,NEW.state);
    DELETE FROM checkpoint_lock WHERE request_id=NEW.request_id
        AND NEW.state IN ('COMMITTED','ROLLED_BACK');
END;
