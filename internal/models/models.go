package models

import (
	"time"

	"gorm.io/gorm"
)

// Role represents system user roles as specified in documentation [cite: 54, 84]
type Role struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex;not null"` // admin, security_manager, employee, guard
}

// Gate represents physical entry/exit points [cite: 24, 67, 84]
type Gate struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"uniqueIndex;not null"` // e.g., "Main Gate East"
	Description string
}

// User represents Employees, Admins, and Security Managers [cite: 15, 58, 84]
type User struct {
	ID           uint     `gorm:"primaryKey"`
	FullName     string   `gorm:"not null"`
	Email        string   `gorm:"uniqueIndex;not null"` // Domain restricted to bank [cite: 8, 18]
	PasswordHash string   `gorm:"not null"`
	RoleID       uint     `gorm:"not null"`
	Role         Role     `gorm:"foreignKey:RoleID"`
	ProfilePhoto string   `gorm:"type:text"`
	Devices      []Device `gorm:"foreignKey:OwnerID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

// Device handles the registration lifecycle [cite: 19, 54, 60]
type Device struct {
	ID           uint   `gorm:"primaryKey"`
	OwnerID      uint   `gorm:"not null"`
	Brand        string `gorm:"not null"`             // Required [cite: 19]
	Model        string `gorm:"not null"`             // Required [cite: 19]
	SerialNumber string `gorm:"uniqueIndex;not null"` // Required [cite: 19]
	MACAddress   string // Optional [cite: 19]
	AssetTag     string // Optional [cite: 19]
	PhotoFront   string `gorm:"not null"` // Required [cite: 19]
	PhotoBack    string `gorm:"not null"` // Required [cite: 19]

	// Approval Workflow [cite: 20, 63]
	Status       string `gorm:"type:varchar(20);default:'pending'"` // pending, approved, rejected
	ReviewedBy   *uint  `gorm:"index"`
	RejectReason string `gorm:"type:text"`

	// QR Management [cite: 42, 65]
	QRCodeData string `gorm:"uniqueIndex"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Guard represents security personnel using the mobile app [cite: 29, 34, 67]
type Guard struct {
	ID           uint   `gorm:"primaryKey"`
	GuardExtID   string `gorm:"uniqueIndex;not null"` // Unique ID [cite: 29]
	FullName     string `gorm:"not null"`
	PhoneNumber  string
	GateID       *uint `gorm:"index"` // Assigned Gate [cite: 24, 29, 67]
	Gate         Gate  `gorm:"foreignKey:GateID"`
	ProfilePhoto string
	IsActive     bool `gorm:"default:false"` // Approval status [cite: 31, 67]
	CreatedAt    time.Time
}

// MovementLog tracks confirmed entry/exit events [cite: 11, 40, 72]
type MovementLog struct {
	ID         uint      `gorm:"primaryKey"`
	DeviceID   uint      `gorm:"not null"`
	EmployeeID uint      `gorm:"not null"`
	GuardID    uint      `gorm:"not null"`
	GateID     uint      `gorm:"not null"`
	Gate       Gate      `gorm:"foreignKey:GateID"`
	Action     string    `gorm:"type:varchar(10);not null"` // IN / OUT [cite: 35, 40]
	Timestamp  time.Time `gorm:"autoCreateTime"`
}

// UnauthorizedScan captures metrics for admin dashboard [cite: 45, 75]
type UnauthorizedScan struct {
	ID            uint      `gorm:"primaryKey"`
	GuardID       uint      `gorm:"not null"`
	GateID        uint      `gorm:"not null"`
	Gate          Gate      `gorm:"foreignKey:GateID"`
	ScannedData   string    `gorm:"type:text"`
	FailureReason string    `gorm:"type:varchar(100)"`
	Timestamp     time.Time `gorm:"autoCreateTime"`
}

// AuditLog tracks critical system actions for security [cite: 12, 51, 77, 86]
type AuditLog struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null"` // Admin or Manager performing action
	Event     string `gorm:"not null"` // e.g., "Device Approval", "User Update" [cite: 77]
	TargetID  uint   // ID of the entity changed
	Details   string `gorm:"type:text"` // Description of the change [cite: 77]
	IPAddress string
	Timestamp time.Time `gorm:"autoCreateTime"`
}
