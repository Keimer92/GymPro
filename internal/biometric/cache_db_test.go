package biometric

import (
	"database/sql"
	"encoding/base64"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"gympro/internal/db"
)

func openTempDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "gympro-biotest.db"))
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := db.InitDB(database); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func member(t *testing.T, database *sql.DB, id, name string, fpID *string) {
	t.Helper()
	_, err := database.Exec(
		"INSERT INTO members (id, full_name, registration_date, fingerprint_id) VALUES (?, ?, date('now'), ?)",
		id, name, fpID)
	if err != nil {
		t.Fatalf("member: %v", err)
	}
}

// Plantillas cortas (<1000 bytes = ya son FMD) evitan tocar el FFI: la
// caché debe cargarse tal cual, respetando el filtro sync_status != deleted.
func TestReloadCacheDesdeFingerprintTemplates(t *testing.T) {
	database := openTempDB(t)
	member(t, database, "m1", "Ana", nil)
	member(t, database, "m2", "Bea", nil)
	member(t, database, "m3", "Zoe", nil)

	insert := func(memberID string, data []byte, status string) {
		_, err := database.Exec(
			`INSERT INTO fingerprint_templates (member_id, template_data, sync_status)
             VALUES (?, ?, ?)
             ON CONFLICT(member_id) DO UPDATE SET template_data = excluded.template_data, sync_status = excluded.sync_status`,
			memberID, data, status)
		if err != nil {
			t.Fatalf("template: %v", err)
		}
	}
	insert("m1", []byte("fmd-uno"), "pending")
	insert("m2", []byte("fmd-dos"), "deleted")
	insert("m3", []byte("fmd-tres"), "synced")

	m := New(database)
	n, err := m.ReloadCache()
	if err != nil {
		t.Fatalf("ReloadCache: %v", err)
	}
	if n != 2 {
		t.Fatalf("cache = %d, want 2 (deleted excluida)", n)
	}
	cache, err := m.ensureCache()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, e := range cache {
		ids[e.memberID] = true
	}
	if !ids["m1"] || !ids["m3"] || ids["m2"] {
		t.Fatalf("miembros en caché incorrectos: %v", ids)
	}
}

// Sin plantillas, la caché se reconstruye desde members.fingerprint_id
// (base64 legacy) y persiste la conversión en fingerprint_templates.
func TestReloadCacheFallbackLegacyMembers(t *testing.T) {
	database := openTempDB(t)
	b64 := base64.StdEncoding.EncodeToString([]byte("huella-legacia"))
	member(t, database, "m1", "Ana", &b64)
	member(t, database, "m2", "SinHuella", nil)

	m := New(database)
	n, err := m.ReloadCache()
	if err != nil {
		t.Fatalf("ReloadCache: %v", err)
	}
	if n != 1 {
		t.Fatalf("cache = %d, want 1", n)
	}

	var stored []byte
	if err := database.QueryRow(
		"SELECT template_data FROM fingerprint_templates WHERE member_id = ?", "m1",
	).Scan(&stored); err != nil {
		t.Fatalf("persistencia fallback: %v", err)
	}
	if string(stored) != "huella-legacia" {
		t.Fatalf("template persistida = %q", stored)
	}
	var status string
	if err := database.QueryRow(
		"SELECT sync_status FROM fingerprint_templates WHERE member_id = ?", "m1",
	).Scan(&status); err != nil || status != "pending" {
		t.Fatalf("sync_status = %q err %v, want pending", status, err)
	}
}
