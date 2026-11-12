package models

type Product struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Price       float64  `json:"price"`
	Cost        *float64 `json:"cost"`
	Stock       int64    `json:"stock"`
	MinStock    *int64   `json:"min_stock"`
	Barcode     *string  `json:"barcode"`
	Category    *string  `json:"category"`
	ImageURL    *string  `json:"image_url"`
	CreatedAt   DateTime `json:"created_at"`
	UpdatedAt   DateTime `json:"updated_at"`
	DeletedAt   DateTime `json:"deleted_at"`
	SyncStatus  string   `json:"sync_status"`
}

type CreateProductDto struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Price       float64  `json:"price"`
	Cost        *float64 `json:"cost"`
	Stock       int64    `json:"stock"`
	MinStock    *int64   `json:"min_stock"`
	Barcode     *string  `json:"barcode"`
	Category    *string  `json:"category"`
	ImageURL    *string  `json:"image_url"`
}

type UpdateProductDto struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	Cost        *float64 `json:"cost"`
	Stock       *int64   `json:"stock"`
	MinStock    *int64   `json:"min_stock"`
	Barcode     *string  `json:"barcode"`
	Category    *string  `json:"category"`
	ImageURL    *string  `json:"image_url"`
}

type PaginatedProducts struct {
	Products   []Product `json:"products"`
	Total      int64     `json:"total"`
	Page       int64     `json:"page"`
	PageSize   int64     `json:"page_size"`
	TotalPages int64     `json:"total_pages"`
}
