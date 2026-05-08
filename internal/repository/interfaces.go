package repository

import (
	"context"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
)

// ---------------- UserRepository ----------------
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByPhoneNumber(ctx context.Context, phone string) (*models.User, error)
	GetByEmployeeID(ctx context.Context, employeeID string) (*models.User, error)
	GetByNationalID(ctx context.Context, nationalID string) (*models.User, error) // NEW
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.User, error)
	ListByRole(ctx context.Context, role string, limit, offset int) ([]models.User, error)
	ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.User, error)
	ListWithCount(ctx context.Context, limit, offset int) ([]models.User, int64, error)
	UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
}

// ---------------- GateRepository ----------------
type GateRepository interface {
	Create(ctx context.Context, gate *models.Gate) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Gate, error)
	GetByName(ctx context.Context, name string) (*models.Gate, error)
	Update(ctx context.Context, gate *models.Gate) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.Gate, error)
	ListWithCount(ctx context.Context, limit, offset int) ([]models.Gate, int64, error)
}

// ---------------- DeviceRepository ----------------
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
	ListWithCount(ctx context.Context, limit, offset int) ([]models.Device, int64, error)
	ListByStatusWithCount(ctx context.Context, status string, limit, offset int) ([]models.Device, int64, error)
	UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
	CountByStatus(ctx context.Context, status string) (int64, error)
}

// ---------------- VisitorRepository ----------------
type VisitorRepository interface {
	Create(ctx context.Context, visitor *models.Visitor) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Visitor, error)
	GetByPhone(ctx context.Context, phone string) (*models.Visitor, error)
	GetByEmail(ctx context.Context, email string) (*models.Visitor, error)           // NEW
	GetByPhoneNumber(ctx context.Context, phone string) (*models.Visitor, error)     // NEW
	GetByNationalID(ctx context.Context, nationalID string) (*models.Visitor, error) // NEW
	Update(ctx context.Context, visitor *models.Visitor) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]models.Visitor, error)
	ListBlacklisted(ctx context.Context, limit, offset int) ([]models.Visitor, error)
	ListWithCount(ctx context.Context, limit, offset int) ([]models.Visitor, int64, error)
	UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
}

// ---------------- VisitRepository ----------------
type VisitRepository interface {
	Create(ctx context.Context, visit *models.Visit) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error)
	GetByVisitor(ctx context.Context, visitorID uuid.UUID, limit, offset int) ([]models.Visit, error)
	GetActiveVisits(ctx context.Context, visitorID uuid.UUID) ([]models.Visit, error)
	Update(ctx context.Context, visit *models.Visit) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListWithCount(ctx context.Context, limit, offset int) ([]models.Visit, int64, error)
	ListByVisitorWithCount(ctx context.Context, visitorID uuid.UUID, limit, offset int) ([]models.Visit, int64, error)
	ListByStatusWithCount(ctx context.Context, status string, limit, offset int) ([]models.Visit, int64, error)
	CountActive(ctx context.Context) (int64, error)
}

// ---------------- AccountRepository ----------------
type AccountRepository interface {
	Create(ctx context.Context, account *models.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Account, error)
	GetByProvider(ctx context.Context, provider, providerUserID string) (*models.Account, error)
	GetByUserAndProvider(ctx context.Context, userID uuid.UUID, provider string) (*models.Account, error)
	Update(ctx context.Context, account *models.Account) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Account, error)
}

// ---------------- ScanEventRepository ----------------
type ScanEventRepository interface {
	Create(ctx context.Context, event *models.ScanEvent) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.ScanEvent, error)
	ListByDevice(ctx context.Context, deviceID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByGuard(ctx context.Context, guardID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.ScanEvent, error)
	ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.ScanEvent, error)
	ListWithFilter(ctx context.Context, filter ScanEventFilter) ([]models.ScanEvent, int64, error)
	ListByGuardAndTimeRange(ctx context.Context, guardID uuid.UUID, start, end time.Time) ([]models.ScanEvent, error)
	ListRecent(ctx context.Context, limit int) ([]models.ScanEvent, error)
	CountToday(ctx context.Context) (int64, error)
	CountTodayByAction(ctx context.Context, action string) (int64, error) // NEW
}

type ScanEventFilter struct {
	GateID  string
	GuardID string
	Success string // "true" or "false"
	Limit   int
	Offset  int
}

// ---------------- PasswordResetTokenRepository ----------------
type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *models.PasswordResetToken) error
	GetByToken(ctx context.Context, token string) (*models.PasswordResetToken, error)
	GetValidByUser(ctx context.Context, userID uuid.UUID) ([]models.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

// ---------------- AuditLogRepository ----------------
type AuditLogRepository interface {
	Create(ctx context.Context, log *models.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.AuditLog, error)
	ListByActor(ctx context.Context, actorID uuid.UUID, limit, offset int) ([]models.AuditLog, error)
	ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID, limit, offset int) ([]models.AuditLog, error)
	ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.AuditLog, error)
	ListWithCount(ctx context.Context, filter AuditLogFilter, limit, offset int) ([]models.AuditLog, int64, error)
}

type AuditLogFilter struct {
	ActorID    *uuid.UUID
	TargetType string
	TargetID   *uuid.UUID
	StartTime  *time.Time
	EndTime    *time.Time
}

// ---------------- ScheduleRepository (NEW) ----------------
type ScheduleRepository interface {
	Create(ctx context.Context, schedule *models.Schedule) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Schedule, error)
	Update(ctx context.Context, schedule *models.Schedule) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGuard(ctx context.Context, guardID uuid.UUID, limit, offset int) ([]models.Schedule, error)
	ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.Schedule, error)
	ListByDateRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.Schedule, error)
	ListWithFilter(ctx context.Context, filter ScheduleFilter) ([]models.Schedule, int64, error)
}

type ScheduleFilter struct {
	GuardID   *uuid.UUID
	GateID    *uuid.UUID
	Status    string
	StartTime *time.Time
	EndTime   *time.Time
	Limit     int
	Offset    int
}