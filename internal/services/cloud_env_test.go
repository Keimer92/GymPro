package services_test

import (
	"testing"

	"gympro/internal/services"
	"github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine"
)

func TestSeedConnectionFromBuildDefaults(t *testing.T) {
	t.Setenv("GYMPRO_D1_WORKER_URL", "")
	t.Setenv("GYMPRO_D1_SYNC_KEY", "")
	db := openTestDB(t)

	if err := services.SeedConnectionFromEnv(db, "https://worker.example/", "clave-embebida"); err != nil {
		t.Fatalf("SeedConnectionFromEnv: %v", err)
	}

	cfg, err := syncengine.ReadConfig(db)
	if err != nil {
		t.Fatalf("ReadConfig: %v", err)
	}
	if cfg == nil {
		t.Fatal("no se guardó la configuración D1")
	}
	if cfg.WorkerURL != "https://worker.example" {
		t.Fatalf("WorkerURL = %q", cfg.WorkerURL)
	}
	if cfg.SchoolKey != "clave-embebida" {
		t.Fatalf("SchoolKey = %q", cfg.SchoolKey)
	}
	if cfg.DeviceID == "" {
		t.Fatal("DeviceID vacío")
	}
	if cfg.LastPushSync == nil {
		t.Fatal("la primera conexión debe adelantar LastPushSync para no subir filas locales")
	}

	// Una conexión ya guardada (p. ej. desde la UI) no se pisa al arrancar.
	if err := services.SeedConnectionFromEnv(db, "https://otra.example", "otra-clave"); err != nil {
		t.Fatalf("segundo SeedConnectionFromEnv: %v", err)
	}
	cfg, err = syncengine.ReadConfig(db)
	if err != nil {
		t.Fatalf("ReadConfig: %v", err)
	}
	if cfg.WorkerURL != "https://worker.example" || cfg.SchoolKey != "clave-embebida" {
		t.Fatalf("la conexión guardada fue sobrescrita: %q %q", cfg.WorkerURL, cfg.SchoolKey)
	}
}

func TestSeedConnectionPrefersEnvironmentOverDefaults(t *testing.T) {
	t.Setenv("GYMPRO_D1_WORKER_URL", "https://env.example")
	t.Setenv("GYMPRO_D1_SYNC_KEY", "clave-env")
	db := openTestDB(t)

	if err := services.SeedConnectionFromEnv(db, "https://build.example", "clave-build"); err != nil {
		t.Fatalf("SeedConnectionFromEnv: %v", err)
	}
	cfg, err := syncengine.ReadConfig(db)
	if err != nil {
		t.Fatalf("ReadConfig: %v", err)
	}
	if cfg == nil || cfg.WorkerURL != "https://env.example" || cfg.SchoolKey != "clave-env" {
		t.Fatalf("se esperaba la conexión del entorno, got %+v", cfg)
	}
}
