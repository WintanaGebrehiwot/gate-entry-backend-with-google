package repository

import (
	"context"
	"errors"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type scheduleRepo struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) ScheduleRepository {
	return &scheduleRepo{db: db}
}

func (r *scheduleRepo) Create(ctx context.Context, s *models.Schedule) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *scheduleRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Schedule, error) {
	var schedule models.Schedule
	err := r.db.WithContext(ctx).
		Preload("Guard").
		Preload("Gate").
		Preload("Creator").
		Where("id = ?", id).
		First(&schedule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &schedule, err
}

func (r *scheduleRepo) Update(ctx context.Context, s *models.Schedule) error {
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *scheduleRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Schedule{}, "id = ?", id).Error
}

func (r *scheduleRepo) ListByGuard(ctx context.Context, guardID uuid.UUID, limit, offset int) ([]models.Schedule, error) {
	var schedules []models.Schedule
	err := r.db.WithContext(ctx).
		Where("guard_id = ?", guardID).
		Limit(limit).
		Offset(offset).
		Order("start_time DESC").
		Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepo) ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.Schedule, error) {
	var schedules []models.Schedule
	err := r.db.WithContext(ctx).
		Where("gate_id = ?", gateID).
		Limit(limit).
		Offset(offset).
		Order("start_time DESC").
		Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepo) ListByDateRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.Schedule, error) {
	var schedules []models.Schedule
	err := r.db.WithContext(ctx).
		Where("start_time >= ? AND end_time <= ?", start, end).
		Limit(limit).
		Offset(offset).
		Order("start_time DESC").
		Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepo) ListWithFilter(ctx context.Context, filter ScheduleFilter) ([]models.Schedule, int64, error) {
	var schedules []models.Schedule
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Schedule{})

	if filter.GuardID != nil {
		query = query.Where("guard_id = ?", *filter.GuardID)
	}
	if filter.GateID != nil {
		query = query.Where("gate_id = ?", *filter.GateID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.StartTime != nil && filter.EndTime != nil {
		query = query.Where("start_time >= ? AND end_time <= ?", *filter.StartTime, *filter.EndTime)
	} else if filter.StartTime != nil {
		query = query.Where("start_time >= ?", *filter.StartTime)
	} else if filter.EndTime != nil {
		query = query.Where("end_time <= ?", *filter.EndTime)
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Guard").
		Preload("Gate").
		Preload("Creator").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Order("start_time DESC").
		Find(&schedules).Error

	return schedules, count, err
}