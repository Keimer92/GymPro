package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gympro/internal/appcfg"

	_ "modernc.org/sqlite"
)

func Open() (*sql.DB, error) {
	dbPath := appcfg.DBPath()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	// Migración desde el identifier antiguo, como en lib.rs de Tauri.
	appcfg.MigrateOldData()

	// Copia de gympro.db legado en el directorio actual (comportamiento Tauri).
	oldLocal := filepath.Join(".", "gympro.db")
	if _, err := os.Stat(oldLocal); err == nil {
		if _, err := os.Stat(dbPath); err != nil {
			data, readErr := os.ReadFile(oldLocal)
			if readErr == nil {
				_ = os.WriteFile(dbPath, data, 0o644)
			}
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

func hasColumn(db *sql.DB, table, column string) bool {
	var count int
	err := db.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name=?", table),
		column,
	).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

func alterQuietly(db *sql.DB, q string) {
	if _, err := db.Exec(q); err != nil && !strings.Contains(err.Error(), "duplicate column") {
		log.Printf("⚠️ migración '%s': %v", q, err)
	}
}

func execQuietly(db *sql.DB, q string, args ...any) {
	if _, err := db.Exec(q, args...); err != nil {
		log.Printf("migración menor ignorada (%v): %s", err, firstLine(q))
	}
}

func firstLine(q string) string {
	q = strings.TrimSpace(q)
	if i := strings.IndexByte(q, '\n'); i > 0 {
		return q[:i]
	}
	return q
}

// InitDB porta literalmente init_db de src-tauri/src/db/mod.rs (idempotente).
func InitDB(database *sql.DB) error {
	must := func(q string, args ...any) error {
		_, err := database.Exec(q, args...)
		return err
	}

	if err := must(schemaSQL); err != nil {
		return err
	}

	execQuietly(database, "ANALYZE")

	for _, idx := range []string{
		"CREATE INDEX IF NOT EXISTS idx_payments_member_id ON payments(member_id)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_member_id ON attendance(member_id)",
		"CREATE INDEX IF NOT EXISTS idx_sale_items_sale_id ON sale_items(sale_id)",
		"CREATE INDEX IF NOT EXISTS idx_sale_items_product_id ON sale_items(product_id)",
		"CREATE INDEX IF NOT EXISTS idx_sales_user_id ON sales(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_user_fingerprints_user_id ON user_fingerprints(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_payments_payment_date ON payments(payment_date)",
		"CREATE INDEX IF NOT EXISTS idx_payments_expiry_date ON payments(expiry_date)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_check_in ON attendance(check_in)",
		"CREATE INDEX IF NOT EXISTS idx_members_deleted_at ON members(deleted_at)",
		"CREATE INDEX IF NOT EXISTS idx_members_deleted_at_created_at ON members(deleted_at, created_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_members_is_active ON members(is_active)",
	} {
		execQuietly(database, idx)
	}

	// ALTERs tempranos (tolerantes a columna duplicada)
	alterQuietly(database, "ALTER TABLE payments ADD COLUMN deleted_at DATETIME")
	alterQuietly(database, "ALTER TABLE payments ADD COLUMN weight REAL DEFAULT 0")
	alterQuietly(database, "ALTER TABLE members ADD COLUMN last_payment_expiry_date TEXT")
	alterQuietly(database, "ALTER TABLE sales ADD COLUMN deleted_at DATETIME")
	alterQuietly(database, "ALTER TABLE sale_items ADD COLUMN deleted_at DATETIME")
	if !hasColumn(database, "users", "deleted_at") {
		alterQuietly(database, "ALTER TABLE users ADD COLUMN deleted_at DATETIME")
	}

	// Seed roles por defecto
	var roleCount int
	if err := database.QueryRow("SELECT COUNT(*) FROM roles").Scan(&roleCount); err != nil {
		return err
	}
	if roleCount == 0 {
		if err := must(
			"INSERT INTO roles (id, name, description, permissions, is_system_role) VALUES (?, ?, ?, ?, ?)",
			"role_admin", "admin", "Acceso total al sistema", `["*"]`, true,
		); err != nil {
			return err
		}
		if err := must(
			"INSERT INTO roles (id, name, description, permissions, is_system_role) VALUES (?, ?, ?, ?, ?)",
			"role_staff", "staff", "Personal de recepción y entrenadores",
			`["members:read", "members:write", "payments:read", "payments:write", "attendance:write", "reports:read"]`, true,
		); err != nil {
			return err
		}
		log.Println("Default roles created: admin, staff")
	}

	// Migraciones condicionales por pragma_table_info
	migrations := []struct {
		table, column, ddl string
	}{
		{"payments", "plan_name", "ALTER TABLE payments ADD COLUMN plan_name TEXT"},
		{"payments", "discount", "ALTER TABLE payments ADD COLUMN discount REAL DEFAULT 0.0"},
		{"payments", "user_id", "ALTER TABLE payments ADD COLUMN user_id TEXT"},
		{"members", "last_payment_expiry_date", "ALTER TABLE members ADD COLUMN last_payment_expiry_date TEXT"},
		{"members", "deleted_at", "ALTER TABLE members ADD COLUMN deleted_at DATETIME"},
		{"payments", "weight", "ALTER TABLE payments ADD COLUMN weight REAL"},
		{"attendance", "deleted_at", "ALTER TABLE attendance ADD COLUMN deleted_at DATETIME"},
	}
	for _, m := range migrations {
		if !hasColumn(database, m.table, m.column) {
			execQuietly(database, m.ddl)
		}
	}
	for _, table := range []string{"payments", "sales", "sale_items", "users"} {
		if !hasColumn(database, table, "deleted_at") {
			alterQuietly(database, fmt.Sprintf("ALTER TABLE %s ADD COLUMN deleted_at DATETIME", table))
			log.Printf("✅ Migración: columna deleted_at agregada a %s", table)
		}
	}

	if err := must(`
        CREATE TABLE IF NOT EXISTS categories (
            id TEXT PRIMARY KEY NOT NULL,
            name TEXT NOT NULL UNIQUE,
            description TEXT,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'synced',
            deleted_at DATETIME
        );`); err != nil {
		return err
	}
	if !hasColumn(database, "categories", "deleted_at") {
		execQuietly(database, "ALTER TABLE categories ADD COLUMN deleted_at DATETIME")
	}
	if !hasColumn(database, "categories", "sync_status") {
		execQuietly(database, "ALTER TABLE categories ADD COLUMN sync_status TEXT DEFAULT 'synced'")
	}

	// Admin de sistema con UUID fijo
	const fixedAdminID = "00000000-0000-0000-0000-000000000001"
	var adminExists int
	if err := database.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", fixedAdminID).Scan(&adminExists); err != nil {
		return err
	}
	if adminExists == 0 {
		var usernameExists int
		if err := database.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'Admin'").Scan(&usernameExists); err != nil {
			return err
		}
		if usernameExists > 0 {
			if _, err := database.Exec(
				"UPDATE users SET id = ?, is_active = 1, deleted_at = NULL, password_hash = NULL, sync_status = 'pending' WHERE username = 'Admin'",
				fixedAdminID,
			); err != nil {
				return err
			}
			log.Println("✅ Default admin: existing 'Admin' user adopted to fixed UUID, activated, password cleared")
		} else {
			if _, err := database.Exec(
				"INSERT INTO users (id, username, password_hash, full_name, role) VALUES (?, ?, NULL, ?, ?)",
				fixedAdminID, "Admin", "Admin", "admin",
			); err != nil {
				return err
			}
			log.Println("✅ Default admin created: id=" + fixedAdminID)
		}
	}

	execQuietly(database,
		"UPDATE users SET is_active = 1, password_hash = NULL, deleted_at = NULL, sync_status = 'pending' WHERE id = ?",
		fixedAdminID)
	execQuietly(database,
		"DELETE FROM users WHERE username = 'Admin' AND id != ?", fixedAdminID)

	// Pagos con user_id huérfano
	var orphanCount int
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM payments WHERE user_id IS NOT NULL AND user_id NOT IN (SELECT id FROM users)",
	).Scan(&orphanCount); err == nil && orphanCount > 0 {
		var fallbackID sql.NullString
		err := database.QueryRow(
			"SELECT id FROM users WHERE role = 'admin' AND is_active = 1 ORDER BY created_at ASC LIMIT 1",
		).Scan(&fallbackID)
		if err == nil && fallbackID.Valid {
			res, err := database.Exec(
				"UPDATE payments SET user_id = ? WHERE user_id IS NOT NULL AND user_id NOT IN (SELECT id FROM users)",
				fallbackID.String,
			)
			if err == nil {
				n, _ := res.RowsAffected()
				log.Printf("Migración: %d pagos con user_id huérfano actualizados al admin activo (id=%s)", n, fallbackID.String)
			}
		} else {
			res, err := database.Exec(
				"UPDATE payments SET user_id = NULL WHERE user_id IS NOT NULL AND user_id NOT IN (SELECT id FROM users)",
			)
			if err == nil {
				n, _ := res.RowsAffected()
				log.Printf("Migración: %d pagos con user_id huérfano establecidos a NULL (sin admin activo)", n)
			}
		}
	}

	// Nombres de planes y pagos
	for _, p := range [][2]string{{"day", "Diario"}, {"week", "Semanal"}, {"fortnight", "Quincenal"}, {"month", "Mensual"}} {
		execQuietly(database, "UPDATE pricing_plans SET name = ? WHERE id = ?", p[1], p[0])
	}
	execQuietly(database, "UPDATE payments SET plan_name = 'Diario' WHERE plan_name = 'Día' OR plan_name = 'Dia'")
	execQuietly(database, "UPDATE payments SET plan_name = 'Semanal' WHERE plan_name = 'Semana'")
	execQuietly(database, "UPDATE payments SET plan_name = 'Quincenal' WHERE plan_name = 'Quincena'")
	execQuietly(database, "UPDATE payments SET plan_name = 'Mensual' WHERE plan_name = 'Mes'")

	// sync_status en todas las tablas
	for _, table := range []string{
		"pricing_plans", "settings", "users", "audit_logs", "roles", "products",
		"sales", "sale_items", "categories", "user_fingerprints", "fingerprint_templates",
		"attendance", "members", "payments",
	} {
		alterQuietly(database, fmt.Sprintf("ALTER TABLE %s ADD COLUMN sync_status TEXT DEFAULT 'pending'", table))
		execQuietly(database, fmt.Sprintf("UPDATE %s SET sync_status = 'pending' WHERE sync_status IS NULL", table))
	}

	alterQuietly(database, "ALTER TABLE sales ADD COLUMN member_id TEXT")
	alterQuietly(database, "ALTER TABLE sales ADD COLUMN due_date DATETIME")
	alterQuietly(database, "ALTER TABLE users ADD COLUMN photo_url TEXT")

	// Seed categorías por defecto
	if err := must(
		"INSERT OR IGNORE INTO categories (id, name, description, sync_status) VALUES (?, ?, ?, ?)",
		"11111111-1111-1111-1111-111111111111", "Bebidas", nil, "pending",
	); err != nil {
		return err
	}
	if err := must(
		"INSERT OR IGNORE INTO categories (id, name, description, sync_status) VALUES (?, ?, ?, ?)",
		"22222222-2222-2222-2222-222222222222", "Suplementos", nil, "pending",
	); err != nil {
		return err
	}
	execQuietly(database,
		"UPDATE categories SET description = NULL WHERE id IN ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222')")

	// REPAIR: cadenas "null" → NULL
	for _, q := range []string{
		"UPDATE members SET deleted_at = NULL WHERE deleted_at = 'null'",
		"UPDATE members SET email = NULL WHERE email = 'null'",
		"UPDATE members SET phone = NULL WHERE phone = 'null'",
		"UPDATE members SET sex = NULL WHERE sex = 'null'",
		"UPDATE members SET fingerprint_id = NULL WHERE fingerprint_id = 'null'",
		"UPDATE members SET last_payment_expiry_date = NULL WHERE last_payment_expiry_date = 'null'",
		"UPDATE payments SET weight = NULL WHERE weight = 'null' OR weight = 'NULL'",
		"UPDATE payments SET user_id = NULL WHERE user_id = 'null'",
		"UPDATE payments SET plan_name = NULL WHERE plan_name = 'null'",
		"UPDATE payments SET deleted_at = NULL WHERE deleted_at = 'null' OR deleted_at = ''",
		"UPDATE users SET deleted_at = NULL WHERE deleted_at = 'null' OR deleted_at = ''",
		"UPDATE sales SET deleted_at = NULL WHERE deleted_at = 'null' OR deleted_at = ''",
		"UPDATE sale_items SET deleted_at = NULL WHERE deleted_at = 'null' OR deleted_at = ''",
		"UPDATE payments SET weight = NULL WHERE typeof(weight) = 'text' AND weight NOT IN ('null', 'NULL')",
		"UPDATE products SET category_id = NULL WHERE category_id = 'null'",
		"UPDATE products SET deleted_at = NULL WHERE deleted_at = 'null'",
		"UPDATE attendance SET deleted_at = NULL WHERE deleted_at = 'null'",
		"UPDATE payments SET user_id = NULL WHERE user_id IS NOT NULL AND (LENGTH(user_id) < 32 OR user_id NOT GLOB '[0-9a-fA-F-]*')",
		"UPDATE members SET user_id = NULL WHERE user_id IS NOT NULL AND (LENGTH(user_id) < 32 OR user_id NOT GLOB '[0-9a-fA-F-]*')",
		"UPDATE sales SET user_id = NULL WHERE user_id IS NOT NULL AND (LENGTH(user_id) < 32 OR user_id NOT GLOB '[0-9a-fA-F-]*')",
		"UPDATE sales SET member_id = NULL WHERE member_id IS NOT NULL AND (LENGTH(member_id) < 32 OR member_id NOT GLOB '[0-9a-fA-F-]*')",
	} {
		execQuietly(database, q)
	}

	alterQuietly(database, "ALTER TABLE users ADD COLUMN updated_at DATETIME DEFAULT CURRENT_TIMESTAMP")

	// Reconstrucción one-time de users (password_hash nullable + deleted_at)
	var usersOldExists int
	_ = database.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='users_old'").Scan(&usersOldExists)
	hasDeletedAt := hasColumn(database, "users", "deleted_at")

	if usersOldExists == 0 && !hasDeletedAt {
		execQuietly(database, "ALTER TABLE users RENAME TO users_old")
		execQuietly(database, usersRebuildSQL)
		if hasColumn(database, "users_old", "deleted_at") {
			execQuietly(database, `
                    INSERT INTO users (id, username, password_hash, full_name, role, created_at, updated_at, is_active, sync_status, photo_url, deleted_at)
                    SELECT id, username, password_hash, full_name, role, created_at, CURRENT_TIMESTAMP, is_active,
                           COALESCE(sync_status, 'pending'), photo_url, deleted_at
                    FROM users_old`)
		} else {
			execQuietly(database, `
                    INSERT INTO users (id, username, password_hash, full_name, role, created_at, updated_at, is_active, sync_status, photo_url)
                    SELECT id, username, password_hash, full_name, role, created_at, CURRENT_TIMESTAMP, is_active,
                           COALESCE(sync_status, 'pending'), photo_url
                    FROM users_old`)
		}
		execQuietly(database, "DROP TABLE IF EXISTS users_old")

		rows, err := database.Query("SELECT name FROM sqlite_master WHERE type='trigger' AND sql LIKE '%users_old%'")
		if err == nil {
			var triggers []string
			for rows.Next() {
				var name string
				if rows.Scan(&name) == nil {
					triggers = append(triggers, name)
				}
			}
			rows.Close()
			for _, t := range triggers {
				execQuietly(database, "DROP TRIGGER IF EXISTS "+t)
			}
		}
	} else if !hasDeletedAt {
		alterQuietly(database, "ALTER TABLE users ADD COLUMN deleted_at DATETIME")
	}

	if !hasColumn(database, "users", "deleted_at") {
		alterQuietly(database, "ALTER TABLE users ADD COLUMN deleted_at DATETIME")
		log.Println("✅ Migración: columna deleted_at restaurada en users")
	}

	// Reconstrucción de audit_logs sin FK
	execQuietly(database, "ALTER TABLE audit_logs RENAME TO audit_logs_old")
	execQuietly(database, `
        CREATE TABLE IF NOT EXISTS audit_logs (
            id TEXT PRIMARY KEY NOT NULL,
            user_id TEXT,
            username TEXT NOT NULL,
            action TEXT NOT NULL,
            details TEXT,
            entity_type TEXT,
            entity_id TEXT,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'pending'
        )`)
	if hasColumn(database, "audit_logs_old", "id") {
		execQuietly(database, `
        INSERT OR IGNORE INTO audit_logs (id, user_id, username, action, details, entity_type, entity_id, created_at, sync_status)
        SELECT id, user_id, username, action, details, entity_type, entity_id, created_at, COALESCE(sync_status, 'pending')
        FROM audit_logs_old`)
	}
	execQuietly(database, "DROP TABLE IF EXISTS audit_logs_old")

	// FIX hash corrupto del admin por defecto
	var adminHash sql.NullString
	_ = database.QueryRow("SELECT password_hash FROM users WHERE username = 'Admin' AND role = 'admin'").Scan(&adminHash)
	if adminHash.Valid {
		hash := adminHash.String
		isValid := strings.HasPrefix(hash, "$argon2")
		isCorrupted := hash == "" || hash == "null" || (!isValid && len(hash) < 20)
		if isCorrupted {
			log.Printf("🔧 Default admin tiene password_hash corrupto (len=%d), restableciendo a NULL", len(hash))
			execQuietly(database, "UPDATE users SET password_hash = NULL WHERE username = 'Admin' AND role = 'admin'")
		} else if !isValid {
			log.Printf("🔒 Default admin tiene hash no-argon2 (len=%d), se deja tal cual", len(hash))
		}
	}

	return ensureSyncContract(database)
}

const usersRebuildSQL = `
                CREATE TABLE IF NOT EXISTS users (
                    id TEXT PRIMARY KEY NOT NULL,
                    username TEXT NOT NULL UNIQUE,
                    password_hash TEXT,
                    full_name TEXT NOT NULL,
                    role TEXT NOT NULL DEFAULT 'staff',
                    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
                    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
                    is_active BOOLEAN DEFAULT 1,
                    sync_status TEXT DEFAULT 'pending',
                    photo_url TEXT,
                    deleted_at DATETIME
                )`
