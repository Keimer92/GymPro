package models

type Category struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	CreatedAt   DateTime `json:"created_at"`
	SyncStatus  string   `json:"sync_status"`
}

type CreateCategoryDto struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateCategoryDto struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}
