package repository

import (
	"context"
	"errors"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type scanEventRepo struct {
	db *gorm.DB
}

func NewScanEventRepository(db *gorm.DB) ScanEventRepository {
	return &scanEventRepo{db: db}
}

func (r *scanEventRepo) Create(ctx context.Context, event *models.ScanEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *scanEventRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.ScanEvent, error) {
	var event models.ScanEvent
	err := r.db.WithContext(ctx).
		Preload("Device").
		Preload("User").
		Preload("Guard").
		Preload("Gate").
		Where("id = ?", id).
		First(&event).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &event, err
}

func (r *scanEventRepo) ListByDevice(ctx context.Context, deviceID uuid.UUID, limit, offset int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Limit(limit).
		Offset(offset).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListByGuard(ctx context.Context, guardID uuid.UUID, limit, offset int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("guard_id = ?", guardID).
		Limit(limit).
		Offset(offset).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListByGate(ctx context.Context, gateID uuid.UUID, limit, offset int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("gate_id = ?", gateID).
		Limit(limit).
		Offset(offset).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("timestamp BETWEEN ? AND ?", start, end).
		Limit(limit).
		Offset(offset).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListWithFilter(ctx context.Context, filter ScanEventFilter) ([]models.ScanEvent, int64, error) {
	var events []models.ScanEvent
	var count int64

	query := r.db.WithContext(ctx).Model(&models.ScanEvent{})

	if filter.GateID != "" {
		if gateID, err := uuid.Parse(filter.GateID); err == nil {
			query = query.Where("gate_id = ?", gateID)
		}
	}
	if filter.GuardID != "" {
		if guardID, err := uuid.Parse(filter.GuardID); err == nil {
			query = query.Where("guard_id = ?", guardID)
		}
	}
	if filter.Success == "true" {
		query = query.Where("is_successful = ?", true)
	} else if filter.Success == "false" {
		query = query.Where("is_successful = ?", false)
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Device").
		Preload("User").
		Preload("Guard").
		Preload("Gate").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Order("timestamp DESC").
		Find(&events).Error

	return events, count, err
}

func (r *scanEventRepo) ListByGuardAndTimeRange(ctx context.Context, guardID uuid.UUID, start, end time.Time) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Where("guard_id = ? AND timestamp BETWEEN ? AND ?", guardID, start, end).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) ListRecent(ctx context.Context, limit int) ([]models.ScanEvent, error) {
	var events []models.ScanEvent
	err := r.db.WithContext(ctx).
		Preload("Device").
		Preload("User").
		Preload("Guard").
		Preload("Gate").
		Limit(limit).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *scanEventRepo) CountToday(ctx context.Context) (int64, error) {
	var count int64
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.WithContext(ctx).
		Model(&models.ScanEvent{}).
		Where("timestamp BETWEEN ? AND ?", startOfDay, endOfDay).
		Count(&count).Error
	return count, err
}

// CountTodayByAction returns the number of scan events of a given action (e.g. "entry"/"exit") today.
func (r *scanEventRepo) CountTodayByAction(ctx context.Context, action string) (int64, error) {
	var count int64
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.WithContext(ctx).
		Model(&models.ScanEvent{}).
		Where("timestamp BETWEEN ? AND ? AND action = ?", startOfDay, endOfDay, action).
		Count(&count).Error
	return count, err
}