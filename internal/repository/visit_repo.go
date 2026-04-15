package repository

import (
	"context"
	"errors"
	"time"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type visitRepo struct {
	db *gorm.DB
}

func NewVisitRepository(db *gorm.DB) VisitRepository {
	return &visitRepo{db: db}
}

func (r *visitRepo) Create(ctx context.Context, visit *models.Visit) error {
	return r.db.WithContext(ctx).Create(visit).Error
}

func (r *visitRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error) {
	var visit models.Visit
	err := r.db.WithContext(ctx).
		Preload("Visitor").
		Where("id = ?", id).
		First(&visit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visit, err
}

func (r *visitRepo) GetByVisitor(ctx context.Context, visitorID uuid.UUID, limit, offset int) ([]models.Visit, error) {
	var visits []models.Visit
	err := r.db.WithContext(ctx).
		Where("visitor_id = ?", visitorID).
		Limit(limit).
		Offset(offset).
		Order("valid_from DESC").
		Find(&visits).Error
	return visits, err
}

func (r *visitRepo) GetActiveVisits(ctx context.Context, visitorID uuid.UUID) ([]models.Visit, error) {
	var visits []models.Visit
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("visitor_id = ? AND status = ? AND valid_from <= ? AND valid_until >= ?",
			visitorID, "active", now, now).
		Find(&visits).Error
	return visits, err
}

func (r *visitRepo) Update(ctx context.Context, visit *models.Visit) error {
	return r.db.WithContext(ctx).Save(visit).Error
}

func (r *visitRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Visit{}, "id = ?", id).Error
}