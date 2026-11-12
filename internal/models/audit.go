package models

type AuditLog struct {
	ID         string   `json:"id"`
	UserID     string   `json:"user_id"`
	Username   string   `json:"username"`
	Action     string   `json:"action"`
	Details    *string  `json:"details"`
	EntityType *string  `json:"entity_type"`
	EntityID   *string  `json:"entity_id"`
	CreatedAt  DateTime `json:"created_at"`
	SyncStatus string   `json:"sync_status"`
}

type CreateAuditLogDto struct {
	UserID     string  `json:"user_id"`
	Username   string  `json:"username"`
	Action     string  `json:"action"`
	Details    *string `json:"details"`
	EntityType *string `json:"entity_type"`
	EntityID   *string `json:"entity_id"`
}
