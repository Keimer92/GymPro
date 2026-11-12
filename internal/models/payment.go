package models

type Payment struct {
	ID            string   `json:"id"`
	MemberID      string   `json:"member_id"`
	UserID        *string  `json:"user_id"`
	Amount        float64  `json:"amount"`
	Discount      float64  `json:"discount"`
	PlanName      *string  `json:"plan_name"`
	PaymentDate   string   `json:"payment_date"`
	PaymentMethod string   `json:"payment_method"`
	ExpiryDate    string   `json:"expiry_date"`
	CreatedAt     DateTime `json:"created_at"`
	Weight        *float64 `json:"weight"`
	SyncStatus    string   `json:"sync_status"`
}

type PaymentWithMember struct {
	ID            string   `json:"id"`
	MemberID      string   `json:"member_id"`
	FullName      string   `json:"full_name"`
	Amount        float64  `json:"amount"`
	Discount      float64  `json:"discount"`
	PlanName      *string  `json:"plan_name"`
	PaymentDate   string   `json:"payment_date"`
	PaymentMethod string   `json:"payment_method"`
	ExpiryDate    string   `json:"expiry_date"`
	CreatedAt     DateTime `json:"created_at"`
	UserName      *string  `json:"user_name"`
	UserID        *string  `json:"user_id"`
	Weight        *float64 `json:"weight"`
	SyncStatus    string   `json:"sync_status"`
}

type CreatePaymentDto struct {
	MemberID      string   `json:"member_id"`
	UserID        *string  `json:"user_id"`
	Amount        float64  `json:"amount"`
	Discount      *float64 `json:"discount"`
	PlanName      *string  `json:"plan_name"`
	PaymentMethod string   `json:"payment_method"`
	PaymentDate   string   `json:"payment_date"`
	DurationDays  int32    `json:"duration_days"`
	Weight        *float64 `json:"weight"`
}

type UpdatePaymentDto struct {
	ID           string   `json:"id"`
	Amount       float64  `json:"amount"`
	Discount     *float64 `json:"discount"`
	PlanName     *string  `json:"plan_name"`
	PaymentDate  string   `json:"payment_date"`
	DurationDays int32    `json:"duration_days"`
	Weight       *float64 `json:"weight"`
	UserID       *string  `json:"user_id"`
}

type PaginatedPayments struct {
	Payments   []PaymentWithMember `json:"payments"`
	Total      int64               `json:"total"`
	Page       int64               `json:"page"`
	PageSize   int64               `json:"page_size"`
	TotalPages int64               `json:"total_pages"`
}
