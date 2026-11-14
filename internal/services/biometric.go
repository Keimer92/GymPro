package services

import (
	"database/sql"
	"encoding/base64"

	"gympro/internal/apperr"
	"gympro/internal/biometric"
	"gympro/internal/models"

	"github.com/google/uuid"
)

// BiometricService es la superficie de comandos de biometría. Delega en el
// Manager compartido: los textos de error viajan verbatim desde el backend
// Rust porque el frontend los muestra/compara tal cual.
type BiometricService struct {
	db *sql.DB
}

func NewBiometricService(database *sql.DB) *BiometricService {
	return &BiometricService{db: database}
}

func (s *BiometricService) manager() *biometric.Manager {
	return biometric.Shared(s.db)
}

func (s *BiometricService) StartFingerprintCapture() (*models.CaptureResult, error) {
	return s.manager().Capture()
}

func (s *BiometricService) StartBackgroundScan() error {
	return s.manager().StartBackgroundScan()
}

func (s *BiometricService) StopBackgroundScan() error {
	return s.manager().StopBackgroundScan()
}

// GetSensorStatus devuelve el estado real del lector tal como lo observó el
// escaneo de fondo (conectado, desconectado, no disponible o iniciando).
func (s *BiometricService) GetSensorStatus() biometric.SensorStatus {
	return s.manager().Status()
}

// RegisterFingerprint almacena la plantilla (base64 → BLOB), como el INSERT
// RETURNING de commands/biometrics.rs.
func (s *BiometricService) RegisterFingerprint(data models.CreateFingerprintDto) (*models.UserFingerprint, error) {
	templateBytes, err := base64.StdEncoding.DecodeString(data.TemplateData)
	if err != nil {
		return nil, apperr.Biometric("Invalid base64 template: %v", err)
	}

	var fp models.UserFingerprint
	err = s.db.QueryRow(
		`INSERT INTO user_fingerprints (id, user_id, template_data, sync_status)
         VALUES (?, ?, ?, 'pending')
         RETURNING id, user_id, template_data, created_at`,
		uuid.NewString(), data.UserID, templateBytes,
	).Scan(&fp.ID, &fp.UserID, &fp.TemplateData, &fp.CreatedAt)
	if err != nil {
		return nil, apperr.Database(err)
	}
	fp.SyncStatus = "pending"
	return &fp, nil
}

func (s *BiometricService) VerifyFingerprint(templateData string) (*string, error) {
	userID, found, err := s.manager().VerifyUserFingerprint(templateData)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return &userID, nil
}

func (s *BiometricService) FuseEnrollmentTemplates(templates []string) (string, error) {
	return biometric.FuseEnrollmentTemplates(templates)
}

func (s *BiometricService) DeleteFingerprint(id string) error {
	_, err := s.db.Exec("UPDATE user_fingerprints SET sync_status = 'deleted' WHERE id = ?", id)
	return apperr.Database(err)
}

// GetUserFingerprints: Rust seleccionaba sin sync_status y su FromRow exigía
// la columna (comando roto en el original); aquí se trae con COALESCE para
// no reproducir el fallo.
func (s *BiometricService) GetUserFingerprints(userID string) ([]models.UserFingerprint, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, template_data, created_at, COALESCE(sync_status, 'pending')
         FROM user_fingerprints
         WHERE user_id = ? AND (sync_status IS NULL OR sync_status != 'deleted')`,
		userID)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()

	out := []models.UserFingerprint{}
	for rows.Next() {
		var fp models.UserFingerprint
		if err := rows.Scan(&fp.ID, &fp.UserID, &fp.TemplateData, &fp.CreatedAt, &fp.SyncStatus); err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, fp)
	}
	return out, apperr.Database(rows.Err())
}
