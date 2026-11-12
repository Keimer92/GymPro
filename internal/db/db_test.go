package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openTemp(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gym_migration_test.db")
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)", filepath.ToSlash(path))
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestInitDBFresh(t *testing.T) {
	database := openTemp(t)
	if err := InitDB(database); err != nil {
		t.Fatalf("init_db falló: %v", err)
	}
	if err := InitDB(database); err != nil {
		t.Fatalf("init_db no idempotente: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('members') WHERE name='deleted_at'").Scan(&count); err != nil || count == 0 {
		t.Fatalf("deleted_at en members: count=%d err=%v", count, err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM users WHERE id='00000000-0000-0000-0000-000000000001'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("admin fijo: count=%d err=%v", count, err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM pricing_plans").Scan(&count); err != nil || count != 4 {
		t.Fatalf("planes: count=%d err=%v", count, err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM roles").Scan(&count); err != nil || count != 2 {
		t.Fatalf("roles: count=%d err=%v", count, err)
	}

	// Smoke-test de funciones SQL usadas por los comandos
	for _, q := range []string{
		"SELECT date('now','localtime')",
		"SELECT julianday('now')",
		"SELECT CAST('1' AS INTEGER)",
		"SELECT 1 COLLATE NOCASE",
		"SELECT id FROM users WHERE id NOT GLOB '[0-9a-fA-F-]*' LIMIT 0",
		"WITH t AS (SELECT 1 AS x) SELECT x FROM t",
	} {
		if _, err := database.Exec(q); err != nil {
			t.Errorf("SQL no soportado %q: %v", q, err)
		}
	}
	var ret string
	if err := database.QueryRow("INSERT INTO roles (id, name, permissions) VALUES ('r1','r1','[]') RETURNING id").Scan(&ret); err != nil {
		t.Errorf("RETURNING no funciona: %v", err)
	}

	// ATTACH DATABASE
	other := filepath.Join(t.TempDir(), "other.db")
	otherDSN := "file:" + filepath.ToSlash(other)
	src, err := sql.Open("sqlite", otherDSN)
	if err != nil {
		t.Fatal(err)
	}
	src.Close()
	if _, err := database.Exec("ATTACH DATABASE ? AS src", other); err != nil {
		t.Errorf("ATTACH no funciona: %v", err)
	} else {
		_, _ = database.Exec("DETACH DATABASE src")
	}
}

func TestInitDBOnRealCopy(t *testing.T) {
	real := os.Getenv("GYMPRO_REAL_DB")
	if real == "" {
		t.Skip("GYMPRO_REAL_DB no definido")
	}
	tmp := filepath.Join(t.TempDir(), "gympro.db")
	data, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(10000)", filepath.ToSlash(tmp))
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := InitDB(database); err != nil {
		t.Fatalf("init_db sobre copia real falló: %v", err)
	}
	var members, users int
	if err := database.QueryRow("SELECT COUNT(*) FROM members").Scan(&members); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		t.Fatal(err)
	}
	t.Logf("copia real OK: members=%d users=%d", members, users)
}
