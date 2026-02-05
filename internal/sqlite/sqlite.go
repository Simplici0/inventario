// Package sqlite exposes a minimal database/sql driver for SQLite3.
// It links against the system libsqlite3 via CGO; no third-party
// Go modules are required.
package sqlite

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>

// Wrappers to pass SQLITE_TRANSIENT (a macro) cleanly to Go.
static int _bind_text(sqlite3_stmt *s, int i, const char *v, int n) {
	return sqlite3_bind_text(s, i, v, n, SQLITE_TRANSIENT);
}
static int _bind_blob(sqlite3_stmt *s, int i, const void *v, int n) {
	return sqlite3_bind_blob(s, i, v, n, SQLITE_TRANSIENT);
}
*/
import "C"

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"time"
	"unsafe"
)

func init() {
	sql.Register("sqlite", &sqliteDriver{})
}

// ── Driver ────────────────────────────────────────────────────────────────

type sqliteDriver struct{}

func (d *sqliteDriver) Open(name string) (driver.Conn, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))

	var db *C.sqlite3
	if rc := C.sqlite3_open(cname, &db); rc != C.SQLITE_OK {
		msg := C.GoString(C.sqlite3_errmsg(db))
		C.sqlite3_close(db)
		return nil, fmt.Errorf("sqlite3 open: %s", msg)
	}
	return &sqliteConn{db: db}, nil
}

// ── Conn ──────────────────────────────────────────────────────────────────

type sqliteConn struct {
	db *C.sqlite3
}

func (c *sqliteConn) Prepare(query string) (driver.Stmt, error) {
	cq := C.CString(query)
	defer C.free(unsafe.Pointer(cq))

	var stmt *C.sqlite3_stmt
	if rc := C.sqlite3_prepare_v2(c.db, cq, -1, &stmt, nil); rc != C.SQLITE_OK {
		return nil, fmt.Errorf("sqlite3 prepare: %s", C.GoString(C.sqlite3_errmsg(c.db)))
	}
	return &sqliteStmt{conn: c, stmt: stmt}, nil
}

func (c *sqliteConn) Close() error {
	if rc := C.sqlite3_close(c.db); rc != C.SQLITE_OK {
		return fmt.Errorf("sqlite3 close: %s", C.GoString(C.sqlite3_errmsg(c.db)))
	}
	return nil
}

func (c *sqliteConn) Begin() (driver.Tx, error) {
	if err := c.execRaw("BEGIN"); err != nil {
		return nil, err
	}
	return &sqliteTx{conn: c}, nil
}

// execRaw runs a single SQL statement with no parameters via sqlite3_exec.
func (c *sqliteConn) execRaw(query string) error {
	cq := C.CString(query)
	defer C.free(unsafe.Pointer(cq))

	var errmsg *C.char
	if rc := C.sqlite3_exec(c.db, cq, nil, nil, &errmsg); rc != C.SQLITE_OK {
		err := fmt.Errorf("sqlite3: %s", C.GoString(errmsg))
		C.free(unsafe.Pointer(errmsg))
		return err
	}
	return nil
}

// ── Tx ────────────────────────────────────────────────────────────────────

type sqliteTx struct{ conn *sqliteConn }

func (t *sqliteTx) Commit() error   { return t.conn.execRaw("COMMIT") }
func (t *sqliteTx) Rollback() error { return t.conn.execRaw("ROLLBACK") }

// ── Stmt ──────────────────────────────────────────────────────────────────

type sqliteStmt struct {
	conn *sqliteConn
	stmt *C.sqlite3_stmt
}

func (s *sqliteStmt) Close() error {
	C.sqlite3_finalize(s.stmt)
	return nil
}

func (s *sqliteStmt) NumInput() int {
	return int(C.sqlite3_bind_parameter_count(s.stmt))
}

func (s *sqliteStmt) Exec(args []driver.Value) (driver.Result, error) {
	if err := s.bind(args); err != nil {
		return nil, err
	}
	defer C.sqlite3_reset(s.stmt)

	if rc := C.sqlite3_step(s.stmt); rc != C.SQLITE_DONE && rc != C.SQLITE_ROW {
		return nil, fmt.Errorf("sqlite3 exec: %s", C.GoString(C.sqlite3_errmsg(s.conn.db)))
	}
	return &sqliteResult{
		lastID:   int64(C.sqlite3_last_insert_rowid(s.conn.db)),
		affected: int64(C.sqlite3_changes(s.conn.db)),
	}, nil
}

func (s *sqliteStmt) Query(args []driver.Value) (driver.Rows, error) {
	if err := s.bind(args); err != nil {
		return nil, err
	}
	n := int(C.sqlite3_column_count(s.stmt))
	cols := make([]string, n)
	for i := range cols {
		cols[i] = C.GoString(C.sqlite3_column_name(s.stmt, C.int(i)))
	}
	return &sqliteRows{stmt: s, cols: cols}, nil
}

func (s *sqliteStmt) bind(args []driver.Value) error {
	for i, v := range args {
		idx := C.int(i + 1) // SQLite bind params are 1-indexed
		switch val := v.(type) {
		case nil:
			C.sqlite3_bind_null(s.stmt, idx)
		case int64:
			C.sqlite3_bind_int64(s.stmt, idx, C.longlong(val))
		case float64:
			C.sqlite3_bind_double(s.stmt, idx, C.double(val))
		case bool:
			n := C.longlong(0)
			if val {
				n = 1
			}
			C.sqlite3_bind_int64(s.stmt, idx, n)
		case string:
			cs := C.CString(val)
			C._bind_text(s.stmt, idx, cs, C.int(len(val)))
			C.free(unsafe.Pointer(cs))
		case []byte:
			if len(val) == 0 {
				C._bind_blob(s.stmt, idx, nil, 0)
			} else {
				C._bind_blob(s.stmt, idx, unsafe.Pointer(&val[0]), C.int(len(val)))
			}
		case time.Time:
			ts := val.Format(time.RFC3339)
			cs := C.CString(ts)
			C._bind_text(s.stmt, idx, cs, C.int(len(ts)))
			C.free(unsafe.Pointer(cs))
		default:
			return fmt.Errorf("sqlite3: unsupported bind type %T", v)
		}
	}
	return nil
}

// ── Result ────────────────────────────────────────────────────────────────

type sqliteResult struct {
	lastID   int64
	affected int64
}

func (r *sqliteResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r *sqliteResult) RowsAffected() (int64, error) { return r.affected, nil }

// ── Rows ──────────────────────────────────────────────────────────────────

type sqliteRows struct {
	stmt *sqliteStmt
	cols []string
}

func (r *sqliteRows) Columns() []string { return r.cols }

func (r *sqliteRows) Close() error {
	C.sqlite3_reset(r.stmt.stmt)
	return nil
}

func (r *sqliteRows) Next(dest []driver.Value) error {
	rc := C.sqlite3_step(r.stmt.stmt)
	switch rc {
	case C.SQLITE_ROW:
		for i := range dest {
			switch C.sqlite3_column_type(r.stmt.stmt, C.int(i)) {
			case C.SQLITE_NULL:
				dest[i] = nil
			case C.SQLITE_INTEGER:
				dest[i] = int64(C.sqlite3_column_int64(r.stmt.stmt, C.int(i)))
			case C.SQLITE_FLOAT:
				dest[i] = float64(C.sqlite3_column_double(r.stmt.stmt, C.int(i)))
			case C.SQLITE_TEXT:
				p := C.sqlite3_column_text(r.stmt.stmt, C.int(i))
				dest[i] = C.GoString((*C.char)(unsafe.Pointer(p)))
			case C.SQLITE_BLOB:
				n := C.sqlite3_column_bytes(r.stmt.stmt, C.int(i))
				if n == 0 {
					dest[i] = []byte{}
				} else {
					dest[i] = C.GoBytes(C.sqlite3_column_blob(r.stmt.stmt, C.int(i)), n)
				}
			}
		}
		return nil
	case C.SQLITE_DONE:
		return io.EOF
	default:
		return fmt.Errorf("sqlite3 step: %s", C.GoString(C.sqlite3_errmsg(r.stmt.conn.db)))
	}
}
