package services_test

import (
	"database/sql"
	"encoding/json"
	_ "modernc.org/sqlite"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gympro/internal/db"
	"gympro/internal/models"
	"gympro/internal/services"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "gympro-test.db"))
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := db.InitDB(database); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

// jsonKeys devuelve las claves de primer nivel del JSON de v.
func jsonKeys(t *testing.T, v any) []string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	return keys
}

func hasKey(keys []string, want string) bool {
	for _, k := range keys {
		if k == want {
			return true
		}
	}
	return false
}

func hasCamelCase(keys []string) string {
	for _, k := range keys {
		if strings.Contains(k, "_") {
			continue
		}
		for _, r := range k {
			if r >= 'A' && r <= 'Z' {
				return k
			}
		}
	}
	return ""
}

func ptrTo[T any](v T) *T { return &v }

func formatPtr(v *string) string {
	if v == nil {
		return "<nil>"
	}
	return strconv.Quote(*v)
}

func TestLoginFixedAdmin(t *testing.T) {
	users := services.NewUserService(openTestDB(t))

	res, err := users.Login(models.LoginRequest{Username: "Admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if !res.PasswordNeedsSetup {
		t.Error("esperaba password_needs_setup=true con hash NULL")
	}
	if !hasKey(jsonKeys(t, res), "password_needs_setup") {
		t.Errorf("JSON sin password_needs_setup: %v", jsonKeys(t, res))
	}

	userJSON, _ := json.Marshal(res.User)
	var userMap map[string]any
	if err := json.Unmarshal(userJSON, &userMap); err != nil {
		t.Fatal(err)
	}
	if _, ok := userMap["password_hash"]; ok {
		t.Error("password_hash no debe serializarse")
	}
	for _, key := range []string{"full_name", "is_active", "sync_status", "photo_url"} {
		if _, ok := userMap[key]; !ok {
			t.Errorf("falta clave snake_case %q en User", key)
		}
	}

	if len(res.Permissions) == 0 {
		t.Error("admin debería traer permisos del rol")
	}

	// Comportamiento heredado de Rust: con hash NULL se ignora la contraseña enviada.
	noHash, err := users.Login(models.LoginRequest{Username: "Admin", Password: "mala"})
	if err != nil {
		t.Errorf("login sin hash: %v", err)
	} else if !noHash.PasswordNeedsSetup {
		t.Error("sin hash debe seguir pidiendo setup de contraseña")
	}
}

func TestMemberPaymentAttendanceFlow(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)
	attendance := services.NewAttendanceService(database)

	today := time.Now().Format("2006-01-02")

	member, err := members.RegisterMember(models.CreateMemberDto{
		FullName:         "Ana Test",
		Phone:            ptrTo("3001112233"),
		RegistrationDate: today,
	})
	if err != nil {
		t.Fatalf("register member: %v", err)
	}

	page, err := members.GetMembersPaginated(ptrTo[int64](1), nil, ptrTo("Ana"))
	if err != nil {
		t.Fatalf("members paginated: %v", err)
	}
	if page.Total != 1 || len(page.Members) != 1 {
		t.Fatalf("esperaba 1 miembro, total=%d len=%d", page.Total, len(page.Members))
	}
	if page.Members[0].HasFingerprint != 0 {
		t.Error("has_fingerprint debía ser 0")
	}
	if bad := hasCamelCase(jsonKeys(t, page)); bad != "" {
		t.Errorf("clave camelCase en PaginatedMembers: %s", bad)
	}

	payment, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID:      member.ID,
		Amount:        100,
		PlanName:      ptrTo("Mensual"),
		PaymentMethod: "efectivo",
		PaymentDate:   today,
		DurationDays:  30,
	})
	if err != nil {
		t.Fatalf("create payment: %v", err)
	}
	wantExpiry := time.Now().AddDate(0, 0, 29).Format("2006-01-02")
	if payment.ExpiryDate != wantExpiry {
		t.Errorf("expiry_date=%s, esperaba %s (días-1)", payment.ExpiryDate, wantExpiry)
	}

	updated, err := members.GetMember(member.ID)
	if err != nil {
		t.Fatalf("get member: %v", err)
	}
	if !updated.IsActive {
		t.Error("el pago debía activar al miembro")
	}
	if updated.LastPaymentExpiryDate == nil || *updated.LastPaymentExpiryDate != wantExpiry {
		t.Errorf("last_payment_expiry_date incorrecta: %v", updated.LastPaymentExpiryDate)
	}

	rec, err := attendance.RecordAttendance(member.ID)
	if err != nil {
		t.Fatalf("record attendance: %v", err)
	}
	if rec.Status != "Presente" || rec.MembershipStatus != "active" {
		t.Errorf("registro inesperado: %+v", rec)
	}

	if _, err := attendance.RecordAttendance(member.ID); err == nil {
		t.Fatal("el segundo registro del mismo día debía fallar")
	} else if !strings.Contains(err.Error(), "ya registró su asistencia hoy") {
		t.Errorf("mensaje de error inesperado: %v", err)
	}

	history, err := attendance.GetAttendanceHistory(today, today, nil)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("esperaba 1 asistencia, got %d", len(history))
	}

	if err := attendance.DeleteAttendance(rec.ID); err != nil {
		t.Fatalf("delete attendance: %v", err)
	}

	if err := payments.DeletePayment(payment.ID); err != nil {
		t.Fatalf("delete payment: %v", err)
	}
	inactive, err := members.GetMemberAny(member.ID)
	if err != nil {
		t.Fatalf("get member any: %v", err)
	}
	if inactive.IsActive {
		t.Error("sin pagos el miembro debía quedar inactivo")
	}
}

func TestExpiredMembershipBlocksAttendance(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	attendance := services.NewAttendanceService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Sin Plan", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	// Sin plan el alta deja inactivo al miembro y Rust revisa is_active primero.
	if _, err := attendance.RecordAttendance(member.ID); err == nil ||
		!strings.Contains(err.Error(), "El miembro está inactivo") {
		t.Errorf("miembro inactivo: %v", err)
	}

	if _, err := database.Exec("UPDATE members SET is_active = 1 WHERE id = ?", member.ID); err != nil {
		t.Fatalf("activar miembro: %v", err)
	}

	_, err = attendance.RecordAttendance(member.ID)
	if err == nil {
		t.Fatal("sin plan no debe poder asistir")
	}
	if !strings.Contains(err.Error(), "No tiene ningún plan registrado") {
		t.Errorf("mensaje inesperado: %v", err)
	}

	if _, err := database.Exec(
		"INSERT INTO payments (id, member_id, amount, discount, plan_name, payment_date, payment_method, expiry_date, created_at, sync_status) VALUES ('p1', ?, 50, 0, 'Semanal', ?, 'efectivo', ?, ?, 'synced')",
		member.ID, "2020-01-01", "2020-01-07", "2020-01-01T00:00:00Z"); err != nil {
		t.Fatalf("insert pago vencido: %v", err)
	}

	_, err = attendance.RecordAttendance(member.ID)
	if err == nil || !strings.Contains(err.Error(), "Membresía vencida") {
		t.Errorf("esperaba 'Membresía vencida', got %v", err)
	}
}

func TestProductAndSaleStock(t *testing.T) {
	database := openTestDB(t)
	products := services.NewProductService(database)
	sales := services.NewSaleService(database)

	created, err := products.CreateProduct(models.CreateProductDto{
		Name:  "Proteína",
		Price: 20,
		Cost:  ptrTo(12.0),
		Stock: 10,
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if created.MinStock == nil || *created.MinStock != 5 {
		t.Errorf("min_stock default esperaba 5, got %v", created.MinStock)
	}
	if created.SyncStatus != "pending" {
		t.Errorf("sync_status=%s", created.SyncStatus)
	}

	merged, err := products.UpdateProduct(created.ID, models.UpdateProductDto{Name: ptrTo("Proteína Whey")})
	if err != nil {
		t.Fatalf("update product: %v", err)
	}
	if merged.Price != 20 || merged.Cost == nil || *merged.Cost != 12 || merged.Stock != 10 {
		t.Errorf("merge existing.or(new) incorrecto: %+v", merged)
	}

	if err := products.UpdateProductStock(created.ID, 5, "add"); err != nil {
		t.Fatalf("stock add: %v", err)
	}
	list, err := products.GetProducts()
	if err != nil {
		t.Fatalf("get products: %v", err)
	}
	if len(list) != 1 || list[0].Stock != 15 {
		t.Fatalf("stock esperaba 15, got %+v", list)
	}

	if _, err := products.CreateProduct(models.CreateProductDto{Name: "Agua", Price: 3, Stock: 100}); err != nil {
		t.Fatalf("create product 2: %v", err)
	}
	var aguaID string
	if err := database.QueryRow("SELECT id FROM products WHERE name = 'Agua'").Scan(&aguaID); err != nil {
		t.Fatalf("buscar agua: %v", err)
	}

	sale, err := sales.ProcessSale(models.CreateSaleDto{
		Items: []models.CreateSaleItemDto{
			{ProductID: created.ID, Quantity: 2, PriceAtSale: 20},
			{ProductID: aguaID, Quantity: 1, PriceAtSale: 3},
		},
		Discount:      ptrTo(5.0),
		PaymentMethod: ptrTo("cash"),
	})
	if err != nil {
		t.Fatalf("process sale: %v", err)
	}
	if sale.TotalAmount != 38 {
		t.Errorf("total=%.2f, esperaba 38", sale.TotalAmount)
	}
	if sale.Status == nil || *sale.Status != "completed" {
		t.Errorf("status=%v", sale.Status)
	}

	details, err := sales.GetSales(nil, nil)
	if err != nil {
		t.Fatalf("get sales: %v", err)
	}
	if len(details) != 1 || len(details[0].Items) != 2 {
		t.Fatalf("ventas: %+v", details)
	}
	if bad := hasCamelCase(jsonKeys(t, details[0].Items[0])); bad != "" {
		t.Errorf("clave camelCase en SaleItemWithProduct: %s", bad)
	}

	if err := sales.DeleteSale(sale.ID); err != nil {
		t.Fatalf("delete sale: %v", err)
	}
	after, err := products.GetProducts()
	if err != nil {
		t.Fatalf("get products tras borrar: %v", err)
	}
	for _, p := range after {
		if p.ID == created.ID && p.Stock != 15 {
			t.Errorf("stock no restaurado: %d", p.Stock)
		}
	}
	remaining, err := sales.GetSales(nil, nil)
	if err != nil {
		t.Fatalf("get sales tras borrar: %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("la venta debía quedar fuera: %+v", remaining)
	}
}

func TestCreditSaleStatus(t *testing.T) {
	database := openTestDB(t)
	products := services.NewProductService(database)
	sales := services.NewSaleService(database)

	p, err := products.CreateProduct(models.CreateProductDto{Name: "Shaker", Price: 10, Stock: 5})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	sale, err := sales.ProcessSale(models.CreateSaleDto{
		Items:         []models.CreateSaleItemDto{{ProductID: p.ID, Quantity: 1, PriceAtSale: 10}},
		PaymentMethod: ptrTo("credit"),
		DueDate:       ptrTo("2030-01-01"),
	})
	if err != nil {
		t.Fatalf("sale credit: %v", err)
	}
	if sale.Status == nil || *sale.Status != "pending_payment" {
		t.Errorf("status=%v, esperaba pending_payment", sale.Status)
	}
	if sale.DueDate.String != "2030-01-01" || !sale.DueDate.Valid {
		t.Errorf("due_date=%q", sale.DueDate.String)
	}
}

func TestRolesCRUD(t *testing.T) {
	database := openTestDB(t)
	roles := services.NewRoleService(database)
	users := services.NewUserService(database)

	created, err := roles.CreateRole(models.CreateRoleDto{
		Name:        "Encargado",
		Description: ptrTo("Perfil intermedio"),
		Permissions: []string{"members:read", "payments:read"},
		Actor:       &models.CommandActor{ID: "00000000-0000-0000-0000-000000000001", Username: "Admin"},
	})
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	if created.IsSystemRole {
		t.Error("un rol nuevo no puede ser de sistema")
	}
	var perms []string
	if err := json.Unmarshal([]byte(created.Permissions), &perms); err != nil {
		t.Fatalf("permissions no es JSON válido: %v", err)
	}
	if len(perms) != 2 {
		t.Errorf("perms=%v", perms)
	}

	if _, err := roles.CreateRole(models.CreateRoleDto{Name: "Encargado"}); err == nil {
		t.Fatal("nombre duplicado debía fallar")
	} else if !strings.Contains(err.Error(), "El nombre del rol ya existe") {
		t.Errorf("mensaje inesperado: %v", err)
	}

	updated, err := roles.UpdateRole(models.UpdateRoleDto{ID: created.ID, Permissions: &[]string{"members:read"}, Actor: &models.CommandActor{ID: "00000000-0000-0000-0000-000000000001", Username: "Admin"}})
	if err != nil {
		t.Fatalf("update role: %v", err)
	}
	if updated.Description == nil || *updated.Description != "Perfil intermedio" {
		t.Errorf("description perdida: %v", updated.Description)
	}

	all, err := roles.GetRoles()
	if err != nil {
		t.Fatalf("get roles: %v", err)
	}
	if len(all) < 3 {
		t.Errorf("seeds de roles faltantes, hay %d", len(all))
	}

	var systemID string
	for _, r := range all {
		if r.IsSystemRole {
			systemID = r.ID
			break
		}
	}
	if systemID == "" {
		t.Fatal("no había roles de sistema")
	}
	if err := roles.DeleteRole(systemID, nil); err == nil {
		t.Error("no debe poder borrarse un rol de sistema")
	} else if !strings.Contains(err.Error(), "No se pueden eliminar roles del sistema") {
		t.Errorf("mensaje inesperado: %v", err)
	}

	if _, err := users.CreateUser(models.CreateUserDto{
		Username: "empleado", Password: "secreto123", FullName: "Empleado Uno", Role: "Encargado",
		Actor: &models.CommandActor{ID: "00000000-0000-0000-0000-000000000001", Username: "Admin"},
	}); err != nil {
		t.Fatalf("create user con rol: %v", err)
	}
	if err := roles.DeleteRole(created.ID, nil); err == nil {
		t.Error("rol con usuarios asignados no debe borrarse")
	} else if !strings.Contains(err.Error(), "usuarios asignados") {
		t.Errorf("mensaje inesperado: %v", err)
	}

	// El borrado de usuarios es lógico: siguen ocupando el rol hasta reasignarlos.
	var uid string
	if err := database.QueryRow("SELECT id FROM users WHERE username='empleado'").Scan(&uid); err != nil {
		t.Fatalf("buscar usuario: %v", err)
	}
	const fixedAdmin = "00000000-0000-0000-0000-000000000001"
	if err := users.DeleteUser(uid, &models.CommandActor{ID: fixedAdmin, Username: "Admin"}); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if err := roles.DeleteRole(created.ID, nil); err == nil || !strings.Contains(err.Error(), "usuarios asignados") {
		t.Errorf("el soft delete no libera el rol: %v", err)
	}
	if _, err := database.Exec("UPDATE users SET role = 'staff' WHERE id = ?", uid); err != nil {
		t.Fatalf("reasignar rol: %v", err)
	}
	if err := roles.DeleteRole(created.ID, &models.CommandActor{ID: fixedAdmin, Username: "Admin"}); err != nil {
		t.Fatalf("delete role libre: %v", err)
	}

	logs, err := services.NewAuditService(database).GetAuditLogs(nil, nil)
	if err != nil {
		t.Fatalf("audit logs: %v", err)
	}
	joined := ""
	for _, l := range logs {
		joined += l.Action + " "
	}
	for _, want := range []string{"CREATE_ROLE", "UPDATE_ROLE", "DELETE_ROLE", "CREATE_USER"} {
		if !strings.Contains(joined, want) {
			t.Errorf("falta acción de auditoría %s en %q", want, joined)
		}
	}
}

func TestUserSafeguards(t *testing.T) {
	database := openTestDB(t)
	users := services.NewUserService(database)
	const fixed = "00000000-0000-0000-0000-000000000001"

	if _, err := users.CreateUser(models.CreateUserDto{
		Username: "cajero", Password: "123456", FullName: "Cajero", Role: "staff",
	}); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := users.CreateUser(models.CreateUserDto{
		Username: "cajero", Password: "123456", FullName: "Otro", Role: "staff",
	}); err == nil || !strings.Contains(err.Error(), "El nombre de usuario ya existe") {
		t.Errorf("duplicado: %v", err)
	}

	res, err := users.Login(models.LoginRequest{Username: "cajero", Password: "123456"})
	if err != nil {
		t.Fatalf("login cajero: %v", err)
	}
	if res.PasswordNeedsSetup {
		t.Error("usuario con contraseña no debe pedir setup")
	}
	if _, err := users.Login(models.LoginRequest{Username: "cajero", Password: "MALA"}); err == nil ||
		!strings.Contains(err.Error(), "Usuario o contraseña incorrectos") {
		t.Errorf("contraseña mala: %v", err)
	}
	if _, err := users.Login(models.LoginRequest{Username: "cajero"}); err == nil ||
		!strings.Contains(err.Error(), "Se requiere contraseña para este usuario.") {
		t.Errorf("vacía con hash: %v", err)
	}

	if _, err := users.UpdateUser(models.UpdateUserDto{ID: fixed, IsActive: ptrTo(false)}); err == nil ||
		!strings.Contains(err.Error(), "no puede ser desactivado") {
		t.Errorf("safeguard desactivar admin: %v", err)
	}

	var cajeroID string
	if err := database.QueryRow("SELECT id FROM users WHERE username='cajero'").Scan(&cajeroID); err != nil {
		t.Fatal(err)
	}
	if err := users.DeleteUser(cajeroID, &models.CommandActor{ID: cajeroID, Username: "cajero"}); err == nil ||
		!strings.Contains(err.Error(), "No puedes eliminar tu propio usuario") {
		t.Errorf("auto-borrado: %v", err)
	}
	// Con un único admin dispara antes el guard del último administrador (mismo orden que Rust).
	if err := users.DeleteUser(fixed, &models.CommandActor{ID: cajeroID, Username: "cajero"}); err == nil ||
		!strings.Contains(err.Error(), "No se puede eliminar el último administrador") {
		t.Errorf("borrar único admin: %v", err)
	}
	if _, err := users.CreateUser(models.CreateUserDto{
		Username: "admin2", Password: "secreto123", FullName: "Segundo Admin", Role: "admin",
	}); err != nil {
		t.Fatalf("create segundo admin: %v", err)
	}
	if err := users.DeleteUser(fixed, &models.CommandActor{ID: cajeroID, Username: "cajero"}); err == nil ||
		!strings.Contains(err.Error(), "administrador predeterminado") {
		t.Errorf("borrar admin fijo: %v", err)
	}

	switchUsers, err := users.GetUsersForSwitch()
	if err != nil {
		t.Fatalf("switch list: %v", err)
	}
	for _, u := range switchUsers {
		if u.ID == fixed && u.HasPassword {
			t.Error("admin fijo debería no tener contraseña")
		}
	}
	if has := hasKey(jsonKeys(t, switchUsers[0]), "has_password"); !has {
		t.Errorf("JSON UserSwitchInfo sin has_password: %v", jsonKeys(t, switchUsers[0]))
	}

	if ok, err := users.UserHasPassword("cajero"); err != nil || !ok {
		t.Errorf("user_has_password=%v %v", ok, err)
	}
	if err := users.ResetPassword("cajero", "nuevo1234"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if _, err := users.Login(models.LoginRequest{Username: "cajero", Password: "nuevo1234"}); err != nil {
		t.Errorf("login tras reset: %v", err)
	}
}

func TestCategoriesAndSettings(t *testing.T) {
	database := openTestDB(t)
	categories := services.NewCategoryService(database)
	settings := services.NewSettingsService(database)

	created, err := categories.CreateCategory(models.CreateCategoryDto{
		Name: "Snacks", Description: ptrTo("Comida"),
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	all, err := categories.GetCategories()
	if err != nil {
		t.Fatalf("get categories: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("esperaba 2 seeds + 1 = %d categorías", len(all))
	}

	renamed, err := categories.UpdateCategory(created.ID, models.UpdateCategoryDto{Name: ptrTo("Antojos")})
	if err != nil {
		t.Fatalf("update category: %v", err)
	}
	if renamed.Description == nil || *renamed.Description != "Comida" {
		t.Errorf("COALESCE perdió description: %+v", renamed)
	}

	if err := categories.DeleteCategory(created.ID); err != nil {
		t.Fatalf("delete category: %v", err)
	}

	plans, err := settings.GetPlans()
	if err != nil {
		t.Fatalf("get plans: %v", err)
	}
	if len(plans) != 4 {
		t.Errorf("esperaba 4 planes semilla, hay %d", len(plans))
	}
	updated, err := settings.UpdatePlanPrice(models.UpdatePlanDto{ID: plans[0].ID, Price: 99.5})
	if err != nil {
		t.Fatalf("update plan: %v", err)
	}
	if updated.Price != 99.5 {
		t.Errorf("price=%v", updated.Price)
	}
	if bad := hasCamelCase(jsonKeys(t, updated)); bad != "" {
		t.Errorf("clave camelCase en PricingPlan: %s", bad)
	}
}

func TestDashboardStats(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)
	attendance := services.NewAttendanceService(database)
	dashboard := services.NewDashboardService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Member Dash", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 120, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	}); err != nil {
		t.Fatalf("payment: %v", err)
	}
	if _, err := attendance.RecordAttendance(member.ID); err != nil {
		t.Fatalf("attendance: %v", err)
	}

	// Miembro con plan de 5 días: vence en 4, dentro de la ventana de 7 del dashboard.
	soon, err := members.RegisterMember(models.CreateMemberDto{FullName: "Por Vencer", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register soon: %v", err)
	}
	if _, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: soon.ID, Amount: 30, PlanName: ptrTo("Semanal"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 5,
	}); err != nil {
		t.Fatalf("payment soon: %v", err)
	}

	stats, err := dashboard.GetDashboardStats()
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if stats.ActiveMembers != 2 {
		t.Errorf("active_members=%d", stats.ActiveMembers)
	}
	if stats.Income.Today != 150 {
		t.Errorf("income.today=%v", stats.Income.Today)
	}
	if stats.Income.Month != 150 {
		t.Errorf("income.month=%v", stats.Income.Month)
	}
	if stats.Attendance.Today != 1 {
		t.Errorf("attendance.today=%d", stats.Attendance.Today)
	}
	if len(stats.RecentAttendance) != 1 || stats.RecentAttendance[0].MemberName != "Member Dash" {
		t.Errorf("recent_attendance=%+v", stats.RecentAttendance)
	}
	if len(stats.ExpiringMemberships) != 1 {
		t.Errorf("expiring=%+v", stats.ExpiringMemberships)
	} else {
		exp := stats.ExpiringMemberships[0]
		if exp.FullName != "Por Vencer" || exp.DaysRemaining != 4 {
			t.Errorf("expiring incorrecto: %+v", exp)
		}
		if exp.PlanName == nil || *exp.PlanName != "Semanal" {
			t.Errorf("plan_name de expiring: %s", formatPtr(exp.PlanName))
		}
	}

	keys := jsonKeys(t, stats)
	for _, want := range []string{"active_members", "sales_income", "recent_attendance", "expiring_memberships", "expired_memberships"} {
		if !hasKey(keys, want) {
			t.Errorf("falta %q en DashboardStats: %v", want, keys)
		}
	}
	if bad := hasCamelCase(keys); bad != "" {
		t.Errorf("clave camelCase: %s", bad)
	}
}
