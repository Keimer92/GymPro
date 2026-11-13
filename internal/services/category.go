package services

import (
	"database/sql"
	"strings"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type CategoryService struct{ db *sql.DB }

func NewCategoryService(database *sql.DB) *CategoryService {
	return &CategoryService{db: database}
}

func scanCategory(row interface{ Scan(...any) error }) (models.Category, error) {
	var (
		c   models.Category
		des sql.NullString
	)
	err := row.Scan(&c.ID, &c.Name, &des, &c.CreatedAt, &c.SyncStatus)
	c.Description = str(des)
	return c, err
}

func (s *CategoryService) GetCategories() ([]models.Category, error) {
	rows, err := s.db.Query(`
        SELECT id, name, description, CAST(created_at AS TEXT) as created_at, sync_status
        FROM categories
        WHERE deleted_at IS NULL
        ORDER BY name ASC`)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, c)
	}
	return out, apperr.Database(rows.Err())
}

func (s *CategoryService) CreateCategory(category models.CreateCategoryDto) (*models.Category, error) {
	id := uuid.NewString()
	row := s.db.QueryRow(`
        INSERT INTO categories (id, name, description, sync_status)
        VALUES (?, ?, ?, 'pending')
        RETURNING id, name, description, CAST(created_at AS TEXT) as created_at, sync_status`,
		id, category.Name, nullStr(category.Description))
	c, err := scanCategory(row)
	if err != nil {
		return nil, apperr.Database(err)
	}
	return &c, nil
}

func (s *CategoryService) UpdateCategory(id string, category models.UpdateCategoryDto) (*models.Category, error) {
	var nameVal any
	if category.Name != nil {
		nameVal = *category.Name
	}
	row := s.db.QueryRow(`
        UPDATE categories
        SET
            name = COALESCE(?, name),
            description = COALESCE(?, description),
            updated_at = CURRENT_TIMESTAMP,
            sync_status = 'pending'
        WHERE id = ?
        RETURNING id, name, description, CAST(created_at AS TEXT) as created_at, sync_status`,
		nameVal, nullStr(category.Description), id)
	c, err := scanCategory(row)
	if err != nil {
		return nil, apperr.Database(err)
	}
	return &c, nil
}

func (s *CategoryService) DeleteCategory(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return apperr.Database(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		"UPDATE products SET category = NULL, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE category IN (SELECT name FROM categories WHERE id = ?)", id,
	); err != nil {
		return apperr.Database(err)
	}
	if _, err := tx.Exec(
		"UPDATE categories SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?", id,
	); err != nil {
		return apperr.Database(err)
	}
	return apperr.Database(tx.Commit())
}

type SettingsService struct{ db *sql.DB }

func NewSettingsService(database *sql.DB) *SettingsService {
	return &SettingsService{db: database}
}

func (s *SettingsService) GetPlans() ([]models.PricingPlan, error) {
	rows, err := s.db.Query(
		"SELECT id, name, price, duration_days, sync_status FROM pricing_plans ORDER BY duration_days ASC")
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.PricingPlan{}
	for rows.Next() {
		var p models.PricingPlan
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.DurationDays, &p.SyncStatus); err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, p)
	}
	return out, apperr.Database(rows.Err())
}

func (s *SettingsService) UpdatePlanPrice(payload models.UpdatePlanDto) (*models.PricingPlan, error) {
	var p models.PricingPlan
	err := s.db.QueryRow(
		"UPDATE pricing_plans SET price = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ? RETURNING id, name, price, duration_days, sync_status",
		payload.Price, payload.ID,
	).Scan(&p.ID, &p.Name, &p.Price, &p.DurationDays, &p.SyncStatus)
	if err != nil {
		return nil, apperr.Database(err)
	}
	return &p, nil
}

// AppSettings guarda toda la configuración global de la app (color de acento,
// tema, recibo, recordatorios de WhatsApp, identidad, etc.) en una sola fila
// JSON. Viaja con el sync (ver syncschema) para que cualquier dispositivo
// sincronizado mantenga la misma configuración. El frontend decide qué campos
// incluir; aquí solo persistimos el blob.
const appSettingsID = "global"

func (s *SettingsService) GetAppSettings() (string, error) {
	var payload string
	err := s.db.QueryRow(
		"SELECT payload FROM app_settings WHERE id = ?", appSettingsID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "{}", nil
	}
	if err != nil {
		return "{}", apperr.Database(err)
	}
	if strings.TrimSpace(payload) == "" {
		return "{}", nil
	}
	return payload, nil
}

func (s *SettingsService) SaveAppSettings(payload string) error {
	if strings.TrimSpace(payload) == "" {
		payload = "{}"
	}
	_, err := s.db.Exec(
		`INSERT INTO app_settings (id, payload, updated_at) VALUES (?, ?, datetime('now'))
		 ON CONFLICT(id) DO UPDATE SET payload = excluded.payload, updated_at = datetime('now')`,
		appSettingsID, payload)
	if err != nil {
		return apperr.Database(err)
	}
	return nil
}
