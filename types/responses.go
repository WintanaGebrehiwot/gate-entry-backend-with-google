package types

import "github.com/google/uuid"

type UserResponse struct {
	ID              uuid.UUID              `json:"id"`
	FullName        string                 `json:"full_name"`
	Email           string                 `json:"email"`
	PhoneNumber     string                 `json:"phone_number"`
	Role            string                 `json:"role"`
	EmployeeID      *string                `json:"employee_id,omitempty"`
	NationalID      *string                `json:"national_id,omitempty"`
	ProfilePhotoURL string                 `json:"profile_photo_url,omitempty"`
	IsSuperAdmin    bool                   `json:"is_super_admin"`
	Permissions     map[string]interface{} `json:"permissions,omitempty"`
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

// DeviceResponse is a sanitised view of a Device for API responses.
type DeviceResponse struct {
	ID              uuid.UUID `json:"id"`
	OwnerID         uuid.UUID `json:"owner_id"`
	OwnerType       string    `json:"owner_type"`
	DeviceType      string    `json:"device_type"`
	AssetTag        *string   `json:"asset_tag,omitempty"`
	Brand           string    `json:"brand"`
	Model           string    `json:"model"`
	SerialNumber    string    `json:"serial_number"`
	QRToken         *string   `json:"qr_token,omitempty"`
	Status          string    `json:"status"`
	FrontPhotoURL   string    `json:"front_photo_url,omitempty"`  
	BackPhotoURL    string    `json:"back_photo_url,omitempty"`
	RejectionReason string    `json:"rejection_reason,omitempty"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
}