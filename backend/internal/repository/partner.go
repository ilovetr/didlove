package repository

import (
	"context"
	"errors"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// PartnerRepository 伴侣仓库接口
type PartnerRepository interface {
	Create(ctx context.Context, partner *model.Partner) error
	GetByID(ctx context.Context, id string) (*model.Partner, error)
	GetByUserID(ctx context.Context, userID string) ([]*model.Partner, error)
	Update(ctx context.Context, partner *model.Partner) error
	Delete(ctx context.Context, id string) error
	HasRecords(ctx context.Context, partnerID string) (bool, error)
}

var (
	ErrPartnerNotFound = errors.New("partner not found")
)

type partnerRepository struct {
	db *gorm.DB
}

// NewPartnerRepository 创建伴侣仓库
func NewPartnerRepository(db *gorm.DB) PartnerRepository {
	return &partnerRepository{db: db}
}

// Create 创建伴侣
func (r *partnerRepository) Create(ctx context.Context, partner *model.Partner) error {
	return r.db.WithContext(ctx).Create(partner).Error
}

// GetByID 根据ID获取伴侣
func (r *partnerRepository) GetByID(ctx context.Context, id string) (*model.Partner, error) {
	var partner model.Partner
	if err := r.db.WithContext(ctx).First(&partner, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPartnerNotFound
		}
		return nil, err
	}
	return &partner, nil
}

// GetByUserID 根据用户ID获取伴侣列表
func (r *partnerRepository) GetByUserID(ctx context.Context, userID string) ([]*model.Partner, error) {
	var partners []*model.Partner
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = 0", userID).
		Order("created_at DESC").
		Find(&partners).Error
	return partners, err
}

// Update 更新伴侣
func (r *partnerRepository) Update(ctx context.Context, partner *model.Partner) error {
	return r.db.WithContext(ctx).Save(partner).Error
}

// Delete 删除伴侣（软删除）
func (r *partnerRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&model.Partner{}).
		Where("id = ?", id).
		Update("status", 1).Error
}

// HasRecords 检查伴侣是否有关联记录
func (r *partnerRepository) HasRecords(ctx context.Context, partnerID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.SexRecord{}).
		Where("partner_id = ?", partnerID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
