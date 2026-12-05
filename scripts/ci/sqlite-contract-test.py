"""CI-only SQLite contract harness; never a WardPanel runtime or service."""
import concurrent.futures
import pathlib
import sqlite3
import tempfile
import threading
import unittest
from contextlib import closing

SCHEMA = pathlib.Path(__file__).resolve().parents[2] / "internal/authstore/schema-v1.sql"
RESOURCE = "fixture-" + "a" * 32
SUBJECT = "b" * 32
ISSUER = "wardpanel.fixture.authz"
KEY = "c" * 32
ACTION = "fixture.marker.create"


def connect(path):
    db = sqlite3.connect(path, timeout=10, isolation_level=None)
    try:
        db.execute("PRAGMA foreign_keys=ON")
        if db.execute("PRAGMA foreign_keys").fetchone() != (1,):
            raise RuntimeError("foreign keys unavailable")
        db.execute("PRAGMA busy_timeout=10000")
        db.execute("PRAGMA synchronous=FULL")
        if db.execute("PRAGMA synchronous").fetchone() != (2,):
            raise RuntimeError("FULL sync unavailable")
        if db.execute("PRAGMA journal_mode").fetchone() != ("wal",):
            raise RuntimeError("WAL unavailable")
        return db
    except BaseException:
        db.close()
        raise


def init(path):
    # New disposable database only. Production migrations need their own
    # atomic versioning, rollback, permissions and recovery design.
    with closing(sqlite3.connect(path, isolation_level=None)) as db:
        if db.execute("PRAGMA journal_mode=WAL").fetchone() != ("wal",):
            raise RuntimeError("WAL unavailable")
        db.execute("PRAGMA foreign_keys=ON")
        db.executescript("BEGIN IMMEDIATE;\n" + SCHEMA.read_text() + "\nCOMMIT;")
        db.execute("INSERT INTO resources VALUES(?,?,1,1)", (RESOURCE, SUBJECT))


def request(i=1, resource=RESOURCE, subject=SUBJECT, generation=1, policy=1, digest=None):
    return (f"{i:032x}", resource, subject, generation, policy, ACTION,
            digest if digest is not None else f"{i:064x}")


def reserve(db, op, nonce, inject=False):
    """Synthetic trusted inputs only, not an authz decision or Go adapter.

    BEGIN IMMEDIATE serializes writers before any read of resource/nonce state.
    Existing means reservation exists, not that execution has completed.
    """
    try:
        db.execute("BEGIN IMMEDIATE")
        existing = db.execute(
            "SELECT request_id,resource_id,subject,generation,policy,action,digest "
            "FROM operations WHERE request_id=?", (op[0],)
        ).fetchone()
        current = db.execute(
            "SELECT subject,generation,policy FROM resources WHERE resource_id=?",
            (op[1],)
        ).fetchone()
        if current != (op[2], op[3], op[4]) or (existing is not None and existing != op):
            db.execute("ROLLBACK")
            return "denied"
        used = db.execute(
            "SELECT request_id FROM nonce_ledger WHERE issuer=? AND key_id=? AND nonce=?",
            (ISSUER, KEY, nonce)
        ).fetchone()
        if used is not None and (used != (op[0],) or existing is None):
            db.execute("ROLLBACK")
            return "denied"
        if existing is None:
            db.execute(
                "INSERT INTO operations(request_id,resource_id,subject,generation,policy,action,digest) "
                "VALUES(?,?,?,?,?,?,?)", op
            )
        if used is None:
            db.execute("INSERT INTO nonce_ledger VALUES(?,?,?,?)", (ISSUER, KEY, nonce, op[0]))
        if inject:
            raise RuntimeError("synthetic pre-commit failure")
        db.execute("COMMIT")
        return "new" if existing is None else "existing"
    except sqlite3.IntegrityError:
        if db.in_transaction:
            db.execute("ROLLBACK")
        return "denied"
    except (sqlite3.Error, RuntimeError):
        if db.in_transaction:
            db.execute("ROLLBACK")
        return "unavailable"


def counts(db):
    return tuple(db.execute("SELECT count(*) FROM " + table).fetchone()[0]
                 for table in ("operations", "nonce_ledger", "resource_locks", "audit_outbox"))


class SQLiteContract(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="wardpanel-sqlite-")
        self.addCleanup(self.tmp.cleanup)
        self.path = pathlib.Path(self.tmp.name) / "fixture.sqlite"
        init(self.path)

    def test_atomic_reservation_and_reopen(self):
        op = request()
        with closing(connect(self.path)) as db:
            self.assertEqual(db.execute("PRAGMA user_version").fetchone(), (1,))
            self.assertEqual(reserve(db, op, "1" * 32), "new")
            self.assertEqual(counts(db), (1, 1, 1, 1))
            self.assertEqual(db.execute("SELECT state FROM operations").fetchone(), ("AUTHORIZED",))
        with closing(connect(self.path)) as db:
            self.assertEqual(reserve(db, op, "1" * 32), "existing")
            self.assertEqual(reserve(db, op, "2" * 32), "existing")
            self.assertEqual(counts(db), (1, 2, 1, 1))
            self.assertEqual(db.execute("PRAGMA integrity_check").fetchone(), ("ok",))
            self.assertEqual(db.execute("PRAGMA foreign_key_check").fetchall(), [])

    def test_conflicting_context_and_resource(self):
        with closing(connect(self.path)) as db:
            self.assertEqual(reserve(db, request(generation=2), "1" * 32), "denied")
            self.assertEqual(reserve(db, request(policy=2), "1" * 32), "denied")
            self.assertEqual(reserve(db, request(subject="f" * 32), "1" * 32), "denied")
            self.assertEqual(counts(db), (0, 0, 0, 0))
            self.assertEqual(reserve(db, request(), "1" * 32), "new")
            self.assertEqual(reserve(db, request(2), "1" * 32), "denied")
            self.assertEqual(reserve(db, request(2), "2" * 32), "denied")
            self.assertEqual(reserve(db, request(digest="f" * 64), "2" * 32), "denied")
            self.assertEqual(counts(db), (1, 1, 1, 1))
            with self.assertRaises(sqlite3.IntegrityError):
                db.execute("UPDATE resources SET generation=2 WHERE resource_id=?", (RESOURCE,))

    def test_failure_rolls_back_all_records(self):
        with closing(connect(self.path)) as db:
            self.assertEqual(reserve(db, request(), "1" * 32, inject=True), "unavailable")
            self.assertEqual(counts(db), (0, 0, 0, 0))
            db.execute("CREATE TEMP TRIGGER audit_fail BEFORE INSERT ON audit_outbox "
                       "BEGIN SELECT RAISE(ABORT,'injected audit failure'); END")
            self.assertEqual(reserve(db, request(), "1" * 32), "denied")
            self.assertEqual(counts(db), (0, 0, 0, 0))
        with closing(connect(self.path)) as db:
            self.assertEqual(reserve(db, request(), "1" * 32), "new")
            self.assertEqual(counts(db), (1, 1, 1, 1))

    def test_database_constraints(self):
        with closing(connect(self.path)) as db:
            with self.assertRaises(sqlite3.IntegrityError):
                db.execute("INSERT INTO nonce_ledger VALUES(?,?,?,?)",
                           (ISSUER, KEY, "1" * 32, "2" * 32))
            self.assertEqual(reserve(db, request(digest="bad"), "1" * 32), "denied")
            self.assertEqual(reserve(db, request(), "invalid"), "denied")
            self.assertEqual(counts(db), (0, 0, 0, 0))

    def test_concurrent_same_request(self):
        self.race(False)

    def test_concurrent_resource_conflict(self):
        self.race(True)

    def race(self, conflict):
        workers = 8
        barrier = threading.Barrier(workers, timeout=15)

        def worker(i):
            with closing(connect(self.path)) as db:
                barrier.wait()
                return reserve(db, request(i+1 if conflict else 1), f"{i+1:032x}")

        with concurrent.futures.ThreadPoolExecutor(max_workers=workers) as pool:
            results = list(pool.map(worker, range(workers)))
        self.assertEqual(results.count("new"), 1, results)
        self.assertEqual(results.count("denied" if conflict else "existing"), workers-1, results)
        with closing(connect(self.path)) as db:
            self.assertEqual(counts(db), (1, 1 if conflict else workers, 1, 1))
            self.assertEqual(db.execute("PRAGMA foreign_key_check").fetchall(), [])


if __name__ == "__main__":
    print("SQLite runtime:", sqlite3.sqlite_version, flush=True)
    unittest.main(verbosity=2)
