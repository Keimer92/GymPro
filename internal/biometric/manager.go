// Package biometric es el manager de captura/coincidencia sobre el FFI de
// digitalpersona: caché de plantillas de miembros, identificación de socios,
// verificación de personal y escaneo de fondo con eventos.
package biometric

import (
	"database/sql"
	"encoding/base64"
	"sync"
	"sync/atomic"

	"gympro/internal/apperr"
	"gympro/internal/digitalpersona"
)

// Emit publica eventos backend → frontend (la inyecta apis.go; nil = sin UI).
type Emit func(name string, data any)

type cachedFingerprint struct {
	memberID string
	fmd      []byte
}

// SensorState es el estado real del lector, derivado del escaneo de fondo.
type SensorState string

const (
	SensorStarting     SensorState = "starting"
	SensorConnected    SensorState = "connected"
	SensorDisconnected SensorState = "disconnected"
	SensorUnavailable  SensorState = "unavailable"
)

// SensorStatus viaja al frontend (mapa JSON) y alimenta el indicador de sensor.
type SensorStatus struct {
	State   string `json:"state"`
	Message string `json:"message"`
	Readers int    `json:"readers"`
}

// Manager es único por proceso (Shared): el estado de escucha y la caché
// deben ser los mismos para attendance y para BiometricService.
type Manager struct {
	db *sql.DB

	mu   sync.Mutex
	emit Emit

	sensor SensorStatus

	cache       []cachedFingerprint
	cacheLoaded bool

	shouldStop    atomic.Bool
	isListening   atomic.Bool
	listeningGate sync.Mutex
}

var (
	sharedOnce sync.Once
	shared     *Manager
)

// Shared devuelve el manager global; la primera llamada con db fija la base.
func Shared(db *sql.DB) *Manager {
	sharedOnce.Do(func() { shared = New(db) })
	return shared
}

func New(db *sql.DB) *Manager {
	return &Manager{
		db:     db,
		sensor: SensorStatus{State: string(SensorStarting), Message: "Iniciando sensor de huellas..."},
	}
}

// Status devuelve el último estado conocido del lector.
func (m *Manager) Status() SensorStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sensor
}

// setSensor actualiza el estado y lo publica al frontend solo si cambió, para
// que el indicador deje de mentir cuando el lector se desconecta.
func (m *Manager) setSensor(state SensorState, message string, readers int) {
	next := SensorStatus{State: string(state), Message: message, Readers: readers}
	m.mu.Lock()
	prev := m.sensor
	m.sensor = next
	emit := m.emit
	m.mu.Unlock()
	if prev != next && emit != nil {
		emit("fingerprint-sensor-status", next)
	}
}

// SetEmitter acepta un func anónimo para que whatsapp.Emit (tipo nominado)
// sea asignable sin conversión en el wiring de apis.go.
func (m *Manager) SetEmitter(f func(name string, data any)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emit = Emit(f)
}

func (m *Manager) emitter() Emit {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.emit
}

// ReloadCache replica reload_fingerprint_cache de Rust (state.rs):
// fingerprint_templates en FMD; si una plantilla pesa >2048 se compacta y se
// persiste la versión FMD. Si la tabla queda vacía, se migra desde
// members.fingerprint_id (base64 legacy) alimentando la misma tabla.
func (m *Manager) ReloadCache() (int, error) {
	rows, err := m.db.Query(
		"SELECT member_id, template_data FROM fingerprint_templates WHERE sync_status IS NULL OR sync_status != 'deleted'")
	if err != nil {
		return 0, apperr.Database(err)
	}
	type tmplRow struct {
		memberID string
		data     []byte
	}
	var found []tmplRow
	for rows.Next() {
		var r tmplRow
		if err := rows.Scan(&r.memberID, &r.data); err != nil {
			rows.Close()
			return 0, apperr.Database(err)
		}
		found = append(found, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, apperr.Database(err)
	}

	cache := make([]cachedFingerprint, 0, len(found))
	for _, r := range found {
		data := r.data
		if len(data) > 2048 {
			if fmd, err := digitalpersona.CreateFmdFromFid(data); err == nil {
				data = fmd
				// Sin loggear bytes: solo persiste la compactación si funciona.
				_, _ = m.db.Exec(
					"UPDATE fingerprint_templates SET template_data = ? WHERE member_id = ?",
					data, r.memberID)
			}
		}
		cache = append(cache, cachedFingerprint{memberID: r.memberID, fmd: data})
	}

	if len(cache) == 0 {
		mrows, err := m.db.Query(
			"SELECT id, fingerprint_id FROM members WHERE fingerprint_id IS NOT NULL AND deleted_at IS NULL")
		if err != nil {
			return 0, apperr.Database(err)
		}
		type legacyRow struct {
			id  string
			b64 sql.NullString
		}
		var legacy []legacyRow
		for mrows.Next() {
			var r legacyRow
			if err := mrows.Scan(&r.id, &r.b64); err != nil {
				mrows.Close()
				return 0, apperr.Database(err)
			}
			legacy = append(legacy, r)
		}
		mrows.Close()
		if err := mrows.Err(); err != nil {
			return 0, apperr.Database(err)
		}

		for _, r := range legacy {
			if !r.b64.Valid {
				continue
			}
			decoded, err := base64.StdEncoding.DecodeString(r.b64.String)
			if err != nil {
				continue
			}
			fmd := decoded
			if len(decoded) >= 1000 {
				converted, err := digitalpersona.CreateFmdFromFid(decoded)
				if err != nil {
					continue
				}
				fmd = converted
			}
			_, _ = m.db.Exec(
				`INSERT OR REPLACE INTO fingerprint_templates (member_id, template_data, updated_at, sync_status)
                 VALUES (?, ?, CURRENT_TIMESTAMP, 'pending')`,
				r.id, fmd)
			cache = append(cache, cachedFingerprint{memberID: r.id, fmd: fmd})
		}
	}

	m.mu.Lock()
	m.cache = cache
	m.cacheLoaded = true
	m.mu.Unlock()
	return len(cache), nil
}

// InvalidateCache fuerza el recargo en la próxima identificación (turso sync
// o registros nuevos).
func (m *Manager) InvalidateCache() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cacheLoaded = false
}

func (m *Manager) ensureCache() ([]cachedFingerprint, error) {
	m.mu.Lock()
	loaded, cache := m.cacheLoaded, m.cache
	m.mu.Unlock()
	if !loaded {
		if _, err := m.ReloadCache(); err != nil {
			return nil, err
		}
		m.mu.Lock()
		loaded, cache = m.cacheLoaded, m.cache
		m.mu.Unlock()
	}
	return cache, nil
}

// pickBestMember replica la selección de Rust: mínima disimilitud entre todas
// las plantillas comparables, aceptada solo por debajo del umbral FAR 1/100k.
// scoreFn devuelve (score, ok) para cada plantilla cacheada.
func pickBestMember(cache []cachedFingerprint, scoreFn func(fmd []byte) (uint32, bool)) (string, bool) {
	bestID := ""
	bestScore := uint32(0)
	found := false
	for _, e := range cache {
		score, ok := scoreFn(e.fmd)
		if !ok {
			continue
		}
		if !found || score < bestScore {
			bestID, bestScore, found = e.memberID, score, true
		}
	}
	if !found || !digitalpersona.IsMatch(bestScore) {
		return "", false
	}
	return bestID, true
}

// Identify implementa services.BiometricMatcher: socio dueño de la huella o
// ("", false). Los textos de error son los de process_fingerprint_attendance.
func (m *Manager) Identify(templateBase64 string) (string, bool, error) {
	probeFid, err := base64.StdEncoding.DecodeString(templateBase64)
	if err != nil {
		return "", false, apperr.Validation("Error decodificando huella capturada")
	}
	probeFmd, err := digitalpersona.CreateFmdFromFid(probeFid)
	if err != nil {
		return "", false, apperr.Validation("Error procesando huella: %v", err)
	}
	cache, err := m.ensureCache()
	if err != nil {
		return "", false, err
	}

	memberID, ok := pickBestMember(cache, func(fmd []byte) (uint32, bool) {
		score, err := digitalpersona.CompareFmdsScore(probeFmd, fmd)
		return score, err == nil
	})
	return memberID, ok, nil
}

// VerifyUserFingerprint replica verify_fingerprint (comandos biometrics.rs)
// contra user_fingerprints (personal/admin), con el atajo de tamaño
// <1000 bytes == "ya es FMD" del original.
func (m *Manager) VerifyUserFingerprint(templateBase64 string) (string, bool, error) {
	inputBytes, err := base64.StdEncoding.DecodeString(templateBase64)
	if err != nil {
		return "", false, apperr.Biometric("Invalid base64 template: %v", err)
	}
	inputFmd := inputBytes
	if len(inputBytes) >= 1000 {
		converted, err := digitalpersona.CreateFmdFromFid(inputBytes)
		if err != nil {
			return "", false, apperr.Biometric("Error procesando huella entrante: %v", err)
		}
		inputFmd = converted
	}

	rows, err := m.db.Query(`
        SELECT user_id, template_data
        FROM user_fingerprints
        WHERE sync_status IS NULL OR sync_status != 'deleted'`)
	if err != nil {
		return "", false, apperr.Database(err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID string
		var stored []byte
		if err := rows.Scan(&userID, &stored); err != nil {
			return "", false, apperr.Database(err)
		}
		storedFmd := stored
		if len(stored) >= 1000 {
			converted, err := digitalpersona.CreateFmdFromFid(stored)
			if err != nil {
				// Rust: continue (plantilla corrupta no rompe la barrida).
				continue
			}
			storedFmd = converted
		}
		matched, err := digitalpersona.CompareFmds(inputFmd, storedFmd)
		if err == nil && matched {
			return userID, true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return "", false, apperr.Database(err)
	}
	return "", false, nil
}
