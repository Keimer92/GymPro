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

// activePaymentFilter deja fuera los pagos borrados (lógicamente) y los que el
// sync ya marcó como eliminados.
const activePaymentFilter = "deleted_at IS NULL AND (sync_status IS NULL OR sync_status != 'deleted')"

// hardDeletePayment borra la fila y deja su tombstone en la MISMA transacción:
// sin el tombstone el pago seguiría vivo en D1 y volvería en el próximo pull.
func hardDeletePayment(tx *sql.Tx, id string) error {
	if _, err := tx.Exec(
		"INSERT INTO sync_pending_deletions (tabla, registro_id) VALUES ('payments', ?)", id); err != nil {
		return apperr.Database(err)
	}
	_, err := tx.Exec("DELETE FROM payments WHERE id = ?", id)
	return apperr.Database(err)
}

// purgeOverlappingPayments elimina los pagos del miembro cuyo periodo se cruza
// con el nuevo [paymentDate, expiryDate]. Un cambio de plan no acumula
// historial: el pago anterior del mismo periodo se borra de la base en vez de
// quedar como una fila redundante.
func purgeOverlappingPayments(tx *sql.Tx, memberID, paymentDate, expiryDate, exceptID string) error {
	rows, err := tx.Query(`
        SELECT id FROM payments
        WHERE member_id = ?
          AND `+activePaymentFilter+`
          AND id != ?
          AND substr(payment_date, 1, 10) <= ?
          AND substr(expiry_date, 1, 10) >= ?`,
		memberID, exceptID, expiryDate, paymentDate)
	if err != nil {
		return apperr.Database(err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return apperr.Database(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return apperr.Database(err)
	}
	// Las filas se cierran antes de borrar: con una sola conexión (modernc)
	// escribir mientras el cursor sigue abierto bloquea la transacción.
	for _, id := range ids {
		if err := hardDeletePayment(tx, id); err != nil {
			return err
		}
	}
	return nil
}

// recomputeMemberStatus deriva is_active y last_payment_expiry_date del pago
// vivo con vencimiento más lejano. Antes se copiaba la fecha del pago recién
// creado/editado, así que editar un pago antiguo desincronizaba al miembro
// (incluso lo reactivaba con el plan ya vencido).
func recomputeMemberStatus(tx *sql.Tx, memberID string) error {
	var latest sql.NullString
	err := tx.QueryRow(`
        SELECT substr(expiry_date, 1, 10) FROM payments
        WHERE member_id = ? AND `+activePaymentFilter+`
        ORDER BY substr(expiry_date, 1, 10) DESC LIMIT 1`, memberID).Scan(&latest)
	if err != nil && err != sql.ErrNoRows {
		return apperr.Database(err)
	}
	if !latest.Valid || latest.String == "" {
		_, err = tx.Exec(
			"UPDATE members SET is_active = 0, last_payment_expiry_date = NULL, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
			memberID)
		return apperr.Database(err)
	}
	isActive := latest.String >= time.Now().UTC().Format("2006-01-02")
	_, err = tx.Exec(
		"UPDATE members SET is_active = ?, last_payment_expiry_date = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
		isActive, latest.String, memberID)
	return apperr.Database(err)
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

	tx, err := s.db.Begin()
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer tx.Rollback()

	if err := purgeOverlappingPayments(tx, payload.MemberID, payload.PaymentDate, expiryDate, ""); err != nil {
		return nil, err
	}

	_, err = tx.Exec(`
        INSERT INTO payments (id, member_id, user_id, amount, discount, plan_name, payment_date, payment_method, expiry_date, created_at, weight, sync_status)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending')`,
		id, payload.MemberID, nullStr(payload.UserID), payload.Amount, discount,
		nullStr(payload.PlanName), payload.PaymentDate, payload.PaymentMethod,
		expiryDate, now, nullF64(payload.Weight),
	)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if err := recomputeMemberStatus(tx, payload.MemberID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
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

	tx, err := s.db.Begin()
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer tx.Rollback()

	// Si el pago editado cambia de plan y ahora pisa el periodo de otro pago
	// vigente, ese otro se borra: no se acumulan dos cobros para el mismo plan.
	if err := purgeOverlappingPayments(tx, existing.MemberID, payload.PaymentDate, expiryDate, existing.ID); err != nil {
		return nil, err
	}

	// created_at NO se reescribe: es la fecha de alta del cobro y el listado
	// ordena por ella; sobrescribirla reordenaba la tabla al editar.
	_, err = tx.Exec(`
        UPDATE payments
        SET amount = ?, discount = ?, plan_name = ?, payment_date = ?, expiry_date = ?, weight = ?, user_id = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending'
        WHERE id = ?`,
		payload.Amount, discount, nullStr(payload.PlanName), payload.PaymentDate,
		expiryDate, nullF64(payload.Weight), nullStr(userID), payload.ID,
	)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if err := recomputeMemberStatus(tx, existing.MemberID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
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
		CreatedAt:     existing.CreatedAt,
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

	tx, err := s.db.Begin()
	if err != nil {
		return apperr.Database(err)
	}
	defer tx.Rollback()

	// El borrado es físico: la app no permite restaurar un pago y las filas con
	// deleted_at sólo acumulaban basura. El tombstone mantiene D1 en sincronía.
	if err := hardDeletePayment(tx, id); err != nil {
		return err
	}
	if err := recomputeMemberStatus(tx, payment.MemberID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return apperr.Database(err)
	}
	return nil
}
