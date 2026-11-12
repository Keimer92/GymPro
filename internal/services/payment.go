package services

import (
	"database/sql"

	"time"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type PaymentService struct{ db *sql.DB }

func NewPaymentService(database *sql.DB) *PaymentService { return &PaymentService{db: database} }

func computeExpiry(paymentDate string, durationDays int32) string {
	d, err := time.Parse("2006-01-02", paymentDate)
	if err != nil {
		d = time.Now().UTC()
	}
	expiryDays := int64(durationDays) - 1
	if expiryDays < 0 {
		expiryDays = 0
	}
	return d.AddDate(0, 0, int(expiryDays)).Format("2006-01-02")
}

const paymentWithMemberCols = `p.id, p.member_id, COALESCE(m.full_name, 'Miembro Eliminado') as full_name,
	p.amount, p.discount, p.plan_name, p.payment_date, p.payment_method,
	p.expiry_date, CAST(p.created_at AS TEXT) as created_at, u.full_name as user_name, u.id as user_id,
	p.weight, p.sync_status`

func scanPaymentWithMember(scan func(dest ...any) error) (models.PaymentWithMember, error) {
	var (
		p   models.PaymentWithMember
		pn  sql.NullString
		un  sql.NullString
		uid sql.NullString
		w   sql.NullFloat64
	)
	err := scan(&p.ID, &p.MemberID, &p.FullName, &p.Amount, &p.Discount, &pn,
		&p.PaymentDate, &p.PaymentMethod, &p.ExpiryDate, &p.CreatedAt,
		&un, &uid, &w, &p.SyncStatus)
	p.PlanName, p.UserName, p.UserID, p.Weight = str(pn), str(un), str(uid), f64p(w)
	return p, err
}

func (s *PaymentService) CreatePayment(payload models.CreatePaymentDto) (*models.Payment, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	expiryDate := computeExpiry(payload.PaymentDate, payload.DurationDays)
	discount := derefOrF(payload.Discount, 0.0)

	_, err := s.db.Exec(`
        INSERT INTO payments (id, member_id, user_id, amount, discount, plan_name, payment_date, payment_method, expiry_date, created_at, weight, sync_status)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending')`,
		id, payload.MemberID, nullStr(payload.UserID), payload.Amount, discount,
		nullStr(payload.PlanName), payload.PaymentDate, payload.PaymentMethod,
		expiryDate, now, nullF64(payload.Weight),
	)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if _, err := s.db.Exec(
		"UPDATE members SET is_active = 1, last_payment_expiry_date = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
		expiryDate, payload.MemberID,
	); err != nil {
		return nil, apperr.Database(err)
	}

	return &models.Payment{
		ID:            id,
		MemberID:      payload.MemberID,
		UserID:        payload.UserID,
		Amount:        payload.Amount,
		Discount:      discount,
		PlanName:      payload.PlanName,
		PaymentDate:   payload.PaymentDate,
		PaymentMethod: payload.PaymentMethod,
		ExpiryDate:    expiryDate,
		CreatedAt:     models.DateTimeOf(now),
		Weight:        payload.Weight,
		SyncStatus:    "pending",
	}, nil
}

func (s *PaymentService) GetPayments() ([]models.PaymentWithMember, error) {
	rows, err := s.db.Query("SELECT " + paymentWithMemberCols + `
        FROM payments p
        LEFT JOIN members m ON p.member_id = m.id
        LEFT JOIN users u ON p.user_id = u.id
        WHERE p.deleted_at IS NULL AND p.sync_status != 'deleted'
        ORDER BY p.payment_date DESC`)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.PaymentWithMember{}
	for rows.Next() {
		p, err := scanPaymentWithMember(rows.Scan)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, p)
	}
	return out, apperr.Database(rows.Err())
}

func (s *PaymentService) GetPaymentsPaginated(page *int64, pageSize *int64, search *string, memberID *string, planNameFilter *string) (*models.PaginatedPayments, error) {
	p := clampPage(page)
	size := clampPageSize(pageSize)
	offset := (p - 1) * size

	var pattern *string
	if search != nil && *search != "" {
		pl := "%" + *search + "%"
		pattern = &pl
	}

	baseCount := `FROM payments p LEFT JOIN members m ON p.member_id = m.id WHERE p.deleted_at IS NULL AND p.sync_status != 'deleted'`
	countArgs := paymentFilterArgs(pattern, memberID, planNameFilter)
	where := paymentFilterClause(pattern, memberID, planNameFilter)

	var total int64
	if err := s.db.QueryRow("SELECT COUNT(*) "+baseCount+where, countArgs...).Scan(&total); err != nil {
		return nil, apperr.Database(err)
	}

	listBase := `
        FROM payments p
        LEFT JOIN members m ON p.member_id = m.id
        LEFT JOIN users u ON p.user_id = u.id
        WHERE p.deleted_at IS NULL AND p.sync_status != 'deleted'`
	listArgs := append(append([]any{}, countArgs...), size, offset)
	rows, err := s.db.Query("SELECT "+paymentWithMemberCols+" "+listBase+
		paymentFilterClause(pattern, memberID, planNameFilter)+
		" ORDER BY p.created_at DESC LIMIT ? OFFSET ?", listArgs...)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	payments := []models.PaymentWithMember{}
	for rows.Next() {
		pm, err := scanPaymentWithMember(rows.Scan)
		if err != nil {
			return nil, apperr.Database(err)
		}
		payments = append(payments, pm)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Database(err)
	}

	return &models.PaginatedPayments{
		Payments:   payments,
		Total:      total,
		Page:       p,
		PageSize:   size,
		TotalPages: ceilDiv(total, size),
	}, nil
}

func paymentFilterClause(pattern, memberID, planName *string) string {
	w := ""
	if pattern != nil {
		w += " AND (m.full_name LIKE ? OR p.plan_name LIKE ?)"
	}
	if memberID != nil && *memberID != "" {
		w += " AND p.member_id = ?"
	}
	if planName != nil && *planName != "" {
		w += " AND trim(p.plan_name) LIKE ? COLLATE NOCASE"
	}
	return w
}

func paymentFilterArgs(pattern, memberID, planName *string) []any {
	var args []any
	if pattern != nil {
		args = append(args, *pattern, *pattern)
	}
	if memberID != nil && *memberID != "" {
		args = append(args, *memberID)
	}
	if planName != nil && *planName != "" {
		args = append(args, *planName)
	}
	return args
}

func (s *PaymentService) getRawPayment(id string) (*models.Payment, error) {
	row := s.db.QueryRow(`
        SELECT id, member_id, user_id, amount, discount, plan_name, payment_date,
               payment_method, expiry_date, CAST(created_at AS TEXT), weight, sync_status
        FROM payments WHERE id = ?`, id)
	var (
		p   models.Payment
		uid sql.NullString
		pn  sql.NullString
		w   sql.NullFloat64
	)
	err := row.Scan(&p.ID, &p.MemberID, &uid, &p.Amount, &p.Discount, &pn,
		&p.PaymentDate, &p.PaymentMethod, &p.ExpiryDate, &p.CreatedAt, &w, &p.SyncStatus)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperr.Database(err)
	}
	p.UserID, p.PlanName, p.Weight = str(uid), str(pn), f64p(w)
	return &p, nil
}

func (s *PaymentService) UpdatePayment(payload models.UpdatePaymentDto) (*models.Payment, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	expiryDate := computeExpiry(payload.PaymentDate, payload.DurationDays)

	existing, err := s.getRawPayment(payload.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, apperr.Validation("Pago no encontrado")
	}

	userID := firstNonNullStr(payload.UserID, existing.UserID)
	discount := derefOrF(payload.Discount, 0.0)

	_, err = s.db.Exec(`
        UPDATE payments
        SET amount = ?, discount = ?, plan_name = ?, payment_date = ?, expiry_date = ?, created_at = ?, weight = ?, user_id = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending'
        WHERE id = ?`,
		payload.Amount, discount, nullStr(payload.PlanName), payload.PaymentDate,
		expiryDate, now, nullF64(payload.Weight), nullStr(userID), payload.ID,
	)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if _, err := s.db.Exec(
		"UPDATE members SET is_active = 1, last_payment_expiry_date = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
		expiryDate, existing.MemberID,
	); err != nil {
		return nil, apperr.Database(err)
	}

	return &models.Payment{
		ID:            existing.ID,
		MemberID:      existing.MemberID,
		UserID:        userID,
		Amount:        payload.Amount,
		Discount:      discount,
		PlanName:      payload.PlanName,
		PaymentDate:   payload.PaymentDate,
		PaymentMethod: existing.PaymentMethod,
		ExpiryDate:    expiryDate,
		CreatedAt:     models.DateTimeOf(now),
		Weight:        payload.Weight,
		SyncStatus:    "pending",
	}, nil
}

func (s *PaymentService) DeletePayment(id string) error {
	payment, err := s.getRawPayment(id)
	if err != nil {
		return err
	}
	if payment == nil {
		return apperr.Validation("Pago no encontrado")
	}
	memberID := payment.MemberID

	if _, err := s.db.Exec(
		"UPDATE payments SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?", id,
	); err != nil {
		return apperr.Database(err)
	}

	var latest sql.NullString
	err = s.db.QueryRow(
		"SELECT expiry_date FROM payments WHERE member_id = ? AND deleted_at IS NULL AND sync_status != 'deleted' ORDER BY expiry_date DESC LIMIT 1",
		memberID,
	).Scan(&latest)
	if err != nil && err != sql.ErrNoRows {
		return apperr.Database(err)
	}

	if latest.Valid {
		d := latest.String
		if len(d) >= 10 {
			d = d[:10]
		}
		isActive := d >= time.Now().UTC().Format("2006-01-02")
		_, err = s.db.Exec(
			"UPDATE members SET is_active = ?, last_payment_expiry_date = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
			isActive, latest.String, memberID)
	} else {
		_, err = s.db.Exec(
			"UPDATE members SET is_active = 0, last_payment_expiry_date = NULL, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
			memberID)
	}
	if err != nil {
		return apperr.Database(err)
	}
	return nil
}
