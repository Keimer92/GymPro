package services_test

import (
	"testing"
	"time"

	"gympro/internal/models"
	"gympro/internal/services"
)

// Las series del resumen siempre traen la ventana completa, con ceros en los
// días sin movimientos, y el desglose por plan de los clientes activos.
func TestDashboardSeries(t *testing.T) {
	database := openTestDB(t)
	members := services.NewMemberService(database)
	payments := services.NewPaymentService(database)
	attendance := services.NewAttendanceService(database)
	dashboard := services.NewDashboardService(database)

	today := time.Now().Format("2006-01-02")
	member, err := members.RegisterMember(models.CreateMemberDto{FullName: "Serie Dash", RegistrationDate: today})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := payments.CreatePayment(models.CreatePaymentDto{
		MemberID: member.ID, Amount: 120, PlanName: ptrTo("Mensual"),
		PaymentMethod: "efectivo", PaymentDate: today, DurationDays: 30,
	}); err != nil {
		t.Fatalf("payment: %v", err)
	}
	if _, err := attendance.RecordAttendance(member.ID); err != nil {
		t.Fatalf("attendance: %v", err)
	}
	if _, err := database.Exec(
		`INSERT INTO sales (id, total_amount, date) VALUES (?, ?, ?)`,
		"sale-serie", 45.5, today+" 10:00:00",
	); err != nil {
		t.Fatalf("sale: %v", err)
	}

	series, err := dashboard.GetDashboardSeries()
	if err != nil {
		t.Fatalf("series: %v", err)
	}
	if len(series.DailyIncome) != 30 {
		t.Fatalf("daily_income=%d, esperaba 30", len(series.DailyIncome))
	}
	if len(series.DailyAttendance) != 14 {
		t.Fatalf("daily_attendance=%d, esperaba 14", len(series.DailyAttendance))
	}

	last := series.DailyIncome[len(series.DailyIncome)-1]
	if last.Date != today {
		t.Errorf("último día=%q, esperaba %q", last.Date, today)
	}
	if last.Gym != 120 || last.Sales != 45.5 {
		t.Errorf("punto de hoy=%+v", last)
	}
	for i := 0; i < len(series.DailyIncome)-1; i++ {
		if series.DailyIncome[i].Gym != 0 || series.DailyIncome[i].Sales != 0 {
			t.Fatalf("día %s debería estar en cero: %+v", series.DailyIncome[i].Date, series.DailyIncome[i])
		}
	}

	lastAttendance := series.DailyAttendance[len(series.DailyAttendance)-1]
	if lastAttendance.Date != today || lastAttendance.Count != 1 {
		t.Errorf("asistencia de hoy=%+v", lastAttendance)
	}

	if len(series.PlanBreakdown) != 1 {
		t.Fatalf("plan_breakdown=%+v", series.PlanBreakdown)
	}
	if got := series.PlanBreakdown[0]; got.PlanName != "Mensual" || got.Count != 1 {
		t.Errorf("plan_breakdown[0]=%+v", got)
	}

	keys := jsonKeys(t, series)
	for _, want := range []string{"daily_income", "daily_attendance", "plan_breakdown"} {
		if !hasKey(keys, want) {
			t.Errorf("falta %q en DashboardSeries: %v", want, keys)
		}
	}
	if bad := hasCamelCase(keys); bad != "" {
		t.Errorf("clave camelCase: %s", bad)
	}
}
