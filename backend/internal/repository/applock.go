package repository

import (
	"context"
	"errors"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// AppLockRepository 应用锁仓库接口
type AppLockRepository interface {
	Create(ctx context.Context, lock *model.AppLock) error
	GetByUserID(ctx context.Context, userID string) (*model.AppLock, error)
	Update(ctx context.Context, lock *model.AppLock) error
}

var (
	ErrAppLockNotFound = errors.New("app lock not found")
)

type appLockRepository struct {
	db *gorm.DB
}

// NewAppLockRepository 创建应用锁仓库
func NewAppLockRepository(db *gorm.DB) AppLockRepository {
	return &appLockRepository{db: db}
}

// Create 创建应用锁
func (r *appLockRepository) Create(ctx context.Context, lock *model.AppLock) error {
	return r.db.WithContext(ctx).Create(lock).Error
}

// GetByUserID 根据用户ID获取应用锁
func (r *appLockRepository) GetByUserID(ctx context.Context, userID string) (*model.AppLock, error) {
	var lock model.AppLock
	if err := r.db.WithContext(ctx).First(&lock, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAppLockNotFound
		}
		return nil, err
	}
	return &lock, nil
}

// Update 更新应用锁
func (r *appLockRepository) Update(ctx context.Context, lock *model.AppLock) error {
	return r.db.WithContext(ctx).Save(lock).Error
}
