package services

import (
	"database/sql"
	"strings"

	"gympro/internal/apperr"
	"gympro/internal/syncschema"
	"gympro/internal/whatsapp"

	"synckit/syncengine"
)

// CloudService es la superficie de sincronización con la nube: el motor
// genérico del kit (synckit/syncengine) contra el Worker + D1 propios de GymPro.
//
// No hay cliente de Turso ni libSQL: el contrato es el del kit
// (POST /hello /push /pull /stats /reset con header X-Sync-Key-style), y la
// configuración vive en la base local (`d1_config`), no en el localStorage,
// para que un mismo equipo pueda resetear la app sin perder la conexión.
type CloudService struct {
	db   *sql.DB
	reg  *syncengine.Registry
	emit syncengine.Emitter
}

func NewCloudService(database *sql.DB, emit whatsapp.Emit) *CloudService {
	return &CloudService{
		db:   database,
		reg:  syncschema.Must(),
		emit: syncengine.Emitter(emit),
	}
}

// CloudStatus es lo que la UI necesita para hablar de la nube sin conocer el
// motor. La clave de conexión NUNCA se devuelve: sólo dice si está puesta.
type CloudStatus struct {
	Configured     bool     `json:"configured"`
	WorkerURL      string   `json:"workerUrl"`
	DeviceID       string   `json:"deviceId"`
	LastSync       *string  `json:"lastSync"`
	LastPushSync   *string  `json:"lastPushSync"`
	PendingRows    int64    `json:"pendingRows"`
	PendingDeletes int64    `json:"pendingDeletes"`
	Brake          string   `json:"brake"`
	Tables         []string `json:"tables"`
}

func (s *CloudService) client() (*syncengine.Client, *syncengine.Config, error) {
	cfg, err := syncengine.ReadConfig(s.db)
	if err != nil {
		return nil, nil, apperr.Database(err)
	}
	if cfg == nil || strings.TrimSpace(cfg.WorkerURL) == "" || strings.TrimSpace(cfg.SchoolKey) == "" {
		return nil, nil, apperr.Validation("La nube no está configurada")
	}
	return syncengine.NewClient(cfg.WorkerURL, cfg.SchoolKey), cfg, nil
}

// GetStatus resume el estado local del sync.
func (s *CloudService) GetStatus() (*CloudStatus, error) {
	cfg, err := syncengine.ReadConfig(s.db)
	if err != nil {
		return nil, apperr.Database(err)
	}
	out := &CloudStatus{Tables: s.reg.Tables()}
	if cfg == nil {
		return out, nil
	}
	out.WorkerURL = cfg.WorkerURL
	out.DeviceID = cfg.DeviceID
	out.LastSync = cfg.LastSync
	out.LastPushSync = cfg.LastPushSync
	out.Configured = strings.TrimSpace(cfg.WorkerURL) != "" && strings.TrimSpace(cfg.SchoolKey) != ""

	cursor := "1970-01-01 00:00:00"
	if cfg.LastPushSync != nil {
		cursor = *cfg.LastPushSync
	}
	// Conteo de cambios locales pendientes: filas estrictamente más nuevas que
	// el cursor de push (lo mismo que el motor va a subir).
	for _, tabla := range s.reg.Tables() {
		var n int64
		// El nombre de tabla viene del manifiesto validado, nunca del usuario.
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM "`+tabla+`" WHERE updated_at > ?`, cursor).Scan(&n); err == nil {
			out.PendingRows += n
		}
	}
	if err := s.db.QueryRow("SELECT COUNT(*) FROM sync_pending_deletions").Scan(&out.PendingDeletes); err != nil {
		out.PendingDeletes = 0
	}
	if espera, frenado := syncengine.PushEnEspera(s.db); frenado {
		out.Brake = espera
	}
	return out, nil
}

// SaveConnection valida credenciales contra el worker (/hello) y las guarda.
// El device id se genera la primera vez: es la identidad del dispositivo ante
// el protocolo (anti-eco), así que debe sobrevivir a los resets de config… pero
// NO a un "restaurar desde la nube", que lo regenera.
func (s *CloudService) SaveConnection(workerURL string, key string) (*CloudStatus, error) {
	workerURL = strings.TrimRight(strings.TrimSpace(workerURL), "/")
	key = strings.TrimSpace(key)
	if workerURL == "" || key == "" {
		return nil, apperr.Validation("URL del worker y clave de conexión son requeridos")
	}
	if !strings.HasPrefix(workerURL, "https://") && !strings.HasPrefix(workerURL, "http://") {
		return nil, apperr.Validation("La URL debe empezar por http:// o https://")
	}

	// Antes de persistir: si el worker no responde, la config vieja se queda.
	if _, err := syncengine.NewClient(workerURL, key).Post("/hello", map[string]any{}); err != nil {
		return nil, apperr.InternalText("No se pudo conectar: " + err.Error())
	}

	cfg, err := syncengine.ReadConfig(s.db)
	if err != nil {
		return nil, apperr.Database(err)
	}
	if cfg == nil {
		cfg = &syncengine.Config{}
	}
	cfg.WorkerURL = workerURL
	cfg.SchoolKey = key
	if strings.TrimSpace(cfg.DeviceID) == "" {
		cfg.DeviceID = syncengine.GenerateDeviceID()
	}
	// Credenciales nuevas = otro namespace: los cursores viejos no aplican.
	cfg.LastSync = nil
	cfg.LastPushSync = nil
	if err := syncengine.WriteConfig(s.db, cfg); err != nil {
		return nil, apperr.Database(err)
	}

	return s.GetStatus()
}

// TestConnection prueba unas credenciales dadas sin tocar la configuración
// guardada (la UI las prueba antes de guardarlas).
func (s *CloudService) TestConnection(workerURL string, key string) (map[string]any, error) {
	if strings.TrimSpace(workerURL) == "" || strings.TrimSpace(key) == "" {
		return nil, apperr.Validation("URL del worker y clave de conexión son requeridos")
	}
	resp, err := syncengine.NewClient(workerURL, key).Post("/hello", map[string]any{})
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	return resp, nil
}

// ClearConnection borra la configuración de nube del dispositivo. No toca los
// datos locales ni la nube.
func (s *CloudService) ClearConnection() error {
	cfg, err := syncengine.ReadConfig(s.db)
	if err != nil {
		return apperr.Database(err)
	}
	if cfg == nil {
		return nil
	}
	cfg.WorkerURL = ""
	cfg.SchoolKey = ""
	cfg.LastSync = nil
	cfg.LastPushSync = nil
	return apperr.Database(syncengine.WriteConfig(s.db, cfg))
}

// SyncNow es el botón manual: empuja los cambios locales y trae los de la nube.
// Force=true porque lo pidió el usuario, aunque el freno de reintentos esté
// armado (los disparos automáticos usan SyncAuto, que respeta el freno).
func (s *CloudService) SyncNow(full *bool) (*syncengine.Result, error) {
	return s.sync(syncengine.Options{Source: "manual", Full: full != nil && *full, Force: true})
}

// SyncAuto es el tick de fondo (arranque + intervalo).
func (s *CloudService) SyncAuto() (*syncengine.Result, error) {
	return s.sync(syncengine.Options{Source: "auto"})
}

func (s *CloudService) sync(opts syncengine.Options) (*syncengine.Result, error) {
	client, _, err := s.client()
	if err != nil {
		return nil, err
	}
	res, err := syncengine.SyncAll(s.reg, s.db, client, opts, s.emit)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	s.emit("data-updated", map[string]any{"source": "sync", "synced": res.OK})
	return res, nil
}

// RestoreFromCloud es la operación autoritativa: reemplaza los datos locales por
// los de la nube (dispositivo nuevo o recuperación). Destruye lo local.
func (s *CloudService) RestoreFromCloud() (map[string]any, error) {
	client, _, err := s.client()
	if err != nil {
		return nil, err
	}
	res, err := syncengine.RestoreFromCloud(s.reg, s.db, client, s.emit)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	s.emit("data-updated", map[string]any{"source": "restore"})
	return res, nil
}

// ResetLocalDatabase vacía los datos sincronizables de este equipo conservando
// el admin fijo, las categorías del sistema y la conexión (`d1_config`). Es la
// contraparte local de WipeRemote/ResetRemote: se usa para volver a poblar la
// nube desde cero o para limpiar antes de un RestoreFromCloud.
func (s *CloudService) ResetLocalDatabase() error {
	for _, tabla := range s.reg.Tables() {
		query := `DELETE FROM "` + tabla + `"`
		switch tabla {
		case "users":
			query = `DELETE FROM users WHERE id != '` + fixedAdminID + `'`
		case "categories":
			query = `DELETE FROM categories WHERE id NOT IN ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222')`
		}
		if _, err := s.db.Exec(query); err != nil {
			return apperr.Database(err)
		}
	}
	// Los tombstones viejos borrarían en la nube filas que ya no existen local:
	// después de un reset local se sube todo de nuevo, así que se descartan.
	if _, err := s.db.Exec("DELETE FROM sync_pending_deletions"); err != nil {
		return apperr.Database(err)
	}
	return nil
}

// WipeRemote vacía la nube de este namespace conservando lo local.
func (s *CloudService) WipeRemote() (map[string]any, error) {
	client, _, err := s.client()
	if err != nil {
		return nil, err
	}
	res, err := syncengine.WipeRemote(s.reg, s.db, client)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	return res, nil
}

// ResetRemote borra el namespace en la nube (deja los tombstones locales).
func (s *CloudService) ResetRemote() (map[string]any, error) {
	client, _, err := s.client()
	if err != nil {
		return nil, err
	}
	res, err := syncengine.ResetRemote(s.db, client)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	return res, nil
}

// RemoteStats devuelve el conteo de filas que hay en la nube (diagnóstico).
func (s *CloudService) RemoteStats() (map[string]any, error) {
	client, _, err := s.client()
	if err != nil {
		return nil, err
	}
	res, err := syncengine.RemoteStats(client)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	return res, nil
}

// LocalCounts resume cuántas filas sincronizables hay en este equipo.
func (s *CloudService) LocalCounts() (map[string]int64, error) {
	out := map[string]int64{}
	for _, tabla := range s.reg.Tables() {
		var n int64
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM "` + tabla + `"`).Scan(&n); err != nil {
			return nil, apperr.Database(err)
		}
		out[tabla] = n
	}
	return out, nil
}
