package repository

import (
	"context"
	"errors"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type deviceRepo struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) DeviceRepository {
	return &deviceRepo{db: db}
}

func (r *deviceRepo) Create(ctx context.Context, device *models.Device) error {
	return r.db.WithContext(ctx).Create(device).Error
}

func (r *deviceRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Device, error) {
	var device models.Device
	err := r.db.WithContext(ctx).
		Preload("Approver").
		Preload("Creator").
		Preload("Updater").
		Where("id = ?", id).
		First(&device).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &device, err
}

func (r *deviceRepo) GetByQRToken(ctx context.Context, token string) (*models.Device, error) {
	var device models.Device
	err := r.db.WithContext(ctx).
		Where("qr_token = ?", token).
		First(&device).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &device, err
}

func (r *deviceRepo) GetBySerialNumber(ctx context.Context, serial string) (*models.Device, error) {
	var device models.Device
	err := r.db.WithContext(ctx).
		Where("serial_number = ?", serial).
		First(&device).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &device, err
}

func (r *deviceRepo) GetByOwner(ctx context.Context, ownerID uuid.UUID, ownerType string) ([]models.Device, error) {
	var devices []models.Device
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND owner_type = ?", ownerID, ownerType).
		Find(&devices).Error
	return devices, err
}

func (r *deviceRepo) Update(ctx context.Context, device *models.Device) error {
	return r.db.WithContext(ctx).Save(device).Error
}

func (r *deviceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Device{}, "id = ?", id).Error
}

func (r *deviceRepo) List(ctx context.Context, limit, offset int) ([]models.Device, error) {
	var devices []models.Device
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&devices).Error
	return devices, err
}

func (r *deviceRepo) ListByStatus(ctx context.Context, status string, limit, offset int) ([]models.Device, error) {
	var devices []models.Device
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&devices).Error
	return devices, err
}

func (r *deviceRepo) ListByOwner(ctx context.Context, ownerID uuid.UUID, ownerType string) ([]models.Device, error) {
	var devices []models.Device
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND owner_type = ?", ownerID, ownerType).
		Find(&devices).Error
	return devices, err
}

func (r *deviceRepo) ListWithCount(ctx context.Context, limit, offset int) ([]models.Device, int64, error) {
	var devices []models.Device
	var count int64

	err := r.db.WithContext(ctx).Model(&models.Device{}).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&devices).Error

	return devices, count, err
}

func (r *deviceRepo) ListByStatusWithCount(ctx context.Context, status string, limit, offset int) ([]models.Device, int64, error) {
	var devices []models.Device
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Device{}).Where("status = ?", status)
	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&devices).Error
	return devices, count, err
}

func (r *deviceRepo) UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("id = ?", id).
		Updates(fields).Error
}

func (r *deviceRepo) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}