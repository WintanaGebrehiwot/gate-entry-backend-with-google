package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents Employees, Admins, and Managers [cite: 15]
type User struct {
	ID           uint     `gorm:"primaryKey"`
	FullName     string   `gorm:"not null"`
	Email        string   `gorm:"uniqueIndex;not null"` // Bank domain restriction logic goes here [cite: 18]
	PasswordHash string   `gorm:"not null"`
	Role         string   `gorm:"type:varchar(50);default:'employee'"` // employee, security_manager, admin [cite: 15]
	ProfilePhoto string   `gorm:"type:text"`                           // For employee profile photos [cite: 18]
	Devices      []Device `gorm:"foreignKey:OwnerID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

// Device represents the registered hardware
type Device struct {
	ID           uint          `gorm:"primaryKey"`
	OwnerID      uint          `gorm:"not null"`
	Brand        string        `gorm:"not null"`             // Required
	Model        string        `gorm:"not null"`             // Required
	SerialNumber string        `gorm:"uniqueIndex;not null"` // Required
	MACAddress   string        // Optional
	AssetTag     string        // Optional
	PhotoFront   string        `gorm:"not null"`                           // Required
	PhotoBack    string        `gorm:"not null"`                           // Required
	QRCodeData   string        `gorm:"uniqueIndex"`                        // Encoded device ID [cite: 42]
	Status       string        `gorm:"type:varchar(50);default:'pending'"` // pending, approved, rejected [cite: 22]
	Logs         []MovementLog `gorm:"foreignKey:DeviceID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Guard represents the security personnel [cite: 29]
type Guard struct {
	ID           uint   `gorm:"primaryKey"`
	GuardExtID   string `gorm:"uniqueIndex;not null"` // Unique Guard ID [cite: 29]
	FullName     string `gorm:"not null"`
	PhoneNumber  string
	AssignedGate string // Assigned gate location [cite: 29]
	ProfilePhoto string
	IsActive     bool `gorm:"default:false"` // Requires Admin approval [cite: 31]
	CreatedAt    time.Time
}

// MovementLog tracks Entry/Exit events [cite: 40]
type MovementLog struct {
	ID         uint      `gorm:"primaryKey"`
	DeviceID   uint      `gorm:"not null"`
	EmployeeID uint      `gorm:"not null"`
	GuardID    uint      `gorm:"not null"`
	Gate       string    `gorm:"not null"`                  // Entry/Exit gate [cite: 40]
	Action     string    `gorm:"type:varchar(10);not null"` // IN / OUT [cite: 40]
	Timestamp  time.Time `gorm:"autoCreateTime"`            // Scan timestamp [cite: 40]
}
