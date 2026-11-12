package services

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type MemberService struct{ db *sql.DB }

func NewMemberService(database *sql.DB) *MemberService { return &MemberService{db: database} }

const memberListItemCols = `m.id, m.full_name, m.email, m.phone, m.sex,
	m.registration_date, CAST(m.created_at AS TEXT) as created_at, CAST(m.updated_at AS TEXT) as updated_at,
	'pending' as sync_status, CAST(m.deleted_at AS TEXT) as deleted_at, m.is_active, m.last_payment_expiry_date,
	CASE WHEN m.fingerprint_id IS NOT NULL THEN 1 ELSE 0 END as has_fingerprint`

// CAST(... AS TEXT) preserva el texto de las columnas DATETIME: sin él, modernc
// las entrega como time.Time y database/sql las reformatearía en RFC3339.
const memberFullCols = `m.id, m.full_name, m.email, m.phone, m.sex, m.fingerprint_id,
	m.registration_date, CAST(m.created_at AS TEXT) as created_at, CAST(m.updated_at AS TEXT) as updated_at,
	m.is_active, m.sync_status, CAST(m.deleted_at AS TEXT) as deleted_at, m.last_payment_expiry_date`

func scanMemberListItem(scan func(dest ...any) error) (models.MemberListItem, error) {
	var (
		m   models.MemberListItem
		fe  sql.NullString
		em  sql.NullString
		_ph sql.NullString
		sx  sql.NullString
	)
	err := scan(&m.ID, &m.FullName, &em, &_ph, &sx,
		&m.RegistrationDate, &m.CreatedAt, &m.UpdatedAt, &m.SyncStatus,
		&m.DeletedAt, &m.IsActive, &fe, &m.HasFingerprint)
	m.Email, m.Phone, m.Sex, m.LastPaymentExpiryDate = str(em), str(_ph), str(sx), str(fe)
	return m, err
}

func (s *MemberService) RegisterMember(payload models.CreateMemberDto) (*models.Member, error) {
	id := uuid.NewString()
	ahora := time.Now().UTC()
	now := ahora.Format(time.RFC3339Nano)
	sello := syncStamp(ahora)

	_, err := s.db.Exec(`
        INSERT INTO members (id, full_name, email, phone, sex, fingerprint_id, registration_date, created_at, updated_at, is_active, sync_status, last_payment_expiry_date)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		id, payload.FullName, nullStr(payload.Email), nullStr(payload.Phone), nullStr(payload.Sex),
		nullStr(payload.FingerprintID), payload.RegistrationDate, now, sello, "pending", nil,
	)
	if err != nil {
		return nil, apperr.Database(err)
	}
	sharedCache.UpdateCache(id, payload.FingerprintID)

	return &models.Member{
		ID:               id,
		FullName:         payload.FullName,
		Email:            payload.Email,
		Phone:            payload.Phone,
		Sex:              payload.Sex,
		FingerprintID:    payload.FingerprintID,
		RegistrationDate: payload.RegistrationDate,
		CreatedAt:        models.DateTimeOf(now),
		UpdatedAt:        models.DateTimeOf(sello),
		IsActive:         false,
		SyncStatus:       "pending",
	}, nil
}

func (s *MemberService) RegisterMembersBulk(payloads []models.CreateMemberDto) error {
	ahora := time.Now().UTC()
	now := ahora.Format(time.RFC3339Nano)
	sello := syncStamp(ahora)
	for _, p := range payloads {
		id := uuid.NewString()
		_, err := s.db.Exec(`
            INSERT INTO members (id, full_name, email, phone, sex, fingerprint_id, registration_date, created_at, updated_at, is_active, sync_status, last_payment_expiry_date)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
			id, p.FullName, nullStr(p.Email), nullStr(p.Phone), nullStr(p.Sex),
			nullStr(p.FingerprintID), p.RegistrationDate, now, sello, "pending", nil,
		)
		if err != nil {
			return apperr.Database(err)
		}
	}
	return nil
}

func (s *MemberService) GetMembers() ([]models.MemberListItem, error) {
	rows, err := s.db.Query("SELECT " + memberListItemCols + `
        FROM members m
        WHERE m.deleted_at IS NULL
        ORDER BY m.created_at DESC`)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.MemberListItem{}
	for rows.Next() {
		m, err := scanMemberListItem(rows.Scan)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, m)
	}
	return out, apperr.Database(rows.Err())
}

func (s *MemberService) GetMembersPaginated(page *int64, pageSize *int64, search *string) (*models.PaginatedMembers, error) {
	p := clampPage(page)
	size := clampPageSize(pageSize)
	offset := (p - 1) * size

	var pattern *string
	if search != nil && *search != "" {
		pl := "%" + *search + "%"
		pattern = &pl
	}

	var total int64
	if pattern != nil {
		if err := s.db.QueryRow(
			"SELECT COUNT(*) FROM members WHERE deleted_at IS NULL AND (full_name LIKE ? OR email LIKE ? OR phone LIKE ?)",
			*pattern, *pattern, *pattern,
		).Scan(&total); err != nil {
			return nil, apperr.Database(err)
		}
	} else {
		if err := s.db.QueryRow("SELECT COUNT(*) FROM members WHERE deleted_at IS NULL").Scan(&total); err != nil {
			return nil, apperr.Database(err)
		}
	}

	query := "SELECT " + memberListItemCols + " FROM members m WHERE m.deleted_at IS NULL"
	args := []any{}
	if pattern != nil {
		query += " AND (m.full_name LIKE ? OR m.email LIKE ? OR m.phone LIKE ?)"
		args = append(args, *pattern, *pattern, *pattern)
	}
	query += " ORDER BY m.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, size, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	members := []models.MemberListItem{}
	for rows.Next() {
		m, err := scanMemberListItem(rows.Scan)
		if err != nil {
			return nil, apperr.Database(err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Database(err)
	}

	return &models.PaginatedMembers{
		Members:    members,
		Total:      total,
		Page:       p,
		PageSize:   size,
		TotalPages: ceilDiv(total, size),
	}, nil
}

func clampPage(page *int64) int64 {
	p := int64(1)
	if page != nil && *page > 1 {
		p = *page
	}
	return p
}

func clampPageSize(size *int64) int64 {
	s := int64(50)
	if size != nil {
		s = *size
	}
	if s < 10 {
		s = 10
	}
	if s > 200 {
		s = 200
	}
	return s
}

func (s *MemberService) GetMember(id string) (*models.Member, error) {
	row := s.db.QueryRow("SELECT "+memberFullCols+`
        FROM members m
        WHERE m.id = ? AND m.deleted_at IS NULL`, id)
	var (
		m               models.Member
		fid             sql.NullString
		em, ph, sx, lpe sql.NullString
	)
	err := row.Scan(&m.ID, &m.FullName, &em, &ph, &sx, &fid,
		&m.RegistrationDate, &m.CreatedAt, &m.UpdatedAt,
		&m.IsActive, &m.SyncStatus, &m.DeletedAt, &lpe)
	if err == sql.ErrNoRows {
		return nil, apperr.NotFound("Miembro no encontrado")
	}
	if err != nil {
		return nil, apperr.Database(err)
	}
	m.Email, m.Phone, m.Sex, m.FingerprintID, m.LastPaymentExpiryDate =
		str(em), str(ph), str(sx), str(fid), str(lpe)
	return &m, nil
}

func (s *MemberService) UpdateMember(payload models.UpdateMemberDto) (*models.Member, error) {
	sello := syncStamp(time.Now())
	_, err := s.db.Exec(`
        UPDATE members
        SET full_name = ?, email = ?, phone = ?, sex = ?, fingerprint_id = ?, registration_date = ?, updated_at = ?, sync_status = 'pending'
        WHERE id = ?`,
		payload.FullName, nullStr(payload.Email), nullStr(payload.Phone), nullStr(payload.Sex),
		nullStr(payload.FingerprintID), payload.RegistrationDate, sello, payload.ID,
	)
	if err != nil {
		return nil, apperr.Database(err)
	}
	sharedCache.UpdateCache(payload.ID, payload.FingerprintID)
	return s.GetMemberAny(payload.ID)
}

// GetMemberAny es como get_member de Rust pero sin el filtro deleted_at
// (update_member re-fetcha por id a secas).
func (s *MemberService) GetMemberAny(id string) (*models.Member, error) {
	row := s.db.QueryRow("SELECT "+memberFullCols+" FROM members m WHERE m.id = ?", id)
	var (
		m               models.Member
		fid             sql.NullString
		em, ph, sx, lpe sql.NullString
	)
	err := row.Scan(&m.ID, &m.FullName, &em, &ph, &sx, &fid,
		&m.RegistrationDate, &m.CreatedAt, &m.UpdatedAt,
		&m.IsActive, &m.SyncStatus, &m.DeletedAt, &lpe)
	if err != nil {
		return nil, apperr.Database(err)
	}
	m.Email, m.Phone, m.Sex, m.FingerprintID, m.LastPaymentExpiryDate =
		str(em), str(ph), str(sx), str(fid), str(lpe)
	return &m, nil
}

func (s *MemberService) DeleteMember(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return apperr.Database(err)
	}
	defer tx.Rollback()
	for _, q := range []string{
		"UPDATE payments SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE member_id = ?",
		"UPDATE attendance SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE member_id = ?",
		"UPDATE members SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return apperr.Database(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return apperr.Database(err)
	}
	sharedCache.UpdateCache(id, nil)
	return nil
}

func (s *MemberService) softDeleteMembers(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	ph := placeholders(ids)
	qa := argsOf(ids)
	for _, q := range []string{
		fmt.Sprintf("UPDATE payments SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE member_id IN (%s)", ph),
		fmt.Sprintf("UPDATE attendance SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE member_id IN (%s)", ph),
		fmt.Sprintf("UPDATE members SET sync_status = 'pending', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id IN (%s)", ph),
	} {
		if _, err := s.db.Exec(q, qa...); err != nil {
			return apperr.Database(err)
		}
	}
	for _, id := range ids {
		sharedCache.UpdateCache(id, nil)
	}
	return nil
}

func (s *MemberService) DeleteMembersBulk(ids []string) error {
	return s.softDeleteMembers(ids)
}

func (s *MemberService) DeleteInactiveMembers(months int64) (int64, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -int(months*30)).Format("2006-01-02")
	rows, err := s.db.Query(`
        SELECT id FROM members
        WHERE deleted_at IS NULL
          AND sync_status != 'deleted'
          AND (COALESCE(last_payment_expiry_date, registration_date) < ?)`, cutoff)
	if err != nil {
		return 0, apperr.Database(err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, apperr.Database(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if len(ids) == 0 {
		return 0, nil
	}
	if err := s.softDeleteMembers(ids); err != nil {
		return 0, err
	}
	return int64(len(ids)), nil
}

func (s *MemberService) ExportMembersToExcel() (string, error) {
	rows, err := s.db.Query("SELECT " + memberListItemCols + `
        FROM members m
        WHERE m.deleted_at IS NULL
        ORDER BY m.full_name ASC`)
	if err != nil {
		return "", apperr.Database(err)
	}
	defer rows.Close()

	var b []byte
	b = append(b, 0xEF, 0xBB, 0xBF)
	b = append(b, "ID,Nombre Completo,Teléfono,Email,Sexo,Fecha de Registro,Último Pago,Tiene Huella,Estado\n"...)
	today := time.Now().Format("2006-01-02")
	for rows.Next() {
		m, err := scanMemberListItem(rows.Scan)
		if err != nil {
			return "", apperr.Database(err)
		}
		status := "Sin pagos"
		if m.LastPaymentExpiryDate != nil {
			d := *m.LastPaymentExpiryDate
			if len(d) >= 10 {
				d = d[:10]
			}
			switch {
			case len(d) == 10 && d >= today:
				status = "Activo"
			case len(d) == 10:
				status = "Vencido"
			default:
				status = "Sin información"
			}
		}
		fingerprint := "No"
		if m.HasFingerprint == 1 {
			fingerprint = "Sí"
		}
		line := fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			escapeCSV(m.ID), escapeCSV(m.FullName),
			escapeCSV(derefOr(m.Phone, "")), escapeCSV(derefOr(m.Email, "")),
			escapeCSV(derefOr(m.Sex, "")), escapeCSV(m.RegistrationDate),
			escapeCSV(derefOr(m.LastPaymentExpiryDate, "")), fingerprint, escapeCSV(status))
		b = append(b, line...)
	}
	if err := rows.Err(); err != nil {
		return "", apperr.Database(err)
	}

	docDir, err := os.UserHomeDir()
	if err != nil {
		return "", apperr.Internal("No se pudo obtener la carpeta de documentos")
	}
	gymFolder := filepath.Join(docDir, "Documents", "GymPro")
	if err := os.MkdirAll(gymFolder, 0o755); err != nil {
		return "", apperr.Internal("%s", err)
	}
	name := fmt.Sprintf("Clientes_Export_%s.csv", time.Now().Format("20060102_150405"))
	path := filepath.Join(gymFolder, name)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return "", apperr.Internal("%s", err)
	}
	return path, nil
}

func escapeCSV(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}
