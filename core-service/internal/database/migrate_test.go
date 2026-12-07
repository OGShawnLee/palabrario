package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"palabrario/sql/migrations"
)

type recordedStmt struct {
	query string
	inTx  bool
}

type recordingDB struct {
	stmts     []recordedStmt
	txs       int
	rollbacks int
}

type recordingConnector struct {
	rec *recordingDB
}

func (c *recordingConnector) Connect(context.Context) (driver.Conn, error) {
	return &recordingConn{rec: c.rec}, nil
}

func (c *recordingConnector) Driver() driver.Driver { return nil }

type recordingConn struct {
	rec  *recordingDB
	inTx bool
}

func (c *recordingConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (c *recordingConn) Close() error                        { return nil }
func (c *recordingConn) Begin() (driver.Tx, error)           { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *recordingConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.inTx = true
	c.rec.txs++
	return &recordingTx{conn: c}, nil
}

func (c *recordingConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.rec.stmts = append(c.rec.stmts, recordedStmt{query: query, inTx: c.inTx})
	return driver.RowsAffected(0), nil
}

type recordingTx struct {
	conn *recordingConn
}

func (t *recordingTx) Commit() error {
	t.conn.inTx = false
	return nil
}

func (t *recordingTx) Rollback() error {
	t.conn.inTx = false
	t.conn.rec.rollbacks++
	return nil
}

func TestEmbeddedMigrationsExist(t *testing.T) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatalf("fs.ReadDir(migrations.FS) error: %v", err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}

	expected := []string{
		"002_add_proposed_review_state.sql",
		"003_deck_game_and_milestones.sql",
	}
	for _, want := range expected {
		if !slices.Contains(names, want) {
			t.Fatalf("embedded migrations.FS missing %q; got %v", want, names)
		}
	}

	db := sql.OpenDB(&recordingConnector{rec: &recordingDB{}})
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithDisableVersioning(true))
	if err != nil {
		t.Fatalf("goose.NewProvider error: %v", err)
	}

	sources := provider.ListSources()
	if len(sources) != 2 {
		t.Fatalf("expected 2 migration sources, got %d", len(sources))
	}
	if sources[0].Version != 2 || sources[1].Version != 3 {
		t.Fatalf("unexpected migration versions: [%d, %d]", sources[0].Version, sources[1].Version)
	}
}

func TestEmbeddedMigrationsParseAndTxSemantics(t *testing.T) {
	rec := &recordingDB{}
	db := sql.OpenDB(&recordingConnector{rec: rec})
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithDisableVersioning(true))
	if err != nil {
		t.Fatalf("goose.NewProvider error: %v", err)
	}

	results, err := provider.Up(context.Background())
	if err != nil {
		t.Fatalf("provider.Up failed to parse/execute embedded migrations: %v", err)
	}
	if len(results) != 2 || results[0].Source.Version != 2 || results[1].Source.Version != 3 {
		t.Fatalf("expected 2 applied migration results [2, 3], got %d", len(results))
	}

	// Migration 002 must execute outside a transaction (-- +goose NO TRANSACTION)
	// and must produce 3 statements (1 ALTER TYPE + 2 PL/pgSQL functions intact).
	m002Stmts, m003Stmts := partitionRecordedStatements(rec.stmts)
	assertMigration002Statements(t, m002Stmts)

	// Migration 003 must execute inside a single transaction.
	if rec.txs != 1 {
		t.Fatalf("expected exactly 1 transaction (for migration 003), got %d", rec.txs)
	}
	if len(m003Stmts) == 0 {
		t.Fatal("expected transactional statements for migration 003, got 0")
	}
}

func partitionRecordedStatements(stmts []recordedStmt) (nonTx, inTx []recordedStmt) {
	for _, stmt := range stmts {
		if !stmt.inTx {
			nonTx = append(nonTx, stmt)
		} else {
			inTx = append(inTx, stmt)
		}
	}
	return nonTx, inTx
}

func assertMigration002Statements(t *testing.T, m002Stmts []recordedStmt) {
	t.Helper()
	if len(m002Stmts) != 3 {
		t.Fatalf("expected 3 non-transactional statements for migration 002 (ALTER TYPE + 2 StatementBegin/End functions), got %d", len(m002Stmts))
	}
	if !strings.Contains(m002Stmts[0].query, "ALTER TYPE review_state ADD VALUE IF NOT EXISTS 'PROPOSED'") {
		t.Fatalf("unexpected first statement in migration 002: %s", m002Stmts[0].query)
	}
	if !strings.Contains(m002Stmts[1].query, "CREATE OR REPLACE FUNCTION fn_prevent_self_approval()") ||
		!strings.Contains(m002Stmts[1].query, "$$ LANGUAGE plpgsql;") {
		t.Fatalf("migration 002 fn_prevent_self_approval was split or malformed: %s", m002Stmts[1].query)
	}
	if !strings.Contains(m002Stmts[2].query, "CREATE OR REPLACE FUNCTION fn_check_sense_approvals()") ||
		!strings.Contains(m002Stmts[2].query, "$$ LANGUAGE plpgsql;") {
		t.Fatalf("migration 002 fn_check_sense_approvals was split or malformed: %s", m002Stmts[2].query)
	}
}

func TestRunMigrationsIdempotentLiveDB(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping live PostgreSQL migration idempotency test")
	}

	ctx := context.Background()
	db, err := Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db.Pool); err != nil {
		t.Fatalf("first RunMigrations error: %v", err)
	}
	if err := RunMigrations(ctx, db.Pool); err != nil {
		t.Fatalf("second RunMigrations (idempotency check) error: %v", err)
	}
}
