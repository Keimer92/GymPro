package db

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"gympro/internal/syncschema"
)

// Contrato local del kit de sincronización (ver "Especificación del manifiesto
// de schema" en Compass Go UX/AGENTS.md). El motor genérico
// github.com/Keimer92/Compass-Go/kit-d1/go/syncengine sólo conoce SQL a través de este contrato, así que si la
// base local no lo cumple el sync se queda ciego:
//
//   - `updated_at` es EL ÚNICO orden que conoce el protocolo. Una fila con
//     updated_at NULL nunca pasa de `updated_at > cursor`, o sea: no se sube.
//   - Los borrados duros dejan un tombstone en `sync_pending_deletions` en la
//     MISMA transacción del DELETE (los borrados suaves de GymPro viajan como
//     columna `deleted_at` y no necesitan tombstone).
//   - `d1_config` guarda URL del worker, clave de conexión, device id, los dos
//     cursores y el freno de reintentos.
//
// El motor crea `sync_recent_pulls` él solo; el resto lo creamos aquí.

// syncUpdatedAt son las tablas sincronizables que nacieron sin updated_at.
// `desde` es la expresión de relleno: se usa el timestamp histórico más
// cercano a la fila, y CURRENT_TIMESTAMP como último recurso (un backfill NULL
// dejaría la fila fuera del sync para siempre).
var syncUpdatedAt = []struct {
	table string
	desde string
}{
	{"payments", "COALESCE(created_at, payment_date, CURRENT_TIMESTAMP)"},
	{"attendance", "COALESCE(check_in, CURRENT_TIMESTAMP)"},
	{"sales", "COALESCE(date, CURRENT_TIMESTAMP)"},
	{"sale_items", "COALESCE((SELECT s.date FROM sales s WHERE s.id = sale_items.sale_id), CURRENT_TIMESTAMP)"},
	{"audit_logs", "COALESCE(created_at, CURRENT_TIMESTAMP)"},
	{"categories", "COALESCE(created_at, CURRENT_TIMESTAMP)"},
	{"roles", "COALESCE(created_at, CURRENT_TIMESTAMP)"},
	{"pricing_plans", "CURRENT_TIMESTAMP"},
}

// syncStampTrigger: SQLite no admite DEFAULT CURRENT_TIMESTAMP en un
// ALTER TABLE ADD COLUMN (「Cannot add a column with non-constant default」),
// así que el valor por defecto de las inserciones futuras lo pone un disparador.
// Sin él, un INSERT de una tabla recién migrada dejaría updated_at NULL y esa
// fila no se subiría nunca, porque `updated_at > cursor` es NULL contra todo.
const syncStampTrigger = `
CREATE TRIGGER IF NOT EXISTS sync_$T_updated_at AFTER INSERT ON $T
WHEN NEW.updated_at IS NULL BEGIN
    UPDATE $T SET updated_at = CURRENT_TIMESTAMP WHERE rowid = NEW.rowid;
END`

// syncTablas son las tablas cuyo updated_at debe quedar en el formato canónico
// del protocolo (ver services.syncStamp): la lista la da el manifiesto, para
// que no exista un segundo inventario que mantener a mano.
func syncTablas() []string { return syncschema.Must().Tables() }

// normalizeUpdatedAt reescribe los sellos heredados del Rust
// ('2026-09-29T22:48:58.6809333Z') al formato de CURRENT_TIMESTAMP
// ('2026-09-29 22:48:58'): mismo instante, distinto orden lexicográfico. 'T'
// ordena después del espacio, así que una sola fila en RFC3339 hace que el
// cursor de push quede por encima de las filas canónicas más antiguas y esas
// filas no se suban nunca. created_at NO se toca: viaja como dato, no como
// orden.
const normalizeUpdatedAt = `
UPDATE "$T" SET updated_at = substr(updated_at, 1, 10) || ' ' || substr(updated_at, 12, 8)
WHERE typeof(updated_at) = 'text' AND LENGTH(updated_at) >= 19 AND substr(updated_at, 11, 1) = 'T'`

const d1InfraSQL = `
CREATE TABLE IF NOT EXISTS d1_config (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    worker_url TEXT NOT NULL DEFAULT '',
    school_key TEXT NOT NULL DEFAULT '',
    device_id TEXT NOT NULL DEFAULT '',
    last_sync TEXT,
    last_push_sync TEXT,
    -- Freno de reintentos del push: tras un fallo no se reintenta hasta esta
    -- hora, para no quemar la cuota diaria de D1 con una nube inalcanzable.
    push_fail_count INTEGER DEFAULT 0,
    push_retry_after TEXT,
    updated_at TEXT DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS sync_recent_pulls (
    tabla TEXT NOT NULL,
    pk TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    ts INTEGER NOT NULL,
    PRIMARY KEY (tabla, pk)
);

-- Los ids de GymPro son TEXT (uuid), no rowid INTEGER: la columna se declara
-- TEXT para que el tombstone viaje exacto.
CREATE TABLE IF NOT EXISTS sync_pending_deletions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tabla TEXT NOT NULL,
    registro_id TEXT NOT NULL,
    fecha_intento TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Solo si alguien activa /ids: GymPro genera sus ids con uuid, así que no los
-- reserva. La tabla existe para que el motor pueda escribir si se expone.
CREATE TABLE IF NOT EXISTS d1_id_blocks (
    tabla TEXT PRIMARY KEY,
    next_id INTEGER NOT NULL DEFAULT 0,
    end_id INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT DEFAULT (datetime('now'))
);
`

// ensureSyncContract aplica el contrato anterior a una base ya existente
// (gympro.db legado). Idempotente: las columnas se añaden sólo si faltan.
//
// Los nombres de tabla y las expresiones de relleno interpolados vienen de
// `syncUpdatedAt`, un literal de este archivo (nunca de entrada del usuario):
// es el mismo allowlist que usa el resto del paquete.
//
// DATETIME tiene afinidad NUMERIC, pero un 'YYYY-MM-DD HH:MM:SS' no es un
// número bien formado, así que el valor se guarda como TEXT: compara
// lexicográficamente igual que el TEXT del kit y coincide con las columnas
// updated_at que ya tenían members/products/users.
func ensureSyncContract(database *sql.DB) error {
	for _, m := range syncUpdatedAt {
		if hasColumn(database, m.table, "updated_at") {
			continue
		}
		if _, err := database.Exec(fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN updated_at DATETIME", m.table)); err != nil {
			return fmt.Errorf("migración updated_at en %s: %w", m.table, err)
		}
		if _, err := database.Exec(strings.ReplaceAll(syncStampTrigger, "$T", m.table)); err != nil {
			return fmt.Errorf("disparador updated_at en %s: %w", m.table, err)
		}
		res, err := database.Exec(fmt.Sprintf(
			"UPDATE %s SET updated_at = %s WHERE updated_at IS NULL", m.table, m.desde))
		if err != nil {
			return fmt.Errorf("relleno updated_at en %s: %w", m.table, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			log.Printf("✅ Migración sync: %s obtuvo updated_at (%d filas)", m.table, n)
		}
	}

	for _, tabla := range syncTablas() {
		if !hasColumn(database, tabla, "updated_at") {
			continue
		}
		q := strings.ReplaceAll(normalizeUpdatedAt, "$T", tabla)
		if res, err := database.Exec(q); err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				log.Printf("✅ Migración sync: %s normalizó %d updated_at del formato RFC3339 del Rust", tabla, n)
			}
		}
	}

	if _, err := database.Exec(d1InfraSQL); err != nil {
		return fmt.Errorf("tablas de sincronización: %w", err)
	}
	return nil
}
