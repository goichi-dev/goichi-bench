package ormbench

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"time"
)

var (
	patientColumns = []string{"id", "name", "hosp", "email", "created_at"}
	idColumn       = []string{"id"}
	fakeTime       = time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
)

// fakeDB is a database/sql driver that answers at once from memory, so a
// benchmark on it measures only the library and database/sql. A SELECT gets
// rows patients, an INSERT ... RETURNING one id per row of VALUES.
type fakeDB struct{ rows int }

type fakeConn struct{ db *fakeDB }

type fakeTx struct{}

type fakeRows struct {
	cols    []string
	n, next int
}

func (f *fakeDB) Connect(context.Context) (driver.Conn, error) { return fakeConn{f}, nil }

func (f *fakeDB) Driver() driver.Driver { return f }

func (f *fakeDB) Open(string) (driver.Conn, error) { return fakeConn{f}, nil }

func (fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fakedb: prepared statements are not supported")
}

func (fakeConn) Close() error { return nil }

func (fakeConn) Begin() (driver.Tx, error) { return fakeTx{}, nil }

func (c fakeConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.HasPrefix(query, "INSERT") {
		values := query[strings.Index(query, "VALUES"):]
		return &fakeRows{cols: idColumn, n: strings.Count(values, "(")}, nil
	}
	return &fakeRows{cols: patientColumns, n: c.db.rows}, nil
}

func (c fakeConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}

func (fakeTx) Commit() error { return nil }

func (fakeTx) Rollback() error { return nil }

func (r *fakeRows) Columns() []string { return r.cols }

func (r *fakeRows) Close() error { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.next == r.n {
		return io.EOF
	}
	r.next++
	dest[0] = int64(r.next)
	if len(dest) == 1 {
		return nil
	}
	dest[1], dest[2], dest[3], dest[4] = "Somchai Jaidee", "10001", "somchai@example.com", fakeTime
	if r.next%2 == 0 {
		dest[3] = nil
	}
	return nil
}
