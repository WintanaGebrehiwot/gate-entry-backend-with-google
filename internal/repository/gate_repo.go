package repository

import (
	"context"
	"errors"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type gateRepo struct {
	db *gorm.DB
}

func NewGateRepository(db *gorm.DB) GateRepository {
	return &gateRepo{db: db}
}

func (r *gateRepo) Create(ctx context.Context, gate *models.Gate) error {
	return r.db.WithContext(ctx).Create(gate).Error
}

func (r *gateRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Gate, error) {
	var gate models.Gate
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&gate).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &gate, err
}

func (r *gateRepo) GetByName(ctx context.Context, name string) (*models.Gate, error) {
	var gate models.Gate
	err := r.db.WithContext(ctx).
		Where("gate_name = ?", name).
		First(&gate).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &gate, err
}

func (r *gateRepo) Update(ctx context.Context, gate *models.Gate) error {
	return r.db.WithContext(ctx).Save(gate).Error
}

func (r *gateRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Gate{}, "id = ?", id).Error
}

func (r *gateRepo) List(ctx context.Context, limit, offset int) ([]models.Gate, error) {
	var gates []models.Gate
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&gates).Error
	return gates, err
}

func (r *gateRepo) ListWithCount(ctx context.Context, limit, offset int) ([]models.Gate, int64, error) {
	var gates []models.Gate
	var count int64

	err := r.db.WithContext(ctx).Model(&models.Gate{}).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&gates).Error

	return gates, count, err
}