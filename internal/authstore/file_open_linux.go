package authstore

import (
	"context"
	"database/sql"
	"net/url"
)

// OpenInspectedFixture opens an existing database using the reviewed driver
// name and a read-write URI that forbids implicit database creation.
// It requires a trusted private directory and trusted registered driver.
// Identity checks bracket Ping but do not bind the driver's actual inode.
// This is not a race-free VFS or a production database opener.
func OpenInspectedFixture(ctx context.Context, identity *FixtureFileIdentity) (*sql.DB, error) {
	if identity.Recheck() != nil || ctx.Err() != nil {
		return nil, ErrUnavailable
	}
	uri := url.URL{Scheme: "file", Path: identity.path, RawQuery: "mode=rw"}
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, ErrUnavailable
	}
	db.SetMaxOpenConns(1)
	if db.PingContext(ctx) != nil || identity.Recheck() != nil {
		_ = db.Close()
		return nil, ErrUnavailable
	}
	return db, nil
}
