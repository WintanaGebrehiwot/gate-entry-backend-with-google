package repository

import (
	"context"
	"errors"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type auditLogRepo struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) AuditLogRepository {
	return &auditLogRepo{db: db}
}

func (r *auditLogRepo) Create(ctx context.Context, log *models.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *auditLogRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.AuditLog, error) {
	var log models.AuditLog
	err := r.db.WithContext(ctx).
		Preload("Actor").
		Where("id = ?", id).
		First(&log).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &log, err
}

func (r *auditLogRepo) ListByActor(ctx context.Context, actorID uuid.UUID, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.WithContext(ctx).
		Where("actor_id = ?", actorID).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

func (r *auditLogRepo) ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.WithContext(ctx).
		Where("target_type = ? AND target_id = ?", targetType, targetID).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

func (r *auditLogRepo) ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.WithContext(ctx).
		Where("created_at BETWEEN ? AND ?", start, end).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}