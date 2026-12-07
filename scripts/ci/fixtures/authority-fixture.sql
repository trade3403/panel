-- Disposable authority fixture only; not a production migration.
CREATE TABLE authority_keys (
 key_id TEXT PRIMARY KEY NOT NULL CHECK(length(key_id)=32 AND key_id NOT GLOB '*[^0-9a-f]*'),
 public_key BLOB NOT NULL CHECK(length(public_key)=32),
 revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1))
) STRICT;
CREATE TABLE authority_approvals (
 resource_id TEXT PRIMARY KEY NOT NULL CHECK(length(resource_id)=40 AND substr(resource_id,1,8)='fixture-' AND substr(resource_id,9) NOT GLOB '*[^0-9a-f]*'),
 subject TEXT NOT NULL CHECK(length(subject)=32 AND subject NOT GLOB '*[^0-9a-f]*'),
 generation INTEGER NOT NULL CHECK(generation>0),
 policy INTEGER NOT NULL CHECK(policy>0),
 key_id TEXT NOT NULL REFERENCES authority_keys(key_id)
) STRICT;
CREATE TRIGGER authority_key_no_delete BEFORE DELETE ON authority_keys
BEGIN SELECT RAISE(ABORT,'key history retained'); END;
CREATE TRIGGER authority_key_update BEFORE UPDATE ON authority_keys
WHEN NEW.key_id<>OLD.key_id OR NEW.public_key<>OLD.public_key OR NEW.revoked<OLD.revoked
BEGIN SELECT RAISE(ABORT,'immutable key or revocation rollback'); END;
CREATE TRIGGER authority_approval_insert BEFORE INSERT ON authority_approvals
WHEN NOT EXISTS(SELECT 1 FROM authority_keys WHERE key_id=NEW.key_id AND revoked=0)
BEGIN SELECT RAISE(ABORT,'inactive key'); END;
CREATE TRIGGER authority_approval_update BEFORE UPDATE ON authority_approvals
WHEN NEW.resource_id<>OLD.resource_id OR NEW.subject<>OLD.subject OR NEW.generation<OLD.generation OR NEW.policy<OLD.policy
 OR (NEW.generation=OLD.generation AND NEW.policy=OLD.policy)
 OR NOT EXISTS(SELECT 1 FROM authority_keys WHERE key_id=NEW.key_id AND revoked=0)
BEGIN SELECT RAISE(ABORT,'invalid approval transition'); END;
CREATE TRIGGER authority_approval_no_delete BEFORE DELETE ON authority_approvals
BEGIN SELECT RAISE(ABORT,'approval history retained'); END;
