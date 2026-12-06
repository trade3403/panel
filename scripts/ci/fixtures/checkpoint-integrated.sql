-- F3 integrated fixture candidate: new disposable database only.
-- Each connection must enable foreign_keys and use an explicit transaction.
CREATE TABLE resources (
    resource_id TEXT PRIMARY KEY NOT NULL CHECK (
        length(resource_id)=40 AND substr(resource_id,1,8)='fixture-'
        AND substr(resource_id,9) NOT GLOB '*[^0-9a-f]*'),
    subject TEXT NOT NULL CHECK (length(subject)=32 AND subject NOT GLOB '*[^0-9a-f]*'),
    generation INTEGER NOT NULL CHECK (generation>0),
    policy INTEGER NOT NULL CHECK (policy>0)
) STRICT;

CREATE TABLE operations (
    request_id TEXT PRIMARY KEY NOT NULL CHECK (length(request_id)=32 AND request_id NOT GLOB '*[^0-9a-f]*'),
    resource_id TEXT NOT NULL REFERENCES resources(resource_id),
    subject TEXT NOT NULL CHECK (length(subject)=32 AND subject NOT GLOB '*[^0-9a-f]*'),
    generation INTEGER NOT NULL CHECK (generation>0),
    policy INTEGER NOT NULL CHECK (policy>0),
    action TEXT NOT NULL CHECK (action='fixture.marker.create'),
    digest TEXT NOT NULL CHECK (length(digest)=64 AND digest NOT GLOB '*[^0-9a-f]*'),
    state TEXT NOT NULL DEFAULT 'AUTHORIZED' CHECK (state IN ('AUTHORIZED','PRECHECK','PREPARED','APPLYING','VERIFYING','COMMITTED','ROLLING_BACK','ROLLED_BACK','NEEDS_INTERVENTION')),
    revision INTEGER NOT NULL DEFAULT 1 CHECK (revision>=1),
    UNIQUE(resource_id, request_id)
) STRICT;

CREATE TABLE resource_locks (
    resource_id TEXT PRIMARY KEY NOT NULL,
    request_id TEXT UNIQUE NOT NULL,
    FOREIGN KEY(resource_id, request_id) REFERENCES operations(resource_id, request_id)
) STRICT;

CREATE TABLE nonce_ledger (
    issuer TEXT NOT NULL CHECK (issuer='wardpanel.fixture.authz'),
    key_id TEXT NOT NULL CHECK (length(key_id)=32 AND key_id NOT GLOB '*[^0-9a-f]*'),
    nonce TEXT NOT NULL CHECK (length(nonce)=32 AND nonce NOT GLOB '*[^0-9a-f]*'),
    request_id TEXT NOT NULL REFERENCES operations(request_id),
    PRIMARY KEY(issuer, key_id, nonce)
) STRICT;

CREATE TABLE audit_outbox (
    request_id TEXT NOT NULL REFERENCES operations(request_id),
    seq INTEGER NOT NULL CHECK (seq>=1),
    event TEXT NOT NULL CHECK (event IN ('AUTHORIZED','PRECHECK','PREPARED','APPLYING','VERIFYING','COMMITTED','ROLLING_BACK','ROLLED_BACK','NEEDS_INTERVENTION')),
    PRIMARY KEY(request_id, seq)
) STRICT;

-- New reservation must match current trusted resource metadata.
CREATE TRIGGER operation_resource_guard BEFORE INSERT ON operations
WHEN NOT EXISTS (
    SELECT 1 FROM resources
    WHERE resource_id=NEW.resource_id AND subject=NEW.subject
      AND generation=NEW.generation AND policy=NEW.policy
)
BEGIN
    SELECT RAISE(ABORT,'resource context mismatch');
END;

-- A unique resource lock and the initial audit intent are inserted as part
-- of the operation insert. Any conflict fails the enclosing transaction.
CREATE TRIGGER operation_intent AFTER INSERT ON operations
BEGIN
    INSERT INTO resource_locks(resource_id,request_id)
        VALUES(NEW.resource_id,NEW.request_id);
    INSERT INTO audit_outbox(request_id,seq,event)
        VALUES(NEW.request_id,1,'AUTHORIZED');
END;

-- Resource metadata cannot change while a reservation owns its lock.
CREATE TRIGGER resource_update_guard BEFORE UPDATE ON resources
WHEN EXISTS (SELECT 1 FROM resource_locks WHERE resource_id=OLD.resource_id)
BEGIN
    SELECT RAISE(ABORT,'resource locked');
END;

CREATE TRIGGER initial_checkpoint_guard BEFORE INSERT ON operations
WHEN NEW.state<>'AUTHORIZED' OR NEW.revision<>1
BEGIN SELECT RAISE(ABORT,'invalid initial checkpoint'); END;

CREATE TRIGGER checkpoint_guard BEFORE UPDATE ON operations
WHEN NEW.request_id<>OLD.request_id OR NEW.resource_id<>OLD.resource_id
 OR NEW.subject<>OLD.subject OR NEW.generation<>OLD.generation
 OR NEW.policy<>OLD.policy OR NEW.action<>OLD.action OR NEW.digest<>OLD.digest
 OR NEW.revision<>OLD.revision+1
 OR NOT EXISTS (SELECT 1 FROM resource_locks WHERE resource_id=OLD.resource_id AND request_id=OLD.request_id)
 OR NOT (
 (OLD.state='AUTHORIZED' AND NEW.state IN ('PRECHECK','ROLLING_BACK')) OR
 (OLD.state='PRECHECK' AND NEW.state IN ('PREPARED','ROLLING_BACK')) OR
 (OLD.state='PREPARED' AND NEW.state IN ('APPLYING','ROLLING_BACK')) OR
 (OLD.state='APPLYING' AND NEW.state IN ('VERIFYING','ROLLING_BACK','NEEDS_INTERVENTION')) OR
 (OLD.state='VERIFYING' AND NEW.state IN ('COMMITTED','ROLLING_BACK','NEEDS_INTERVENTION')) OR
 (OLD.state='ROLLING_BACK' AND NEW.state IN ('ROLLED_BACK','NEEDS_INTERVENTION'))
 )
BEGIN SELECT RAISE(ABORT,'invalid checkpoint'); END;

CREATE TRIGGER checkpoint_record AFTER UPDATE ON operations
BEGIN
 INSERT INTO audit_outbox(request_id,seq,event) VALUES(NEW.request_id,NEW.revision,NEW.state);
 DELETE FROM resource_locks WHERE resource_id=NEW.resource_id AND request_id=NEW.request_id
 AND NEW.state IN ('COMMITTED','ROLLED_BACK');
END;
PRAGMA user_version=2;
