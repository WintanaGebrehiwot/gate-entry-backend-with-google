package repository

import (
	"context"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
)

// UserRepository defines operations for users.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByEmployeeID(ctx context.Context, employeeID string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.User, error)
	ListByRole(ctx context.Context, role string, limit, offset int) ([]models.User, error)
	ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.User, error)
}

// GateRepository defines operations for gates.
type GateRepository interface {
	Create(ctx context.Context, gate *models.Gate) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Gate, error)
	GetByName(ctx context.Context, name string) (*models.Gate, error)
	Update(ctx context.Context, gate *models.Gate) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.Gate, error)
}

// DeviceRepository defines operations for devices.
type DeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Device, error)
	GetByQRToken(ctx context.Context, token string) (*models.Device, error)
	GetBySerialNumber(ctx context.Context, serial string) (*models.Device, error)
	GetByOwner(ctx context.Context, ownerID uuid.UUID, ownerType string) ([]models.Device, error)
	Update(ctx context.Context, device *models.Device) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.Device, error)
	ListByStatus(ctx context.Context, status string, limit, offset int) ([]models.Device, error)
}

// VisitorRepository defines operations for visitors.
type VisitorRepository interface {
	Create(ctx context.Context, visitor *models.Visitor) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Visitor, error)
	GetByPhone(ctx context.Context, phone string) (*models.Visitor, error)
	Update(ctx context.Context, visitor *models.Visitor) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.Visitor, error)
	ListBlacklisted(ctx context.Context, limit, offset int) ([]models.Visitor, error)
}

// VisitRepository defines operations for visits.
type VisitRepository interface {
	Create(ctx context.Context, visit *models.Visit) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error)
	GetByVisitor(ctx context.Context, visitorID uuid.UUID, limit, offset int) ([]models.Visit, error)
	GetActiveVisits(ctx context.Context, visitorID uuid.UUID) ([]models.Visit, error)
	Update(ctx context.Context, visit *models.Visit) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// AccountRepository defines operations for accounts (OAuth/password).
type AccountRepository interface {
	Create(ctx context.Context, account *models.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Account, error)
	GetByProvider(ctx context.Context, provider, providerUserID string) (*models.Account, error)
	GetByUserAndProvider(ctx context.Context, userID uuid.UUID, provider string) (*models.Account, error)
	Update(ctx context.Context, account *models.Account) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Account, error)
}

// ScanEventRepository defines operations for scan events.
type ScanEventRepository interface {
	Create(ctx context.Context, event *models.ScanEvent) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.ScanEvent, error)
	ListByDevice(ctx context.Context, deviceID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByGuard(ctx context.Context, guardID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.ScanEvent, error)
}

// PasswordResetTokenRepository defines operations for reset tokens.
type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *models.PasswordResetToken) error
	GetByToken(ctx context.Context, token string) (*models.PasswordResetToken, error)
	GetValidByUser(ctx context.Context, userID uuid.UUID) ([]models.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

// AuditLogRepository defines operations for audit logs.
type AuditLogRepository interface {
	Create(ctx context.Context, log *models.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.AuditLog, error)
	ListByActor(ctx context.Context, actorID uuid.UUID, limit, offset int) ([]models.AuditLog, error)
	ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID, limit, offset int) ([]models.AuditLog, error)
	ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.AuditLog, error)
}