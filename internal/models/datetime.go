package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// DateTime representa las columnas con decltype DATETIME conservando el texto
// crudo de SQLite. El backend Tauri devolvía ese texto tal cual (sqlx no lo
// parsea porque los modelos Rust lo tipan como String); el driver modernc sí lo
// convierte a time.Time, y database/sql lo reformatearía en RFC3339 UTC,
// cambiando el contrato JSON que consume el frontend.
type DateTime struct {
	String string
	Valid  bool
}

func DateTimeOf(value string) DateTime {
	return DateTime{String: value, Valid: value != ""}
}

func NullableDateTime(value *string) DateTime {
	if value == nil {
		return DateTime{}
	}
	return DateTime{String: *value, Valid: true}
}

func (d DateTime) Ptr() *string {
	if !d.Valid {
		return nil
	}
	value := d.String
	return &value
}

func (d *DateTime) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		d.String, d.Valid = "", false
	case string:
		d.String, d.Valid = v, true
	case []byte:
		d.String, d.Valid = string(v), true
	case time.Time:
		d.String, d.Valid = formatSQLite(v), true
	default:
		return fmt.Errorf("no se puede escanear %T en DateTime", src)
	}
	return nil
}

func (d DateTime) Value() (driver.Value, error) {
	if !d.Valid {
		return nil, nil
	}
	return d.String, nil
}

func (d DateTime) MarshalJSON() ([]byte, error) {
	if !d.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(d.String)
}

func (d *DateTime) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		d.String, d.Valid = "", false
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	d.String, d.Valid = s, s != ""
	return nil
}

func formatSQLite(t time.Time) string {
	if t.Nanosecond() == 0 {
		return t.Format("2006-01-02 15:04:05")
	}
	return strings.TrimRight(strings.TrimRight(t.Format("2006-01-02 15:04:05.000000000"), "0"), ".")
}
