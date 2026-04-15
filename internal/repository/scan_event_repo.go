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