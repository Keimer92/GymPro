package appcfg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDBPathUsesXDGWhenWindowsEnvIsMissing(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("APPDATA", "")
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("XDG_DATA_HOME", xdg)
	t.Setenv("GYMPRO_PROFILE", "")

	got := DBPath()
	want := filepath.Join(xdg, appFolderName, "gympro.db")
	if got != want {
		t.Fatalf("DBPath() = %q, want %q", got, want)
	}
	if filepath.IsAbs(got) == false {
		t.Fatalf("DBPath() must be absolute, got %q", got)
	}
}

func TestDBPathKeepsWindowsRoamingBehaviour(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", appData)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("GYMPRO_PROFILE", "")

	got := DBPath()
	want := filepath.Join(appData, appFolderName, "gympro.db")
	if got != want {
		t.Fatalf("DBPath() = %q, want %q", got, want)
	}
}

func TestMigrateLegacyRelativeDirCopiesOldDatabase(t *testing.T) {
	work := t.TempDir()
	xdg := t.TempDir()
	t.Chdir(work)
	t.Setenv("APPDATA", "")
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("XDG_DATA_HOME", xdg)
	t.Setenv("GYMPRO_PROFILE", "")

	legacyDir := filepath.Join(work, identifier)
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "gympro.db"), []byte("legacy-db"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := AppDataDir()
	want := filepath.Join(xdg, appFolderName)
	if got != want {
		t.Fatalf("AppDataDir() = %q, want %q", got, want)
	}
	data, err := os.ReadFile(filepath.Join(want, "gympro.db"))
	if err != nil {
		t.Fatalf("legacy DB was not migrated: %v", err)
	}
	if string(data) != "legacy-db" {
		t.Fatalf("migrated content = %q", data)
	}
}

func TestAppDataDirMigratesIdentifierFolderToAppName(t *testing.T) {
	xdg := t.TempDir()
	t.Chdir(t.TempDir())
	t.Setenv("APPDATA", "")
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("XDG_DATA_HOME", xdg)
	t.Setenv("GYMPRO_PROFILE", "")

	legacyDir := filepath.Join(xdg, identifier)
	if err := os.MkdirAll(filepath.Join(legacyDir, "whatsapp_auth"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "gympro.db"), []byte("db-viejo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "whatsapp_auth", "session"), []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := AppDataDir()
	want := filepath.Join(xdg, appFolderName)
	if got != want {
		t.Fatalf("AppDataDir() = %q, want %q", got, want)
	}
	if data, err := os.ReadFile(filepath.Join(want, "gympro.db")); err != nil || string(data) != "db-viejo" {
		t.Fatalf("DB no migrada: data=%q err=%v", data, err)
	}
	if _, err := os.Stat(filepath.Join(want, "whatsapp_auth", "session")); err != nil {
		t.Fatalf("whatsapp_auth no migrado: %v", err)
	}
	if _, err := os.Stat(legacyDir); !os.IsNotExist(err) {
		t.Fatalf("la carpeta legacy debería haberse movido; err=%v", err)
	}
}

func TestLogsDirUsesAppName(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("XDG_DATA_HOME", xdg)
	if got, want := LogsDir(), filepath.Join(xdg, appFolderName); got != want {
		t.Fatalf("LogsDir() = %q, want %q", got, want)
	}
}
