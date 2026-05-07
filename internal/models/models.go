package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ------------------------------
// Helper: JSONB type for GORM
// ------------------------------
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSONB value: %v", value)
	}
	return json.Unmarshal(bytes, j)
}

// ------------------------------
// 1. USERS
// ------------------------------
type User struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FullName        string     `gorm:"column:full_name;not null"`
	PhoneNumber     string     `gorm:"column:phone_number;size:20;uniqueIndex:idx_users_phone"`
	ProfilePhotoURL string     `gorm:"column:profile_photo_url"`
	ContactEmail    string     `gorm:"column:contact_email;uniqueIndex"`
	Role            string     `gorm:"column:role;size:50;not null;index:idx_users_role"`
	Permissions     JSONB      `gorm:"column:permissions;type:jsonb;default:'{}'"`
	IsActive        bool       `gorm:"column:is_active;default:true"`
	EmployeeID      string     `gorm:"column:employee_id;size:50;not null;uniqueIndex"`
	NationalID      *string    `gorm:"column:national_id;size:50;uniqueIndex:idx_users_national_id"`
	IsSuperAdmin    bool       `gorm:"column:is_super_admin;default:false"`
	AssignedGateID  *uuid.UUID `gorm:"column:assigned_gate_id;type:uuid;index"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	CreatedBy       *uuid.UUID `gorm:"column:created_by;type:uuid;index"`
	UpdatedBy       *uuid.UUID `gorm:"column:updated_by;type:uuid;index"`

	// Relations
	AssignedGate        *Gate `gorm:"foreignKey:AssignedGateID"`
	CreatedByUser       *User `gorm:"foreignKey:CreatedBy;references:ID"`
	UpdatedByUser       *User `gorm:"foreignKey:UpdatedBy;references:ID"`
	Accounts            []Account
	Devices             []Device             `gorm:"foreignKey:OwnerID;constraint:OnDelete:SET NULL"` // polymorphic: owner_id may point to user or visitor
	ScanEvents          []ScanEvent          `gorm:"foreignKey:UserID"`
	GuardScanEvents     []ScanEvent          `gorm:"foreignKey:GuardID"`
	AuditLogs           []AuditLog           `gorm:"foreignKey:ActorID"`
	PasswordResetTokens []PasswordResetToken `gorm:"foreignKey:UserID"`
	Schedules           []Schedule           `gorm:"foreignKey:GuardID"`
	CreatedSchedules    []Schedule           `gorm:"foreignKey:CreatedBy"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 2. GATES
// ------------------------------
type Gate struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	GateName    string    `gorm:"column:gate_name;size:100;not null;uniqueIndex"`
	Location    string    `gorm:"column:location"`
	Description string    `gorm:"column:description"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`

	// Relations
	Users      []User      `gorm:"foreignKey:AssignedGateID"`
	ScanEvents []ScanEvent `gorm:"foreignKey:GateID"`
	Schedules  []Schedule  `gorm:"foreignKey:GateID"`
}

func (g *Gate) BeforeCreate(tx *gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 3. DEVICES
// ------------------------------
type Device struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OwnerID         uuid.UUID  `gorm:"column:owner_id;type:uuid;not null;index:idx_devices_owner,priority:1"`
	OwnerType       string     `gorm:"column:owner_type;size:20;not null;index:idx_devices_owner,priority:2"` // 'employee' or 'visitor'
	DeviceType      string     `gorm:"column:device_type;size:50;index:idx_devices_device_type"`
	AssetTag        *string    `gorm:"column:asset_tag;size:100;uniqueIndex"`
	MacAddress      *string    `gorm:"column:mac_address;size:17;uniqueIndex"`
	PinCode         *string    `gorm:"column:pin_code;size:10;index:idx_devices_pin_code"`
	Brand           string     `gorm:"column:brand"`
	Model           string     `gorm:"column:model"`
	SerialNumber    string     `gorm:"column:serial_number;index:idx_devices_serial"`
	QRToken         *string    `gorm:"column:qr_token;uniqueIndex"`
	FrontPhotoURL   string     `gorm:"column:front_photo_url"`
	BackPhotoURL    string     `gorm:"column:back_photo_url"`
	Status          string     `gorm:"column:status;size:50;default:'pending_approval';index:idx_devices_status"`
	ApprovedBy      *uuid.UUID `gorm:"column:approved_by;type:uuid;index"`
	ApprovedAt      *time.Time `gorm:"column:approved_at"`
	RejectionReason string     `gorm:"column:rejection_reason"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	CreatedBy       *uuid.UUID `gorm:"column:created_by;type:uuid;index"`
	UpdatedBy       *uuid.UUID `gorm:"column:updated_by;type:uuid;index"`

	// Relations
	Approver   *User       `gorm:"foreignKey:ApprovedBy"`
	Creator    *User       `gorm:"foreignKey:CreatedBy"`
	Updater    *User       `gorm:"foreignKey:UpdatedBy"`
	ScanEvents []ScanEvent `gorm:"foreignKey:DeviceID"`
}

func (d *Device) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 4. SCAN EVENTS
// ------------------------------
type ScanEvent struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DeviceID      *uuid.UUID `gorm:"column:device_id;type:uuid;index:idx_scan_device"`
	UserID        *uuid.UUID `gorm:"column:user_id;type:uuid;index:idx_scan_user"`
	GuardID       uuid.UUID  `gorm:"column:guard_id;type:uuid;not null;index:idx_scan_guard"`
	GateID        uuid.UUID  `gorm:"column:gate_id;type:uuid;not null;index:idx_scan_gate"`
	Action        string     `gorm:"column:action;size:10;not null"`
	IsSuccessful  bool       `gorm:"column:is_successful;default:true"`
	FailureReason string     `gorm:"column:failure_reason"`
	Timestamp     time.Time  `gorm:"column:timestamp;autoCreateTime;index:idx_scan_time"`

	// Relations
	Device *Device `gorm:"foreignKey:DeviceID"`
	User   *User   `gorm:"foreignKey:UserID"`
	Guard  *User   `gorm:"foreignKey:GuardID"`
	Gate   *Gate   `gorm:"foreignKey:GateID"`
}

func (s *ScanEvent) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 5. VISITORS
// ------------------------------
type Visitor struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FullName        string    `gorm:"column:full_name;not null"`
	PhoneNumber     string    `gorm:"column:phone_number;size:20;uniqueIndex:idx_visitors_phone"`
	Email           string    `gorm:"column:email"`
	CompanyName     string    `gorm:"column:company_name"`
	IDCardNumber    string    `gorm:"column:id_card_number"`
	NationalID      *string   `gorm:"column:national_id;size:50;uniqueIndex:idx_visitors_national_id"`
	IsBlacklisted   bool      `gorm:"column:is_blacklisted;default:false"`
	BlacklistReason string    `gorm:"column:blacklist_reason"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relations
	Devices []Device `gorm:"foreignKey:OwnerID;constraint:OnDelete:SET NULL"` // polymorphic
	Visits  []Visit  `gorm:"foreignKey:VisitorID"`
}

func (v *Visitor) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 6. VISITS
// ------------------------------
type Visit struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	VisitorID  uuid.UUID `gorm:"column:visitor_id;type:uuid;not null;index:idx_visits_visitor"`
	Purpose    string    `gorm:"column:purpose"`
	ValidFrom  time.Time `gorm:"column:valid_from;not null;index:idx_visits_time,priority:1"`
	ValidUntil time.Time `gorm:"column:valid_until;not null;index:idx_visits_time,priority:2"`
	Status     string    `gorm:"column:status;size:20;default:'active';index"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relations
	Visitor *Visitor `gorm:"foreignKey:VisitorID"`
}

func (v *Visit) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 7. ACCOUNTS
// ------------------------------
type Account struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index:idx_accounts_user"`
	Provider          string     `gorm:"column:provider;size:20;not null;index:idx_accounts_provider,priority:1"`
	ProviderUserID    string     `gorm:"column:provider_user_id;not null;index:idx_accounts_provider,priority:2"`
	Email             string     `gorm:"column:email;not null;index:idx_accounts_email"`
	PasswordHash      *string    `gorm:"column:password_hash"`
	MustResetPassword bool       `gorm:"column:must_reset_password;default:false"`
	AccessToken       *string    `gorm:"column:access_token"`
	RefreshToken      *string    `gorm:"column:refresh_token"`
	TokenExpiresAt    *time.Time `gorm:"column:token_expires_at"`
	ProviderData      JSONB      `gorm:"column:provider_data;type:jsonb"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;autoUpdateTime"`

	// Relations
	User *User `gorm:"foreignKey:UserID"`
}

func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 8. PASSWORD RESET TOKENS
// ------------------------------
type PasswordResetToken struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index"`
	Token     string     `gorm:"column:token;uniqueIndex:idx_pwd_token"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null"`
	UsedAt    *time.Time `gorm:"column:used_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`

	// Relations
	User *User `gorm:"foreignKey:UserID"`
}

func (p *PasswordResetToken) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 9. AUDIT LOGS
// ------------------------------
type AuditLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ActorID    *uuid.UUID `gorm:"column:actor_id;type:uuid;index:idx_audit_actor"`
	Action     string     `gorm:"column:action;not null"`
	TargetType string     `gorm:"column:target_type;size:50"`
	TargetID   *uuid.UUID `gorm:"column:target_id;type:uuid;index:idx_audit_target"`
	Details    JSONB      `gorm:"column:details;type:jsonb"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime;index:idx_audit_time"`

	// Relations
	Actor *User `gorm:"foreignKey:ActorID"`
}

func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 10. SESSIONS (merged from session.go)
// ------------------------------
type Session struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index:idx_sessions_user_id"`
	RefreshToken string    `gorm:"not null;uniqueIndex"`
	DeviceInfo   *string   `gorm:"size:500"`
	IPAddress    *string
	ExpiresAt    time.Time `gorm:"not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	Revoked      bool      `gorm:"default:false;index:idx_sessions_revoked"`

	// Relations
	User *User `gorm:"foreignKey:UserID"`
}

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// ------------------------------
// 11. SCHEDULES (new)
// ------------------------------
type Schedule struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	GuardID   uuid.UUID  `gorm:"column:guard_id;type:uuid;not null;index:idx_schedules_guard"`
	GateID    uuid.UUID  `gorm:"column:gate_id;type:uuid;not null;index:idx_schedules_gate"`
	StartTime time.Time  `gorm:"column:start_time;not null;index:idx_schedules_time,priority:1"`
	EndTime   time.Time  `gorm:"column:end_time;not null;index:idx_schedules_time,priority:2"`
	Status    string     `gorm:"column:status;size:20;default:'active'"`
	CreatedBy *uuid.UUID `gorm:"column:created_by;type:uuid"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoUpdateTime"`

	// Relations
	Guard   *User `gorm:"foreignKey:GuardID"`
	Gate    *Gate `gorm:"foreignKey:GateID"`
	Creator *User `gorm:"foreignKey:CreatedBy"`
}

func (s *Schedule) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
