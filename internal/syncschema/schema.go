// Package syncschema es la mitad de GymPro del contrato de sincronización:
// el manifiesto de tablas que consume el motor genérico del kit
// (github.com/Keimer92/Compass-Go/kit-d1/go/syncengine). El worker de Cloudflare lee la proyección JSON que se
// genera desde aquí (cmd/gen-manifest), así que ambas mitades derivan de esta
// única fuente.
//
// GymPro no necesita las columnas computadas ni las claves de negocio de
// School Tracker: sus ids son TEXT generados con uuid.New() por la propia app,
// así que un id es globalmente único y equivale a la identidad en la nube.
// Por eso toda tabla es `replace` canónico por `id`, no se reservan bloques de
// ids (/ids) y no hay que reescribir FK al aplicar un pull.
package syncschema

import (
	"fmt"

	"github.com/Keimer92/Compass-Go/kit-d1/go/syncengine"
)

// tabla es la forma compacta de declarar una tabla sincronizable de GymPro:
// todas comparten PK ("id"), estrategia (replace) y el mismo patrón de
// columnas (todas las locales salvo sync_status, que es libro mayor
// por-dispositivo y no viaja).
type tabla struct {
	nombre string
	cols   []string
	// restaurada: la tabla se vacía al hacer "restaurar desde la nube".
	restaurada bool
}

// specs está en orden de payload/apply: los padres antes que los hijos para
// que un pull nunca deje filas huérfanas.
var specs = func() []syncengine.TableSpec {
	lista := []tabla{
		{"pricing_plans", []string{
			"id", "name", "price", "duration_days", "updated_at"}, true},
		{"roles", []string{
			"id", "name", "description", "permissions", "created_at",
			"is_system_role", "updated_at"}, true},
		{"categories", []string{
			"id", "name", "description", "created_at", "deleted_at",
			"updated_at"}, true},
		{"users", []string{
			"id", "username", "password_hash", "full_name", "role", "created_at",
			"updated_at", "is_active", "photo_url", "deleted_at"}, true},
		{"members", []string{
			"id", "full_name", "email", "phone", "sex", "fingerprint_id",
			"registration_date", "created_at", "updated_at", "is_active",
			"deleted_at", "last_payment_expiry_date"}, true},
		{"payments", []string{
			"id", "member_id", "user_id", "amount", "discount", "plan_name",
			"payment_date", "payment_method", "expiry_date", "created_at",
			"deleted_at", "weight", "updated_at"}, true},
		{"attendance", []string{
			"id", "member_id", "check_in", "deleted_at", "updated_at"}, true},
		{"products", []string{
			"id", "name", "description", "price", "cost", "stock", "min_stock",
			"barcode", "category", "image_url", "created_at", "updated_at",
			"deleted_at"}, true},
		{"sales", []string{
			"id", "user_id", "member_id", "total_amount", "discount",
			"payment_method", "date", "due_date", "status", "deleted_at",
			"updated_at"}, true},
		{"sale_items", []string{
			"id", "sale_id", "product_id", "quantity", "unit_price", "subtotal",
			"deleted_at", "updated_at"}, true},
		// El registro de auditoría no se restaura: es historia local de cada
		// dispositivo; se empuja para tenerla en la nube pero no se pisa.
		{"audit_logs", []string{
			"id", "user_id", "username", "action", "details", "entity_type",
			"entity_id", "created_at", "updated_at"}, false},
		// Configuración global de la app (acento, tema, recibo, recordatorios,
		// identidad, WhatsApp…) en una sola fila JSON. Es global: el dispositivo
		// que la toque la empuja y el resto la recibe al sincronizar.
		{"app_settings", []string{
			"id", "payload", "updated_at"}, true},
	}

	out := make([]syncengine.TableSpec, 0, len(lista))
	for _, t := range lista {
		out = append(out, syncengine.TableSpec{
			Name:     t.nombre,
			PK:       []string{"id"},
			Strategy: syncengine.StrategyReplace,
			Restored: t.restaurada,
			WireCols: t.cols,
		})
	}
	return out
}()

// excluidas documenta las tablas que NO viajan y por qué.
//
//	 user_fingerprints, fingerprint_templates: guardan el template biométrico
//	como BLOB. El motor serializa blobs a null (el contrato del kit es JSON),
//	así que empujarlas escribiría null en la nube y el pull devolvería una fila
//	sin template contra un NOT NULL local. Además la plantilla biométrica es
//	materia sensible y el lector va conectado a una sola máquina. Si algún día
//	se quieren entre dispositivos hace falta un códec base64 (columna TEXT local
//	+ wire) acordado con la caché de internal/biometric, no un parche al motor.
//
//	 settings: tabla legada que sólo se sembraba en el DDL; ni esta app ni la de
//	Tauri la leen ni escriben (los precios viven en pricing_plans). La
//	configuración global de la app viaja ahora en app_settings.
var excluidas = []string{"user_fingerprints", "fingerprint_templates", "settings"}

// New construye el registry validando el contrato.
func New() (*syncengine.Registry, error) {
	r, err := syncengine.NewRegistry(specs)
	if err != nil {
		return nil, fmt.Errorf("sync schema: %w", err)
	}
	return r, nil
}

// Must construye el registry o entra en pánico: un error de manifiesto es un
// bug de programación, no una condición de runtime.
func Must() *syncengine.Registry {
	r, err := New()
	if err != nil {
		panic(err)
	}
	return r
}

// Tables devuelve los nombres sincronizables en orden de payload/apply.
func Tables() []string { return Must().Tables() }

// Excluidas devuelve las tablas locales que no participan del sync.
func Excluidas() []string {
	out := make([]string, len(excluidas))
	copy(out, excluidas)
	return out
}
