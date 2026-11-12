package services

import (
	"database/sql"
	"time"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

// BiometricMatcher identifica una plantilla de huella contra la caché.
// Implementado en internal/biometric (Fase 5).
type BiometricMatcher interface {
	Identify(templateBase64 string) (memberID string, found bool, err error)
}

var matcher BiometricMatcher = unavailableMatcher{}

type unavailableMatcher struct{}

func (unavailableMatcher) Identify(string) (string, bool, error) {
	return "", false, apperr.Biometric("Servicio biométrico no disponible")
}

func SetBiometricMatcher(m BiometricMatcher) { matcher = m }

type AttendanceService struct{ db *sql.DB }

func NewAttendanceService(database *sql.DB) *AttendanceService {
	return &AttendanceService{db: database}
}

type memberCheck struct {
	id       string
	fullName string
	isActive sql.NullInt64
}

func (s *AttendanceService) getMemberCheck(memberID string) (*memberCheck, error) {
	row := s.db.QueryRow("SELECT id, full_name, is_active FROM members WHERE id = ?", memberID)
	var m memberCheck
	err := row.Scan(&m.id, &m.fullName, &m.isActive)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperr.Database(err)
	}
	return &m, nil
}

func (s *AttendanceService) countActivePlans(memberID string) (int64, error) {
	var n int64
	err := s.db.QueryRow(`
        SELECT COUNT(*)
        FROM payments
        WHERE member_id = ?
        AND sync_status != 'deleted'
        AND expiry_date >= date('now', 'localtime')`, memberID).Scan(&n)
	return n, apperr.Database(err)
}

func (s *AttendanceService) countAnyPayments(memberID string) (int64, error) {
	var n int64
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM payments WHERE member_id = ? AND sync_status != 'deleted'",
		memberID).Scan(&n)
	return n, apperr.Database(err)
}

func (s *AttendanceService) countAttendanceToday(memberID string) (int64, error) {
	var n int64
	err := s.db.QueryRow(`
        SELECT COUNT(*)
        FROM attendance
        WHERE member_id = ?
        AND check_in >= date('now', 'localtime')
        AND check_in < date('now', 'localtime', '+1 day')
        AND deleted_at IS NULL`, memberID).Scan(&n)
	return n, apperr.Database(err)
}

func (s *AttendanceService) insertAttendance(memberID string) (id, checkIn string, err error) {
	id = uuid.NewString()
	checkIn = time.Now().Format("2006-01-02 15:04:05")
	_, err = s.db.Exec("INSERT INTO attendance (id, member_id, check_in) VALUES (?, ?, ?)",
		id, memberID, checkIn)
	if err != nil {
		return "", "", apperr.Database(err)
	}
	return id, checkIn, nil
}

func (s *AttendanceService) RecordAttendance(memberID string) (*models.AttendanceRecord, error) {
	member, err := s.getMemberCheck(memberID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, apperr.Validation("Miembro no encontrado")
	}
	if member.isActive.Int64 == 0 {
		return nil, apperr.Validation("El miembro está inactivo")
	}

	active, err := s.countActivePlans(memberID)
	if err != nil {
		return nil, err
	}
	if active == 0 {
		any, err := s.countAnyPayments(memberID)
		if err != nil {
			return nil, err
		}
		if any > 0 {
			return nil, apperr.Validation("Membresía vencida. Por favor renueve su plan.")
		}
		return nil, apperr.Validation("No tiene ningún plan registrado.")
	}

	today, err := s.countAttendanceToday(memberID)
	if err != nil {
		return nil, err
	}
	if today > 0 {
		return nil, apperr.Validation("El miembro ya registró su asistencia hoy.")
	}

	attID, checkIn, err := s.insertAttendance(memberID)
	if err != nil {
		return nil, err
	}
	return &models.AttendanceRecord{
		ID:               attID,
		MemberID:         memberID,
		FullName:         member.fullName,
		CheckIn:          models.DateTimeOf(checkIn),
		Status:           "Presente",
		MembershipStatus: "active",
	}, nil
}

// ProcessFingerprintAttendance: registro de asistencia vía huella.
func (s *AttendanceService) ProcessFingerprintAttendance(template string) (*models.AttendanceRecord, error) {
	memberID, found, err := matcher.Identify(template)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, apperr.Validation("Huella no reconocida. Intente nuevamente o regístrese.")
	}

	member, err := s.getMemberCheck(memberID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, apperr.Validation("Miembro no encontrado")
	}

	active, err := s.countActivePlans(memberID)
	if err != nil {
		return nil, err
	}
	if active == 0 {
		any, err := s.countAnyPayments(memberID)
		if err != nil {
			return nil, err
		}
		if any > 0 {
			return nil, apperr.Validation("Hola %s, tu membresía ha vencido.", member.fullName)
		}
		return nil, apperr.Validation("Hola %s, no tienes un Plan Vigente Registrado.", member.fullName)
	}

	today, err := s.countAttendanceToday(memberID)
	if err != nil {
		return nil, err
	}
	if today > 0 {
		return nil, apperr.Validation("Hola %s, ya registraste tu asistencia hoy.", member.fullName)
	}

	attID, checkIn, err := s.insertAttendance(memberID)
	if err != nil {
		return nil, err
	}
	return &models.AttendanceRecord{
		ID:               attID,
		MemberID:         memberID,
		FullName:         member.fullName,
		CheckIn:          models.DateTimeOf(checkIn),
		Status:           "Presente",
		MembershipStatus: "active",
	}, nil
}

type IdentifiedMember struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
}

func (s *AttendanceService) IdentifyMemberByFingerprint(template string) (*IdentifiedMember, error) {
	memberID, found, err := matcher.Identify(template)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, apperr.Validation("Huella no reconocida.")
	}
	var fullName string
	if err := s.db.QueryRow("SELECT full_name FROM members WHERE id = ?", memberID).Scan(&fullName); err != nil {
		fullName = "Unknown"
	}
	return &IdentifiedMember{ID: memberID, FullName: fullName}, nil
}

func (s *AttendanceService) GetAttendanceHistory(fromDate string, toDate string, showDeleted *bool) ([]models.AttendanceRecord, error) {
	del := showDeleted != nil && *showDeleted
	var sqlText string
	if del {
		sqlText = `
        SELECT a.id, a.member_id, COALESCE(m.full_name, 'Cliente eliminado') as full_name, CAST(a.check_in AS TEXT) as check_in, 'Eliminado' as status, 'unknown' as membership_status
        FROM attendance a
        LEFT JOIN members m ON a.member_id = m.id
        WHERE a.check_in >= ? AND a.check_in < ? || ' 23:59:59'
          AND a.deleted_at IS NOT NULL
        ORDER BY a.check_in DESC`
	} else {
		sqlText = `
        SELECT a.id, a.member_id, COALESCE(m.full_name, 'Cliente eliminado') as full_name, CAST(a.check_in AS TEXT) as check_in, 'Presente' as status,
               CASE
                   WHEN EXISTS (
                       SELECT 1 FROM payments p
                       WHERE p.member_id = a.member_id
                       AND (p.sync_status IS NULL OR p.sync_status != 'deleted')
                       AND p.expiry_date >= date(a.check_in)
                   ) THEN 'active'
                   ELSE 'expired'
               END as membership_status
        FROM attendance a
        LEFT JOIN members m ON a.member_id = m.id
        WHERE a.check_in >= ? AND a.check_in < ? || ' 23:59:59'
          AND a.deleted_at IS NULL
          AND (a.sync_status IS NULL OR a.sync_status != 'deleted')
        ORDER BY a.check_in DESC`
	}
	rows, err := s.db.Query(sqlText, fromDate, toDate)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.AttendanceRecord{}
	for rows.Next() {
		var r models.AttendanceRecord
		if err := rows.Scan(&r.ID, &r.MemberID, &r.FullName, &r.CheckIn, &r.Status, &r.MembershipStatus); err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, r)
	}
	return out, apperr.Database(rows.Err())
}

func (s *AttendanceService) DeleteAttendance(id string) error {
	_, err := s.db.Exec(
		"UPDATE attendance SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?", id)
	return apperr.Database(err)
}
