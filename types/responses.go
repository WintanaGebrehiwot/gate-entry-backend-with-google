package types

import "github.com/google/uuid"

type UserResponse struct {
	ID            uuid.UUID              `json:"id"`
	FullName      string                 `json:"full_name"`
	Email         string                 `json:"email"`
	PhoneNumber   string                 `json:"phone_number"`
	Role          string                 `json:"role"`
	EmployeeID    string                 `json:"employee_id"`
	NationalID    *string                `json:"national_id,omitempty"`
	IsSuperAdmin  bool                   `json:"is_super_admin"`
	Permissions   map[string]interface{} `json:"permissions,omitempty"`
}

type VisitorResponse struct {
	ID              uuid.UUID `json:"id"`
	FullName        string    `json:"full_name"`
	PhoneNumber     string    `json:"phone_number"`
	Email           string    `json:"email"`
	CompanyName     string    `json:"company_name"`
	IDCardNumber    string    `json:"id_card_number"`
	NationalID      *string   `json:"national_id,omitempty"`
	IsBlacklisted   bool      `json:"is_blacklisted"`
	BlacklistReason string    `json:"blacklist_reason,omitempty"`
}