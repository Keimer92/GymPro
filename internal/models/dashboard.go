package models

type DashboardStats struct {
	ActiveMembers       int64              `json:"active_members"`
	Income              IncomeStats        `json:"income"`
	SalesIncome         IncomeStats        `json:"sales_income"`
	Attendance          AttendanceStats    `json:"attendance"`
	RecentAttendance    []RecentAttendance `json:"recent_attendance"`
	ExpiringMemberships []ExpiringMember   `json:"expiring_memberships"`
	ExpiredMemberships  []ExpiringMember   `json:"expired_memberships"`
}

type IncomeStats struct {
	Today     float64 `json:"today"`
	Week      float64 `json:"week"`
	Fortnight float64 `json:"fortnight"`
	Month     float64 `json:"month"`
}

type AttendanceStats struct {
	Today     int64 `json:"today"`
	Week      int64 `json:"week"`
	Fortnight int64 `json:"fortnight"`
	Month     int64 `json:"month"`
}

type RecentAttendance struct {
	ID         string   `json:"id"`
	MemberName string   `json:"member_name"`
	CheckIn    DateTime `json:"check_in"`
	PlanName   *string  `json:"plan_name"`
}

type ExpiringMember struct {
	ID            string  `json:"id"`
	FullName      string  `json:"full_name"`
	ExpiryDate    string  `json:"expiry_date"`
	DaysRemaining int64   `json:"days_remaining"`
	PlanName      *string `json:"plan_name"`
}

// DashboardSeries alimenta las gráficas del resumen: ingresos y asistencias
// por día (con los días vacíos ya rellenos) y clientes activos por plan.
type DashboardSeries struct {
	DailyIncome     []DailyIncomePoint     `json:"daily_income"`
	DailyAttendance []DailyAttendancePoint `json:"daily_attendance"`
	PlanBreakdown   []PlanCount            `json:"plan_breakdown"`
}

type DailyIncomePoint struct {
	Date  string  `json:"date"`
	Gym   float64 `json:"gym"`
	Sales float64 `json:"sales"`
}

type DailyAttendancePoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type PlanCount struct {
	PlanName string `json:"plan_name"`
	Count    int64  `json:"count"`
}
