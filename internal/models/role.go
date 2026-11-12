package models

type Role struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  *string  `json:"description"`
	Permissions  string   `json:"permissions"`
	CreatedAt    DateTime `json:"created_at"`
	IsSystemRole bool     `json:"is_system_role"`
	SyncStatus   string   `json:"sync_status"`
}

type CreateRoleDto struct {
	Name        string        `json:"name"`
	Description *string       `json:"description"`
	Permissions []string      `json:"permissions"`
	Actor       *CommandActor `json:"actor"`
}

type UpdateRoleDto struct {
	ID          string        `json:"id"`
	Description *string       `json:"description"`
	Permissions *[]string     `json:"permissions"`
	Actor       *CommandActor `json:"actor"`
}
