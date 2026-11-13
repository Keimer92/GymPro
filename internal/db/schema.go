package db

// schemaSQL es el porteo literal del bloque CREATE TABLE inicial de db/mod.rs.
const schemaSQL = `
        CREATE TABLE IF NOT EXISTS members (
            id TEXT PRIMARY KEY NOT NULL,
            full_name TEXT NOT NULL,
            email TEXT,
            phone TEXT,
            sex TEXT,
            fingerprint_id TEXT,
            registration_date TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            is_active BOOLEAN DEFAULT 1,
            sync_status TEXT DEFAULT 'pending',
            deleted_at DATETIME
        );

        CREATE TABLE IF NOT EXISTS payments (
            id TEXT PRIMARY KEY NOT NULL,
            member_id TEXT NOT NULL,
            user_id TEXT,
            amount REAL NOT NULL,
            discount REAL DEFAULT 0,
            plan_name TEXT,
            payment_date TEXT NOT NULL,
            payment_method TEXT NOT NULL,
            expiry_date TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'pending',
          FOREIGN KEY (member_id) REFERENCES members(id)
        );

        CREATE TABLE IF NOT EXISTS pricing_plans (
            id TEXT PRIMARY KEY NOT NULL,
            name TEXT NOT NULL,
            price REAL NOT NULL,
            duration_days INTEGER NOT NULL,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );

        INSERT OR IGNORE INTO pricing_plans (id, name, price, duration_days) VALUES
        ('day', 'Diario', 50.0, 1),
        ('week', 'Semanal', 150.0, 7),
        ('fortnight', 'Quincenal', 290.0, 15),
        ('month', 'Mensual', 550.0, 30);

        CREATE TABLE IF NOT EXISTS attendance (
            id TEXT PRIMARY KEY NOT NULL,
            member_id TEXT NOT NULL,
            check_in DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'pending',
            FOREIGN KEY (member_id) REFERENCES members(id)
        );
        CREATE TABLE IF NOT EXISTS settings (
            id TEXT PRIMARY KEY NOT NULL,
            price_day REAL NOT NULL DEFAULT 50.0,
            price_week REAL NOT NULL DEFAULT 150.0,
            price_biweekly REAL NOT NULL DEFAULT 290.0,
            price_month REAL NOT NULL DEFAULT 550.0,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );

        INSERT OR IGNORE INTO settings (id, price_day, price_week, price_biweekly, price_month)
        VALUES ('config', 50.0, 150.0, 290.0, 550.0);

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
        );

        CREATE TABLE IF NOT EXISTS audit_logs (
            id TEXT PRIMARY KEY NOT NULL,
            user_id TEXT,
            username TEXT NOT NULL,
            action TEXT NOT NULL,
            details TEXT,
            entity_type TEXT,
            entity_id TEXT,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );

        CREATE TABLE IF NOT EXISTS user_fingerprints (
            id TEXT PRIMARY KEY NOT NULL,
            user_id TEXT NOT NULL,
            template_data BLOB NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS fingerprint_templates (
            member_id TEXT PRIMARY KEY NOT NULL,
            template_data BLOB NOT NULL,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS roles (
            id TEXT PRIMARY KEY NOT NULL,
            name TEXT NOT NULL UNIQUE,
            description TEXT,
            permissions TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            is_system_role BOOLEAN DEFAULT 0,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );

        CREATE TABLE IF NOT EXISTS products (
        id TEXT PRIMARY KEY NOT NULL,
        name TEXT NOT NULL,
        description TEXT,
        price REAL NOT NULL,
        cost REAL DEFAULT 0,
        stock INTEGER NOT NULL DEFAULT 0,
        min_stock INTEGER DEFAULT 5,
        barcode TEXT,
        category TEXT,
        image_url TEXT,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        deleted_at DATETIME
    );

        CREATE TABLE IF NOT EXISTS sales (
            id TEXT PRIMARY KEY NOT NULL,
            user_id TEXT,
            member_id TEXT,
            total_amount REAL NOT NULL,
            discount REAL DEFAULT 0,
            payment_method TEXT DEFAULT 'cash',
            date DATETIME DEFAULT CURRENT_TIMESTAMP,
            due_date DATETIME,
            status TEXT DEFAULT 'completed',
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'pending',
            FOREIGN KEY (member_id) REFERENCES members(id)
        );

        CREATE TABLE IF NOT EXISTS sale_items (
            id TEXT PRIMARY KEY NOT NULL,
            sale_id TEXT NOT NULL,
            product_id TEXT NOT NULL,
            quantity INTEGER NOT NULL,
            unit_price REAL NOT NULL,
            subtotal REAL NOT NULL,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            sync_status TEXT DEFAULT 'pending',
            FOREIGN KEY (sale_id) REFERENCES sales(id),
            FOREIGN KEY (product_id) REFERENCES products(id)
        );

        CREATE TABLE IF NOT EXISTS app_settings (
            id TEXT PRIMARY KEY NOT NULL,
            payload TEXT NOT NULL,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );

        INSERT OR IGNORE INTO app_settings (id, payload, updated_at) VALUES ('global', '{}', datetime('now'));
`
