package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"gympro/internal/apperr"
	"gympro/internal/models"
)

type DashboardService struct{ db *sql.DB }

func NewDashboardService(database *sql.DB) *DashboardService { return &DashboardService{db: database} }

func (s *DashboardService) GetDashboardStats() (models.DashboardStats, error) {
	now := time.Now()
	today := now.Format("2006-01-02")
	startOfMonth := fmt.Sprintf("%d-%02d-01", now.Year(), int(now.Month()))

	stats := models.DashboardStats{}

	stats.ActiveMembers = s.count(`
        SELECT COUNT(DISTINCT p.member_id)
        FROM payments p
        JOIN members m ON p.member_id = m.id
        WHERE p.expiry_date >= ?
        AND m.deleted_at IS NULL
        AND (p.sync_status IS NULL OR p.sync_status != 'deleted')`, today)

	const sumPayments = "SELECT COALESCE(SUM(p.amount), 0.0) FROM payments p JOIN members m ON p.member_id = m.id WHERE m.deleted_at IS NULL AND (p.sync_status IS NULL OR p.sync_status != 'deleted') AND p.payment_date "

	stats.Income.Today = s.sum(sumPayments+">= ? AND p.payment_date < ? || ' 23:59:59'", today, today)
	stats.Income.Week = s.sum(sumPayments+">= date(?, '-6 days')", today)
	stats.Income.Fortnight = s.sum(sumPayments+">= date(?, '-14 days')", today)
	stats.Income.Month = s.sum(sumPayments+">= ?", startOfMonth)

	const sumSales = "SELECT COALESCE(SUM(total_amount), 0.0) FROM sales WHERE (sync_status IS NULL OR sync_status != 'deleted') AND date "

	stats.SalesIncome.Today = s.sum(sumSales+">= ? AND date < ? || ' 23:59:59'", today, today)
	stats.SalesIncome.Week = s.sum(sumSales+">= date(?, '-6 days')", today)
	stats.SalesIncome.Fortnight = s.sum(sumSales+">= date(?, '-14 days')", today)
	stats.SalesIncome.Month = s.sum(sumSales+">= ?", startOfMonth)

	const countAttendance = "SELECT COUNT(*) FROM attendance WHERE deleted_at IS NULL AND (sync_status IS NULL OR sync_status != 'deleted') AND check_in "

	stats.Attendance.Today = s.count(countAttendance+">= ? AND check_in < ? || ' 23:59:59'", today, today)
	stats.Attendance.Week = s.count(countAttendance+">= date(?, '-6 days')", today)
	stats.Attendance.Fortnight = s.count(countAttendance+">= date(?, '-14 days')", today)
	stats.Attendance.Month = s.count(countAttendance+">= ?", startOfMonth)

	rows, err := s.db.Query(`
        SELECT a.id, m.full_name as member_name, CAST(a.check_in AS TEXT) as check_in, lp.plan_name
        FROM attendance a
        JOIN members m ON a.member_id = m.id
        LEFT JOIN (
            SELECT p.member_id, p.plan_name,
                   ROW_NUMBER() OVER (PARTITION BY p.member_id ORDER BY p.created_at DESC) as rn
            FROM payments p
            WHERE (p.sync_status IS NULL OR p.sync_status != 'deleted')
        ) lp ON lp.member_id = a.member_id AND lp.rn = 1
        WHERE a.deleted_at IS NULL
          AND (a.sync_status IS NULL OR a.sync_status != 'deleted')
          AND m.deleted_at IS NULL
        ORDER BY a.check_in DESC
        LIMIT 5`)
	if err != nil {
		return stats, apperr.Database(err)
	}
	stats.RecentAttendance = []models.RecentAttendance{}
	for rows.Next() {
		var (
			r    models.RecentAttendance
			plan sql.NullString
		)
		if err := rows.Scan(&r.ID, &r.MemberName, &r.CheckIn, &plan); err != nil {
			rows.Close()
			return stats, apperr.Database(err)
		}
		r.PlanName = str(plan)
		stats.RecentAttendance = append(stats.RecentAttendance, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return stats, apperr.Database(err)
	}

	expiring, err := s.expiringMemberships(`
        SELECT m.id, m.full_name, latest_p.expiry_date,
               CAST(julianday(latest_p.expiry_date) - julianday(date('now', 'localtime')) AS INTEGER) as days_remaining,
               latest_p.plan_name
        FROM (
            SELECT p.member_id, p.expiry_date, p.plan_name,
                   ROW_NUMBER() OVER (PARTITION BY p.member_id ORDER BY p.expiry_date DESC) as rn
            FROM payments p
            WHERE p.expiry_date >= date('now', 'localtime')
              AND p.expiry_date <= date('now', 'localtime', '+7 days')
        ) latest_p
        JOIN members m ON latest_p.member_id = m.id
        WHERE latest_p.rn = 1
          AND m.is_active = 1
        ORDER BY latest_p.expiry_date ASC
        LIMIT 5`)
	if err != nil {
		return stats, err
	}
	stats.ExpiringMemberships = expiring

	expired, err := s.expiringMemberships(`
        SELECT m.id, m.full_name, latest_p.expiry_date,
               CAST(julianday(latest_p.expiry_date) - julianday(date('now', 'localtime')) AS INTEGER) as days_remaining,
               latest_p.plan_name
        FROM (
            SELECT p.member_id, p.expiry_date, p.plan_name,
                   ROW_NUMBER() OVER (PARTITION BY p.member_id ORDER BY p.expiry_date DESC) as rn
            FROM payments p
            WHERE p.expiry_date < date('now', 'localtime')
              AND p.expiry_date >= date('now', 'localtime', '-15 days')
        ) latest_p
        JOIN members m ON latest_p.member_id = m.id
        WHERE latest_p.rn = 1
          AND m.is_active = 1
        ORDER BY latest_p.expiry_date DESC
        LIMIT 5`)
	if err != nil {
		return stats, err
	}
	stats.ExpiredMemberships = expired

	return stats, nil
}

func (s *DashboardService) expiringMemberships(query string) ([]models.ExpiringMember, error) {
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()

	out := []models.ExpiringMember{}
	for rows.Next() {
		var (
			m    models.ExpiringMember
			plan sql.NullString
		)
		if err := rows.Scan(&m.ID, &m.FullName, &m.ExpiryDate, &m.DaysRemaining, &plan); err != nil {
			return nil, apperr.Database(err)
		}
		m.PlanName = str(plan)
		out = append(out, m)
	}
	return out, apperr.Database(rows.Err())
}

// count/sum replican el .unwrap_or(0) de Rust: un error devolvía cero, no abortaba.
func (s *DashboardService) count(query string, args ...any) int64 {
	var n int64
	if err := s.db.QueryRow(query, args...).Scan(&n); err != nil {
		log.Println("⚠️ dashboard count falló:", err, "|", query)
		return 0
	}
	return n
}

func (s *DashboardService) sum(query string, args ...any) float64 {
	var total float64
	if err := s.db.QueryRow(query, args...).Scan(&total); err != nil {
		log.Println("⚠️ dashboard sum falló:", err, "|", query)
		return 0
	}
	return total
}
