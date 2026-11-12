package models

type Sale struct {
	ID            string   `json:"id"`
	UserID        *string  `json:"user_id"`
	MemberID      *string  `json:"member_id"`
	TotalAmount   float64  `json:"total_amount"`
	Discount      *float64 `json:"discount"`
	PaymentMethod *string  `json:"payment_method"`
	Date          DateTime `json:"date"`
	DueDate       DateTime `json:"due_date"`
	Status        *string  `json:"status"`
	SyncStatus    string   `json:"sync_status"`
}

type SaleItem struct {
	ID         string  `json:"id"`
	SaleID     string  `json:"sale_id"`
	ProductID  string  `json:"product_id"`
	Quantity   int64   `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	Subtotal   float64 `json:"subtotal"`
	SyncStatus string  `json:"sync_status"`
}

type CreateSaleItemDto struct {
	ProductID   string  `json:"product_id"`
	Quantity    int64   `json:"quantity"`
	PriceAtSale float64 `json:"price_at_sale"`
}

type CreateSaleDto struct {
	Items         []CreateSaleItemDto `json:"items"`
	UserID        *string             `json:"user_id"`
	MemberID      *string             `json:"member_id"`
	Discount      *float64            `json:"discount"`
	PaymentMethod *string             `json:"payment_method"`
	DueDate       *string             `json:"due_date"`
}

type SaleDetails struct {
	Sale  Sale                  `json:"sale"`
	Items []SaleItemWithProduct `json:"items"`
}

type SaleItemWithProduct struct {
	ID          string  `json:"id"`
	SaleID      string  `json:"sale_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int64   `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	Subtotal    float64 `json:"subtotal"`
	ImageURL    *string `json:"image_url"`
}
