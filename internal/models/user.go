package models

type User struct {
	ID           string   `json:"id"`
	Username     string   `json:"username"`
	PasswordHash *string  `json:"-"`
	FullName     string   `json:"full_name"`
	Role         string   `json:"role"`
	CreatedAt    DateTime `json:"created_at"`
	IsActive     bool     `json:"is_active"`
	PhotoURL     *string  `json:"photo_url"`
	SyncStatus   string   `json:"sync_status"`
}

type CommandActor struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type CreateUserDto struct {
	Username string        `json:"username"`
	Password string        `json:"password"`
	FullName string        `json:"full_name"`
	Role     string        `json:"role"`
	PhotoURL *string       `json:"photo_url"`
	Actor    *CommandActor `json:"actor"`
}

type UpdateUserDto struct {
	ID       string        `json:"id"`
	Username *string       `json:"username"`
	FullName *string       `json:"full_name"`
	Role     *string       `json:"role"`
	Password *string       `json:"password"`
	IsActive *bool         `json:"is_active"`
	PhotoURL *string       `json:"photo_url"`
	Actor    *CommandActor `json:"actor"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	User               User     `json:"user"`
	Permissions        []string `json:"permissions"`
	Token              string   `json:"token"`
	PasswordNeedsSetup bool     `json:"password_needs_setup"`
}
