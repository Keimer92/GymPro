package services_test

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"testing"
	"time"

	"gympro/internal/models"
	"gympro/internal/services"
)

// rustRFC3339 es el formato que Utc::now().to_rfc3339() guardaba en la BD real,
// p.ej. "2026-09-29T22:48:58.6809333Z" y "2026-03-19T18:08:15Z".
var rustRFC3339 = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`)

// sqliteTimestamp es el texto de CURRENT_TIMESTAMP (UTC, con precisión de
// segundos); Rust lo usaba tal cual en products.created_at y sales.date.
var sqliteTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$`)

func rawColumn(t *testing.T, database *sql.DB, query, id string) string {
	t.Helper()
	var got sql.NullString
	if err := database.QueryRow(query, id).Scan(&got); err != nil {
		t.Fatalf("leyendo crudo %q: %v", query, err)
	}
	return got.String
}

func jsonField(t *testing.T, value any, key string) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	s, _ := fields[key].(string)
	return s
}

// El contrato con el frontend es el TEXTO crudo de la columna. Las columnas
// declaradas DATETIME las devuelve modernc.org/sqlite como time.Time, y
// database/sql las reformatearía con desplazamiento de zona; los SELECT usan
// CAST(... AS TEXT) para entregarlas sin tocar.
func TestServicesReturnStoredDateTextVerbatim(t *testing.T) {
	database := openTestDB(t)
	today := time.Now().Format("2006-01-02")

	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)
	products := services.NewProductService(database)
	sales := services.NewSaleService(database)
	users := services.NewUserService(database)

	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Fecha Cruda", RegistrationDate: today})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 10, PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 7,
	})
	if err != nil {
		t.Fatal(err)
	}
	product, err := products.CreateProduct(models.CreateProductDto{Name: "Fecha", Price: 1, Stock: 1})
	if err != nil {
		t.Fatal(err)
	}
	sale, err := sales.ProcessSale(models.CreateSaleDto{
		Items: []models.CreateSaleItemDto{{ProductID: product.ID, Quantity: 1, PriceAtSale: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	fresh := []struct {
		name    string
		id      string
		query   string
		value   any
		key     string
		pattern *regexp.Regexp
	}{
		{"member", member.ID, "SELECT CAST(created_at AS TEXT) FROM members WHERE id = ?", member, "created_at", rustRFC3339},
		{"payment", payment.ID, "SELECT CAST(created_at AS TEXT) FROM payments WHERE id = ?", payment, "created_at", rustRFC3339},
		{"product", product.ID, "SELECT CAST(created_at AS TEXT) FROM products WHERE id = ?", product, "created_at", sqliteTimestamp},
		{"sale", sale.ID, "SELECT CAST(date AS TEXT) FROM sales WHERE id = ?", sale, "date", sqliteTimestamp},
	}
	for _, c := range fresh {
		stored := rawColumn(t, database, c.query, c.id)
		if got := jsonField(t, c.value, c.key); got != stored {
			t.Errorf("%s.%s = %q, en BD %q", c.name, c.key, got, stored)
		}
		if !c.pattern.MatchString(stored) {
			t.Errorf("%s: timestamp generado %q no coincide con el formato esperado %s", c.name, stored, c.pattern)
		}
	}

	// Fila legada con formato espacio (las había por imports antiguos): debe
	// salir idéntica, sin reformatteo ni corrimiento de zona horaria.
	const legacy = "2026-01-02 03:04:05"
	if _, err := database.Exec(
		`INSERT INTO members (id, full_name, registration_date, created_at, updated_at, is_active, sync_status)
         VALUES ('legacy-1','Legado','2026-01-02', ?, ?, 1, 'synced')`, legacy, legacy); err != nil {
		t.Fatal(err)
	}
	loaded, err := members.GetMember("legacy-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonField(t, loaded, "created_at"); got != legacy {
		t.Errorf("member legado: created_at = %q, se esperaba %q", got, legacy)
	}

	list, err := members.GetMembers()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range list {
		stored := rawColumn(t, database, "SELECT CAST(created_at AS TEXT) FROM members WHERE id = ?", item.ID)
		if got := jsonField(t, item, "created_at"); got != stored {
			t.Errorf("GetMembers %s: created_at = %q, en BD %q", item.ID, got, stored)
		}
	}

	userList, err := users.GetUsers()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range userList {
		stored := rawColumn(t, database, "SELECT CAST(created_at AS TEXT) FROM users WHERE id = ?", u.ID)
		if got := jsonField(t, u, "created_at"); got != stored {
			t.Errorf("GetUsers %s: created_at = %q, en BD %q", u.ID, got, stored)
		}
	}
}
