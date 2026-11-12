package services

import (
	"database/sql"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type AuditService struct{ db *sql.DB }

func NewAuditService(database *sql.DB) *AuditService { return &AuditService{db: database} }

// CreateAuditLog es el helper usado por el resto de servicios (como en Rust).
func CreateAuditLog(database *sql.DB, dto models.CreateAuditLogDto) error {
	_, err := database.Exec(`
        INSERT INTO audit_logs (id, user_id, username, action, details, entity_type, entity_id)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), dto.UserID, dto.Username, dto.Action,
		nullStr(dto.Details), nullStr(dto.EntityType), nullStr(dto.EntityID),
	)
	return err
}

func (s *AuditService) GetAuditLogs(limit *int64, offset *int64) ([]models.AuditLog, error) {
	l := int64(50)
	if limit != nil {
		l = *limit
	}
	o := int64(0)
	if offset != nil {
		o = *offset
	}
	rows, err := s.db.Query(`
        SELECT id, user_id, username, action, details, entity_type, entity_id, CAST(created_at AS TEXT) as created_at, sync_status
        FROM audit_logs
        ORDER BY created_at DESC
        LIMIT ? OFFSET ?`, l, o)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.AuditLog{}
	for rows.Next() {
		var (
			a          models.AuditLog
			de, et, ei sql.NullString
		)
		if err := rows.Scan(&a.ID, &a.UserID, &a.Username, &a.Action, &de, &et, &ei, &a.CreatedAt, &a.SyncStatus); err != nil {
			return nil, apperr.Database(err)
		}
		a.Details, a.EntityType, a.EntityID = str(de), str(et), str(ei)
		out = append(out, a)
	}
	return out, apperr.Database(rows.Err())
}
