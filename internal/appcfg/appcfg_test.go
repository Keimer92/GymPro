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
	want := filepath.Join(xdg, identifier, "gympro.db")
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
	want := filepath.Join(appData, identifier, "gympro.db")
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
	want := filepath.Join(xdg, identifier)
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
