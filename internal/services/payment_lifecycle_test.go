package services_test

import (
	"testing"
	"time"

	"gympro/internal/models"
	"gympro/internal/services"
)

// TestPlanChangeReplacesPreviousPayment: registrar un pago que se cruza con el
// periodo de un pago vigente es un cambio de plan, no un cobro nuevo. El pago
// anterior debe desaparecer de la base en vez de quedar como historial.
func TestPlanChangeReplacesPreviousPayment(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Cambio Plan", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	first, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("primer pago: %v", err)
	}

	second, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 150, PlanName: ptrTo("Semanal"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 7,
	})
	if err != nil {
		t.Fatalf("pago de cambio de plan: %v", err)
	}

	var total int64
	if err := database.QueryRow("SELECT COUNT(*) FROM payments WHERE member_id = ?", member.ID).Scan(&total); err != nil {
		t.Fatalf("contar pagos: %v", err)
	}
	if total != 1 {
		t.Errorf("esperaba 1 pago tras el cambio de plan, hay %d", total)
	}

	var remaining string
	if err := database.QueryRow("SELECT id FROM payments WHERE member_id = ?", member.ID).Scan(&remaining); err != nil {
		t.Fatalf("pago restante: %v", err)
	}
	if remaining != second.ID {
		t.Errorf("el pago que sobrevive debía ser el nuevo (%s), quedó %s", second.ID, remaining)
	}

	var tombstones int64
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM sync_pending_deletions WHERE tabla = 'payments' AND registro_id = ?", first.ID,
	).Scan(&tombstones); err != nil {
		t.Fatalf("tombstones: %v", err)
	}
	if tombstones != 1 {
		t.Errorf("el pago borrado debía dejar tombstone para D1, hay %d", tombstones)
	}

	updated, err := members.GetMember(member.ID)
	if err != nil {
		t.Fatalf("get member: %v", err)
	}
	if updated.LastPaymentExpiryDate == nil || *updated.LastPaymentExpiryDate != second.ExpiryDate {
		t.Errorf("last_payment_expiry_date=%v, esperaba %s", updated.LastPaymentExpiryDate, second.ExpiryDate)
	}
}

// TestRenewalAfterExpiryKeepsHistory: un pago que empieza después del
// vencimiento anterior es una renovación normal y sí conserva el pago previo.
func TestRenewalAfterExpiryKeepsHistory(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Renovación", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	first, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("primer pago: %v", err)
	}

	renewalDate := time.Now().AddDate(0, 0, 30).Format("2006-01-02")
	if _, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: renewalDate, DurationDays: 30,
	}); err != nil {
		t.Fatalf("renovación: %v", err)
	}

	var total int64
	if err := database.QueryRow("SELECT COUNT(*) FROM payments WHERE member_id = ?", member.ID).Scan(&total); err != nil {
		t.Fatalf("contar pagos: %v", err)
	}
	if total != 2 {
		t.Errorf("la renovación debía conservar el pago anterior, hay %d pagos", total)
	}

	var stillThere int64
	if err := database.QueryRow("SELECT COUNT(*) FROM payments WHERE id = ?", first.ID).Scan(&stillThere); err != nil {
		t.Fatalf("pago anterior: %v", err)
	}
	if stillThere != 1 {
		t.Error("el pago anterior no debía borrarse en una renovación")
	}
}

// TestUpdatePaymentPreservesCreatedAt: created_at es la fecha de alta del
// cobro; reescribirla al editar reordenaba la tabla de pagos.
func TestUpdatePaymentPreservesCreatedAt(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Editado", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	created, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("pago: %v", err)
	}

	var before string
	if err := database.QueryRow("SELECT CAST(created_at AS TEXT) FROM payments WHERE id = ?", created.ID).Scan(&before); err != nil {
		t.Fatalf("created_at inicial: %v", err)
	}

	if _, err := payments.UpdatePayment(models.UpdatePaymentDto{
		ID: created.ID, Amount: 600, PaymentDate: today, DurationDays: 30,
	}); err != nil {
		t.Fatalf("update: %v", err)
	}

	var after string
	if err := database.QueryRow("SELECT CAST(created_at AS TEXT) FROM payments WHERE id = ?", created.ID).Scan(&after); err != nil {
		t.Fatalf("created_at final: %v", err)
	}
	if before != after {
		t.Errorf("created_at cambió al editar: %q -> %q", before, after)
	}
}

// TestUpdateOldPaymentDoesNotDesyncMember: editar un pago vencido no debe
// reactivar al miembro ni mover su vencimiento al del pago editado.
func TestUpdateOldPaymentDoesNotDesyncMember(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Dos Pagos", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	oldDate := time.Now().AddDate(0, -6, 0).Format("2006-01-02")
	old, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: oldDate, DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("pago viejo: %v", err)
	}
	current, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("pago vigente: %v", err)
	}

	if _, err := payments.UpdatePayment(models.UpdatePaymentDto{
		ID: old.ID, Amount: 500, PaymentDate: oldDate, DurationDays: 30,
	}); err != nil {
		t.Fatalf("editar pago viejo: %v", err)
	}

	updated, err := members.GetMember(member.ID)
	if err != nil {
		t.Fatalf("get member: %v", err)
	}
	if !updated.IsActive {
		t.Error("el miembro sigue teniendo un pago vigente: no debía quedar inactivo")
	}
	if updated.LastPaymentExpiryDate == nil || *updated.LastPaymentExpiryDate != current.ExpiryDate {
		t.Errorf("last_payment_expiry_date=%v, esperaba %s", updated.LastPaymentExpiryDate, current.ExpiryDate)
	}
}

// TestDeleteInactiveMembersPurgesRows: la limpieza de 4 meses borra de verdad
// al cliente, sus pagos y sus asistencias (con tombstones), no los deja como
// filas con deleted_at.
func TestDeleteInactiveMembersPurgesRows(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)
	attendance := services.NewAttendanceService(database)

	today := time.Now().Format("2006-01-02")
	stale, err := members.RegisterMember(models.CreateMemberDto{FullName: "Abandonó", RegistrationDate: "2024-01-01"})
	if err != nil {
		t.Fatalf("register stale: %v", err)
	}
	stalePayment, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: stale.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: "2024-01-01", DurationDays: 30,
	})
	if err != nil {
		t.Fatalf("pago viejo: %v", err)
	}
	active, err := members.RegisterMember(models.CreateMemberDto{FullName: "Vigente", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register active: %v", err)
	}
	if _, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: active.ID, Amount: 550, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	}); err != nil {
		t.Fatalf("pago vigente: %v", err)
	}
	if _, err := attendance.RecordAttendance(active.ID); err != nil {
		t.Fatalf("asistencia: %v", err)
	}

	deleted, err := members.DeleteInactiveMembers(4)
	if err != nil {
		t.Fatalf("limpieza: %v", err)
	}
	if deleted != 1 {
		t.Errorf("esperaba 1 cliente eliminado, got %d", deleted)
	}

	var membersLeft, paymentsLeft int64
	if err := database.QueryRow("SELECT COUNT(*) FROM members WHERE id = ?", stale.ID).Scan(&membersLeft); err != nil {
		t.Fatalf("contar miembros: %v", err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM payments WHERE id = ?", stalePayment.ID).Scan(&paymentsLeft); err != nil {
		t.Fatalf("contar pagos: %v", err)
	}
	if membersLeft != 0 || paymentsLeft != 0 {
		t.Errorf("la limpieza debía borrar físicamente: miembros=%d pagos=%d", membersLeft, paymentsLeft)
	}

	var tombstones int64
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM sync_pending_deletions WHERE registro_id IN (?, ?)", stale.ID, stalePayment.ID,
	).Scan(&tombstones); err != nil {
		t.Fatalf("tombstones: %v", err)
	}
	if tombstones != 2 {
		t.Errorf("esperaba tombstones de miembro y pago, hay %d", tombstones)
	}

	var activeLeft int64
	if err := database.QueryRow("SELECT COUNT(*) FROM members WHERE id = ?", active.ID).Scan(&activeLeft); err != nil {
		t.Fatalf("contar vigente: %v", err)
	}
	if activeLeft != 1 {
		t.Error("el cliente con pago vigente no debía eliminarse")
	}
}
