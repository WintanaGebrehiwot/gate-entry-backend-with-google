package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Session represents a user login session, mapping a refresh token to a user.
// It allows multi‑device tracking, token revocation, and session management.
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