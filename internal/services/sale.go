package services

import (
	"database/sql"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type SaleService struct{ db *sql.DB }

func NewSaleService(database *sql.DB) *SaleService { return &SaleService{db: database} }

func (s *SaleService) ProcessSale(saleData models.CreateSaleDto) (models.Sale, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return models.Sale{}, apperr.Database(err)
	}
	defer tx.Rollback()

	var calculatedTotal float64
	for _, item := range saleData.Items {
		calculatedTotal += item.PriceAtSale * float64(item.Quantity)
	}

	discount := derefOrF(saleData.Discount, 0)
	finalTotal := calculatedTotal - discount
	if finalTotal < 0 {
		finalTotal = 0
	}

	paymentMethod := derefOr(saleData.PaymentMethod, "cash")
	status := "completed"
	if paymentMethod == "credit" {
		status = "pending_payment"
	}

	saleID := uuid.NewString()

	var (
		sale models.Sale
		uid  sql.NullString
		mid  sql.NullString
		disc sql.NullFloat64
		pm   sql.NullString
		st   sql.NullString
	)
	err = tx.QueryRow(`
        INSERT INTO sales (id, user_id, member_id, total_amount, discount, payment_method, date, due_date, status, sync_status)
        VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, ?, ?, 'pending')
        RETURNING id, user_id, member_id, total_amount, discount, payment_method, CAST(date AS TEXT) as date, CAST(due_date AS TEXT) as due_date, status, 'pending' as sync_status`,
		saleID, nullStr(saleData.UserID), nullStr(saleData.MemberID), finalTotal, discount,
		paymentMethod, nullStr(saleData.DueDate), status,
	).Scan(&sale.ID, &uid, &mid, &sale.TotalAmount, &disc, &pm, &sale.Date, &sale.DueDate, &st, &sale.SyncStatus)
	if err != nil {
		return models.Sale{}, apperr.Database(err)
	}
	sale.UserID, sale.MemberID = str(uid), str(mid)
	sale.Discount, sale.PaymentMethod = f64p(disc), str(pm)
	sale.Status = str(st)

	for _, item := range saleData.Items {
		subtotal := item.PriceAtSale * float64(item.Quantity)
		if _, err := tx.Exec(`
            INSERT INTO sale_items (id, sale_id, product_id, quantity, unit_price, subtotal, sync_status)
            VALUES (?, ?, ?, ?, ?, ?, 'pending')`,
			uuid.NewString(), saleID, item.ProductID, item.Quantity, item.PriceAtSale, subtotal,
		); err != nil {
			return models.Sale{}, apperr.Database(err)
		}

		if _, err := tx.Exec(`
            UPDATE products
            SET stock = stock - ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending'
            WHERE id = ?`,
			item.Quantity, item.ProductID,
		); err != nil {
			return models.Sale{}, apperr.Database(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Sale{}, apperr.Database(err)
	}
	return sale, nil
}

func (s *SaleService) GetSales(startDate, endDate *string) ([]models.SaleDetails, error) {
	// Las fechas del rango llegan como ISO con 'T' y 'Z', y la columna mezcla dos
	// formatos históricos ("2026-11-01 19:00:48" de CURRENT_TIMESTAMP y
	// "2026-11-01T19:00:48Z" de Rust). Comparados como texto, un mismo día nunca
	// coincide porque ' ' < 'T', así que se normaliza con datetime() en ambos lados.
	rows, err := s.db.Query(`
        SELECT id, user_id, member_id, total_amount, discount, payment_method, CAST(date AS TEXT) as date, CAST(due_date AS TEXT) as due_date, status, 'pending' as sync_status
        FROM sales
        WHERE deleted_at IS NULL
        AND (? IS NULL OR datetime(date) >= datetime(?))
        AND (? IS NULL OR datetime(date) <= datetime(?))
        ORDER BY datetime(date) DESC
        LIMIT 1000`,
		nullStr(startDate), nullStr(startDate), nullStr(endDate), nullStr(endDate))
	if err != nil {
		return nil, apperr.Database(err)
	}

	sales := []models.Sale{}
	for rows.Next() {
		var (
			sale models.Sale
			uid  sql.NullString
			mid  sql.NullString
			disc sql.NullFloat64
			pm   sql.NullString
			st   sql.NullString
		)
		if err := rows.Scan(&sale.ID, &uid, &mid, &sale.TotalAmount, &disc, &pm, &sale.Date, &sale.DueDate, &st, &sale.SyncStatus); err != nil {
			rows.Close()
			return nil, apperr.Database(err)
		}
		sale.UserID, sale.MemberID = str(uid), str(mid)
		sale.Discount, sale.PaymentMethod = f64p(disc), str(pm)
		sale.Status = str(st)
		sales = append(sales, sale)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, apperr.Database(err)
	}

	if len(sales) == 0 {
		return []models.SaleDetails{}, nil
	}

	ids := make([]string, len(sales))
	for i, sale := range sales {
		ids[i] = sale.ID
	}

	itemRows, err := s.db.Query(`
        SELECT
            si.id, si.sale_id, si.product_id, p.name as product_name,
            si.quantity, si.unit_price, si.subtotal, p.image_url
        FROM sale_items si
        JOIN products p ON si.product_id = p.id
        WHERE si.deleted_at IS NULL AND si.sale_id IN (`+placeholders(ids)+`)`,
		argsOf(ids)...)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer itemRows.Close()

	itemsBySale := map[string][]models.SaleItemWithProduct{}
	for itemRows.Next() {
		var (
			item models.SaleItemWithProduct
			img  sql.NullString
		)
		if err := itemRows.Scan(&item.ID, &item.SaleID, &item.ProductID, &item.ProductName,
			&item.Quantity, &item.UnitPrice, &item.Subtotal, &img); err != nil {
			return nil, apperr.Database(err)
		}
		item.ImageURL = str(img)
		itemsBySale[item.SaleID] = append(itemsBySale[item.SaleID], item)
	}
	if err := itemRows.Err(); err != nil {
		return nil, apperr.Database(err)
	}

	result := []models.SaleDetails{}
	for _, sale := range sales {
		items := itemsBySale[sale.ID]
		if items == nil {
			items = []models.SaleItemWithProduct{}
		}
		result = append(result, models.SaleDetails{Sale: sale, Items: items})
	}
	return result, nil
}

func (s *SaleService) DeleteSale(saleID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return apperr.Database(err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(
		"SELECT product_id, quantity FROM sale_items WHERE sale_id = ? AND deleted_at IS NULL", saleID)
	if err != nil {
		return apperr.Database(err)
	}
	type restock struct {
		productID string
		quantity  int64
	}
	var restocks []restock
	for rows.Next() {
		var r restock
		if err := rows.Scan(&r.productID, &r.quantity); err != nil {
			rows.Close()
			return apperr.Database(err)
		}
		restocks = append(restocks, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return apperr.Database(err)
	}

	for _, r := range restocks {
		if _, err := tx.Exec(
			"UPDATE products SET stock = stock + ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
			r.quantity, r.productID,
		); err != nil {
			return apperr.Database(err)
		}
	}

	if _, err := tx.Exec(
		"UPDATE sale_items SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE sale_id = ?", saleID,
	); err != nil {
		return apperr.Database(err)
	}

	if _, err := tx.Exec(
		"UPDATE sales SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?", saleID,
	); err != nil {
		return apperr.Database(err)
	}

	return apperr.Database(tx.Commit())
}
