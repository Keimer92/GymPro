package models

type Member struct {
	ID                    string   `json:"id"`
	FullName              string   `json:"full_name"`
	Email                 *string  `json:"email"`
	Phone                 *string  `json:"phone"`
	Sex                   *string  `json:"sex"`
	FingerprintID         *string  `json:"fingerprint_id"`
	RegistrationDate      string   `json:"registration_date"`
	CreatedAt             DateTime `json:"created_at"`
	UpdatedAt             DateTime `json:"updated_at"`
	IsActive              bool     `json:"is_active"`
	SyncStatus            string   `json:"sync_status"`
	DeletedAt             DateTime `json:"deleted_at"`
	LastPaymentExpiryDate *string  `json:"last_payment_expiry_date"`
}

type MemberListItem struct {
	ID                    string   `json:"id"`
	FullName              string   `json:"full_name"`
	Email                 *string  `json:"email"`
	Phone                 *string  `json:"phone"`
	Sex                   *string  `json:"sex"`
	RegistrationDate      string   `json:"registration_date"`
	CreatedAt             DateTime `json:"created_at"`
	UpdatedAt             DateTime `json:"updated_at"`
	SyncStatus            string   `json:"sync_status"`
	DeletedAt             DateTime `json:"deleted_at"`
	IsActive              bool     `json:"is_active"`
	LastPaymentExpiryDate *string  `json:"last_payment_expiry_date"`
	HasFingerprint        int64    `json:"has_fingerprint"`
}

type CreateMemberDto struct {
	FullName         string  `json:"full_name"`
	Email            *string `json:"email"`
	Phone            *string `json:"phone"`
	Sex              *string `json:"sex"`
	FingerprintID    *string `json:"fingerprint_id"`
	RegistrationDate string  `json:"registration_date"`
}

type UpdateMemberDto struct {
	ID               string  `json:"id"`
	FullName         string  `json:"full_name"`
	Email            *string `json:"email"`
	Phone            *string `json:"phone"`
	Sex              *string `json:"sex"`
	FingerprintID    *string `json:"fingerprint_id"`
	RegistrationDate string  `json:"registration_date"`
}

type PaginatedMembers struct {
	Members    []MemberListItem `json:"members"`
	Total      int64            `json:"total"`
	Page       int64            `json:"page"`
	PageSize   int64            `json:"page_size"`
	TotalPages int64            `json:"total_pages"`
}
