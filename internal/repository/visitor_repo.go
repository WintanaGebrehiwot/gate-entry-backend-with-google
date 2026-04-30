package repository

import (
	"context"
	"errors"

	"gate_entry/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type visitorRepo struct {
	db *gorm.DB
}

func NewVisitorRepository(db *gorm.DB) VisitorRepository {
	return &visitorRepo{db: db}
}

func (r *visitorRepo) Create(ctx context.Context, visitor *models.Visitor) error {
	return r.db.WithContext(ctx).Create(visitor).Error
}

func (r *visitorRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Visitor, error) {
	var visitor models.Visitor
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&visitor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visitor, err
}

func (r *visitorRepo) GetByPhone(ctx context.Context, phone string) (*models.Visitor, error) {
	var visitor models.Visitor
	err := r.db.WithContext(ctx).
		Where("phone_number = ?", phone).
		First(&visitor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visitor, err
}

func (r *visitorRepo) Update(ctx context.Context, visitor *models.Visitor) error {
	return r.db.WithContext(ctx).Save(visitor).Error
}

func (r *visitorRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Visitor{}, "id = ?", id).Error
}

func (r *visitorRepo) List(ctx context.Context, limit, offset int) ([]models.Visitor, error) {
	var visitors []models.Visitor
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&visitors).Error
	return visitors, err
}

func (r *visitorRepo) ListBlacklisted(ctx context.Context, limit, offset int) ([]models.Visitor, error) {
	var visitors []models.Visitor
	err := r.db.WithContext(ctx).
		Where("is_blacklisted = ?", true).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&visitors).Error
	return visitors, err
}

func (r *visitorRepo) ListWithCount(ctx context.Context, limit, offset int) ([]models.Visitor, int64, error) {
	var visitors []models.Visitor
	var count int64

	err := r.db.WithContext(ctx).Model(&models.Visitor{}).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&visitors).Error

	return visitors, count, err
}

func (r *visitorRepo) UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&models.Visitor{}).
		Where("id = ?", id).
		Updates(fields).Error
}

func (r *visitorRepo) GetByEmail(ctx context.Context, email string) (*models.Visitor, error) {
	var visitor models.Visitor
	err := r.db.WithContext(ctx).
		Where("email = ?", email).
		First(&visitor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visitor, err
}

func (r *visitorRepo) GetByNationalID(ctx context.Context, nationalID string) (*models.Visitor, error) {
	var visitor models.Visitor
	err := r.db.WithContext(ctx).
		Where("national_id = ?", nationalID).
		First(&visitor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visitor, err
}

func (r *visitorRepo) GetByPhoneNumber(ctx context.Context, phone string) (*models.Visitor, error) {
	var visitor models.Visitor
	err := r.db.WithContext(ctx).
		Where("phone_number = ?", phone).
		First(&visitor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &visitor, err
}