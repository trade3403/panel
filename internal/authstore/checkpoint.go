package authstore

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/trade3403/panel/internal/authstate"
)

// CheckpointStore is a disconnected V2 candidate. Only a trusted fixture
// coordinator may supply verified checkpoint outcomes. No external actions.
type CheckpointStore struct {
	db *sql.DB
}

func NewCheckpointStore(db *sql.DB) *CheckpointStore {
	return &CheckpointStore{db: db}
}

// AdvanceFixture uses a compare-and-swap. A false result is not proof that
// the requested action was completed; the caller must reconcile durable state.
func (s *CheckpointStore) AdvanceFixture(ctx context.Context, id string, revision int64, from, to authstate.State) (bool, error) {
	if !idPattern.MatchString(id) || revision < 1 || revision == math.MaxInt64 || !authstate.CanTransition(from, to) {
		return false, nil
	}
	if s == nil || s.db == nil {
		return false, ErrUnavailable
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return false, ErrUnavailable
	}
	defer conn.Close()
	for _, query := range []string{"PRAGMA foreign_keys=ON", "PRAGMA synchronous=FULL", "PRAGMA busy_timeout=5000"} {
		if _, err := conn.ExecContext(ctx, query); err != nil {
			discard(conn)
			return false, ErrUnavailable
		}
	}
	var fk, syncMode, timeout, version int
	var journal string
	if conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk) != nil || fk != 1 ||
		conn.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&syncMode) != nil || syncMode != 2 ||
		conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout) != nil || timeout != 5000 ||
		conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) != nil || version != 2 ||
		conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal) != nil || journal != "wal" {
		discard(conn)
		return false, ErrUnavailable
	}
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		discard(conn)
		return false, ErrUnavailable
	}
	committed := false
	defer func() {
		if !committed {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := conn.ExecContext(cleanup, "ROLLBACK"); err != nil {
				discard(conn)
			}
		}
	}()
	// Validate the prior checkpoint audit before allowing any transition.
	var prior string
	err = conn.QueryRowContext(ctx, "SELECT state FROM operations WHERE request_id=? AND revision=? AND state=?", id, revision, string(from)).Scan(&prior)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, ErrUnavailable
	}
	var previousAudit string
	if conn.QueryRowContext(ctx, "SELECT event FROM audit_outbox WHERE request_id=? AND seq=?", id, revision).Scan(&previousAudit) != nil || previousAudit != prior {
		return false, ErrUnavailable
	}
	res, err := conn.ExecContext(ctx, "UPDATE operations SET state=?,revision=revision+1 WHERE request_id=? AND state=? AND revision=?", string(to), id, string(from), revision)
	if err != nil {
		return false, ErrUnavailable
	}
	n, err := res.RowsAffected()
	if err != nil || n < 0 || n > 1 {
		return false, ErrUnavailable
	}
	if n == 0 {
		return false, nil
	}
	var state string
	var rev, locks, audit int64
	if conn.QueryRowContext(ctx, "SELECT state,revision FROM operations WHERE request_id=?", id).Scan(&state, &rev) != nil ||
		state != string(to) || rev != revision+1 ||
		conn.QueryRowContext(ctx, "SELECT count(*) FROM resource_locks WHERE request_id=?", id).Scan(&locks) != nil ||
		conn.QueryRowContext(ctx, "SELECT count(*) FROM audit_outbox WHERE request_id=? AND seq=? AND event=?", id, rev, state).Scan(&audit) != nil || audit != 1 {
		return false, ErrUnavailable
	}
	if (authstate.MayReleaseLock(to) && locks != 0) || (!authstate.MayReleaseLock(to) && locks != 1) {
		return false, ErrUnavailable
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return false, ErrUnavailable
	}
	committed = true
	return true, nil
}
