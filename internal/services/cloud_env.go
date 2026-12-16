package services

import (
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine"
)

const (
	envWorkerURL = "GYMPRO_D1_WORKER_URL"
	envSyncKey   = "GYMPRO_D1_SYNC_KEY"
)

// SeedConnectionFromEnv configura la conexión D1 en un equipo nuevo a partir
// de las variables de entorno (.env) o, si no están, de las credenciales
// embebidas en el binario al compilar (build/*/Taskfile.yml inyecta
// main.DefaultD1WorkerURL y main.DefaultD1SyncKey desde el .env del repo).
// Así una instalación nueva queda conectada sin configurar nada a mano.
//
// Sólo escribe si la conexión está vacía: una conexión guardada desde la UI
// (o rotada a mano) nunca se pisa en el arranque. No valida contra /hello para
// que la app pueda abrir sin red; la prueba de conexión sigue en la UI.
func SeedConnectionFromEnv(database *sql.DB, defaultWorkerURL, defaultSyncKey string) error {
	workerURL := strings.TrimRight(strings.TrimSpace(os.Getenv(envWorkerURL)), "/")
	key := strings.TrimSpace(os.Getenv(envSyncKey))
	if workerURL == "" || key == "" {
		workerURL = strings.TrimRight(strings.TrimSpace(defaultWorkerURL), "/")
		key = strings.TrimSpace(defaultSyncKey)
	}
	if workerURL == "" || key == "" {
		log.Println("ℹ️ Sin GYMPRO_D1_* en .env ni embebidas en el build; conexión D1 pendiente de configurar desde la UI")
		return nil
	}
	if !strings.HasPrefix(workerURL, "https://") && !strings.HasPrefix(workerURL, "http://") {
		log.Printf("⚠️ %s no es una URL http(s); se ignora", envWorkerURL)
		return nil
	}

	cfg, err := syncengine.ReadConfig(database)
	if err != nil {
		return err
	}
	if cfg != nil && strings.TrimSpace(cfg.WorkerURL) != "" && strings.TrimSpace(cfg.SchoolKey) != "" {
		return nil
	}
	if cfg == nil {
		cfg = &syncengine.Config{}
	}
	firstConnect := strings.TrimSpace(cfg.WorkerURL) == "" && strings.TrimSpace(cfg.SchoolKey) == ""
	cfg.WorkerURL = workerURL
	cfg.SchoolKey = key
	if strings.TrimSpace(cfg.DeviceID) == "" {
		cfg.DeviceID = syncengine.GenerateDeviceID()
	}
	// En la primera conexión la nube manda: los datos se migraron a D1 desde
	// Turso y la copia local es un subconjunto más antiguo. Si no se adelanta
	// el cursor de push, el primer sync subiría todas las filas locales
	// (updated_at > 1970) y revertiría lo migrado. Se adelanta a "ahora":
	// las filas que se creen o editen después sí viajan.
	if firstConnect && cfg.LastPushSync == nil {
		now := time.Now().UTC().Format("2006-01-02 15:04:05")
		cfg.LastPushSync = &now
		log.Println("ℹ️ Primera conexión: la nube es la fuente autoritativa (no se suben las filas locales existentes)")
	}
	if err := syncengine.WriteConfig(database, cfg); err != nil {
		return err
	}
	log.Println("✅ Nube D1 configurada automáticamente:", workerURL)
	return nil
}
