// Package database opens PostgreSQL, runs migrations, and offers small query helpers.
//
// Queries in this codebase are written with "?" placeholders. DB and Tx rewrite
// them to PostgreSQL's "$1, $2, ..." form, so no query may contain a literal "?".
package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Querier is satisfied by both DB and Tx, so a query helper can run inside or outside a transaction.
type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

type DB struct{ pool *sql.DB }

type Tx struct{ tx *sql.Tx }

// Open connects to PostgreSQL, waiting up to a minute for it to accept connections.
func Open(url string) (*DB, error) {
	pool, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	// At most 15 connections, the client limit of Supabase's smaller pooler plans, and up to 10
	// kept open between bursts (the default 2 closed and reopened 18 TLS connections after every
	// busy moment).
	pool.SetMaxOpenConns(15)
	pool.SetMaxIdleConns(10)
	pool.SetConnMaxIdleTime(5 * time.Minute)
	for attempt := 1; ; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err = pool.PingContext(ctx)
		cancel()
		if err == nil {
			return &DB{pool}, nil
		}
		if attempt == 30 {
			return nil, fmt.Errorf("database not reachable: %w", err)
		}
		log.Printf("waiting for database (%v)", err)
		time.Sleep(2 * time.Second)
	}
}

func (d *DB) Close() error { return d.pool.Close() }

func (d *DB) Query(q string, args ...any) (*sql.Rows, error) { return d.pool.Query(rebind(q), args...) }
func (d *DB) QueryRow(q string, args ...any) *sql.Row        { return d.pool.QueryRow(rebind(q), args...) }
func (d *DB) Exec(q string, args ...any) (sql.Result, error) {
	return logErr(d.pool.Exec(rebind(q), args...))
}

func (d *DB) Begin() (*Tx, error) {
	tx, err := d.pool.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{tx}, nil
}

func (t *Tx) Query(q string, args ...any) (*sql.Rows, error) { return t.tx.Query(rebind(q), args...) }
func (t *Tx) QueryRow(q string, args ...any) *sql.Row        { return t.tx.QueryRow(rebind(q), args...) }
func (t *Tx) Exec(q string, args ...any) (sql.Result, error) {
	return logErr(t.tx.Exec(rebind(q), args...))
}
func (t *Tx) Commit() error   { return t.tx.Commit() }
func (t *Tx) Rollback() error { return t.tx.Rollback() }

// logErr logs every failed write, so a write whose error a handler does not check still shows
// up in the log instead of failing silently.
func logErr(res sql.Result, err error) (sql.Result, error) {
	if err != nil {
		log.Printf("database write failed: %v", err)
	}
	return res, err
}

// rebind turns "?" placeholders into "$1", "$2", ...
func rebind(q string) string {
	if !strings.Contains(q, "?") {
		return q
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
		} else {
			b.WriteByte(q[i])
		}
	}
	return b.String()
}

// InsertID runs an INSERT and returns the new row's id.
func InsertID(q Querier, query string, args ...any) (int64, error) {
	var id int64
	err := q.QueryRow(query+" RETURNING id", args...).Scan(&id)
	return id, err
}

// List runs a query and collects every row with the given scan function. A failure is logged
// and gives what was read so far (often nothing); screens where "nothing" would mislead (the
// kitchen board, the counter) use ListErr.
func List[T any](q Querier, query string, scan func(*sql.Rows, *T) error, args ...any) []T {
	out, _ := ListErr(q, query, scan, args...)
	return out
}

// ListErr is List that also returns the error, so a failed query is not mistaken for an empty one.
func ListErr[T any](q Querier, query string, scan func(*sql.Rows, *T) error, args ...any) ([]T, error) {
	rows, err := q.Query(query, args...)
	if err != nil {
		log.Println("query:", err)
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			log.Println("scan:", err)
			return out, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		log.Println("rows:", err)
		return out, err
	}
	return out, nil
}

// Migrate applies every migrations/*.sql file that has not run yet, in file-name order.
func (d *DB) Migrate() error { return d.migrate("") }

// migrate applies the migrations whose file names sort before `before` ("" = all of them).
// Tests use it to load data into an older schema and then check the next migration.
func (d *DB) migrate(before string) error {
	// One connection runs everything while holding an advisory lock: a second machine starting at
	// the same moment waits here, then finds the migrations applied, instead of racing to apply them.
	ctx := context.Background()
	conn, err := d.pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrateLock); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, migrateLock)

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations(name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		if before != "" && e.Name() >= before {
			break
		}
		var done bool
		if err := conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, e.Name()).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + e.Name())
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		// A table another query holds (a long report, a backup) makes the migration fail after
		// 10 seconds with a clear error, instead of the app hanging at start until the host gives up on it.
		if _, err := tx.Exec(`SET LOCAL lock_timeout = '10s'`); err != nil {
			tx.Rollback()
			return err
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s: %w", e.Name(), err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(name) VALUES($1)`, e.Name()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		log.Printf("applied migration %s", e.Name())
	}
	return nil
}

// migrateLock is the advisory lock key migrations hold (any number unique to Bosho).
const migrateLock int64 = 2_604_211_501
