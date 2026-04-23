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

func (r *auditLogRepo) ListWithCount(ctx context.Context, filter AuditLogFilter, limit, offset int) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var count int64

	query := r.db.WithContext(ctx).Model(&models.AuditLog{})

	if filter.ActorID != nil {
		query = query.Where("actor_id = ?", *filter.ActorID)
	}
	if filter.TargetType != "" && filter.TargetID != nil {
		query = query.Where("target_type = ? AND target_id = ?", filter.TargetType, *filter.TargetID)
	}
	if filter.StartTime != nil && filter.EndTime != nil {
		query = query.Where("created_at BETWEEN ? AND ?", *filter.StartTime, *filter.EndTime)
	} else if filter.StartTime != nil {
		query = query.Where("created_at >= ?", *filter.StartTime)
	} else if filter.EndTime != nil {
		query = query.Where("created_at <= ?", *filter.EndTime)
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Actor").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&logs).Error

	return logs, count, err
}