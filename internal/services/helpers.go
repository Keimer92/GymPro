package services

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// FingerprintCache permite a los servicios de miembros actualizar la caché
// biométrica (implementada en la fase de biometría).
type FingerprintCache interface {
	UpdateCache(memberID string, fingerprintID *string)
}

type noopCache struct{}

func (noopCache) UpdateCache(string, *string) {}

var sharedCache FingerprintCache = noopCache{}

// SetFingerprintCache inyecta la caché real cuando la fase de biometría la crea.
func SetFingerprintCache(c FingerprintCache) { sharedCache = c }

func ptr[T any](v T) *T { return &v }

// syncStamp es el sello de `updated_at` que entiende el protocolo de
// sincronización del kit: 'YYYY-MM-DD HH:MM:SS' en UTC, idéntico a lo que
// produce CURRENT_TIMESTAMP. Es la única clave de orden que existe (filas y los
// dos cursores se comparan lexicográficamente), así que un sello en otro formato
// corrompe el sync: '…T…Z' ordena después de '… …' del mismo día y el cursor de
// push avanzaría por encima de las filas escritas en el formato canónico,
// dejándolas sin subir. `created_at` sí conserva el RFC3339 legado del Rust
// porque el frontend lo muestra tal cual y el protocolo nunca lo mira.
func syncStamp(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05")
}

func firstNonNullStr(vals ...*string) *string {
	for _, v := range vals {
		if v != nil {
			return v
		}
	}
	return nil
}

func derefOr(s *string, def string) string {
	if s == nil {
		return def
	}
	return *s
}

func derefOrF(f *float64, def float64) float64 {
	if f == nil {
		return def
	}
	return *f
}

func str(s sql.NullString) *string {
	if s.Valid {
		return &s.String
	}
	return nil
}

func nullStr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func nullF64(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *f, Valid: true}
}

func nullI64(i *int64) sql.NullInt64 {
	if i == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *i, Valid: true}
}

func f64p(f sql.NullFloat64) *float64 {
	if f.Valid {
		return &f.Float64
	}
	return nil
}

func i64p(i sql.NullInt64) *int64 {
	if i.Valid {
		return &i.Int64
	}
	return nil
}

func placeholders(vals []string) string {
	return strings.Repeat("?,", len(vals))[:len(vals)*2-1]
}

func argsOf(vals []string) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}

func ceilDiv(a, b int64) int64 {
	if b == 0 {
		return 0
	}
	q := a / b
	if a%b != 0 {
		q++
	}
	return q
}

func parsePermissions(jsonStr string) []string {
	var out []string
	// tolerante como serde_json().unwrap_or(vec![])
	if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func decodeBase64Flexible(s string) ([]byte, error) {
	if i := indexOfStr(s, "base64,"); i >= 0 {
		s = s[i+len("base64,"):]
	}
	s = strings.TrimSpace(s)
	if data, err := base64.StdEncoding.DecodeString(s); err == nil {
		return data, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

func indexOfStr(s, sub string) int {
	return strings.Index(s, sub)
}
