package services

import (
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Keimer92/Compass-Go/kit-d1/go/syncengine"
)

const (
	envWorkerURL = "GYMPRO_D1_WORKER_URL"
	envSyncKey   = "GYMPRO_D1_SYNC_KEY"

	// Valores embebidos de la nube de GymPro. El binario de release viene
	// preconfigurado para que un equipo nuevo sincronice sin necesidad de un
	// .env: si no hay .env ni conexión guardada en d1_config, se usan estos.
	// Un .env (o una conexión guardada desde la UI) siempre tiene prioridad.
	defaultWorkerURL = "https://gympro-d1-sync.pedroluisnfc.workers.dev"
	defaultSyncKey   = "gym_7365aae35c252a5a15"
)

// SeedConnectionFromEnv deja la conexión D1 ya configurada en un equipo nuevo
// cuando el operador despliega un .env con las credenciales del Worker.
//
// Sólo escribe si la conexión está vacía: una conexión guardada desde la UI
// (o rotada a mano) nunca se pisa en el arranque. No valida contra /hello para
// que la app pueda abrir sin red; la prueba de conexión sigue en la UI.
func SeedConnectionFromEnv(database *sql.DB) error {
	// Preferencia: variable de entorno (un .env) > valor embebido. Así el
	// binario de release funciona en un equipo nuevo (sin .env) y un operador
	// sigue pudiendo apuntar a otra nube con un .env.
	fromEnv := true
	workerURL := strings.TrimRight(strings.TrimSpace(os.Getenv(envWorkerURL)), "/")
	if workerURL == "" {
		workerURL = defaultWorkerURL
		fromEnv = false
	}
	key := strings.TrimSpace(os.Getenv(envSyncKey))
	if key == "" {
		key = defaultSyncKey
		fromEnv = false
	}
	if workerURL == "" || key == "" {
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
	if fromEnv {
		log.Println("✅ Nube D1 configurada desde .env:", workerURL)
	} else {
		log.Println("✅ Nube D1 configurada con valores embebidos (release sin .env):", workerURL)
	}
	return nil
}
