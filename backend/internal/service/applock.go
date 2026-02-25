package service

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// AppLockService 应用锁服务接口
type AppLockService interface {
	SetLock(ctx context.Context, userID string, password string) error
	VerifyLock(ctx context.Context, userID string, password string) (bool, error)
	UpdateLock(ctx context.Context, userID string, oldPassword string, newPassword string) error
	RemoveLock(ctx context.Context, userID string, password string) error
	IsLocked(ctx context.Context, userID string) (bool, error)
	GetLockStatus(ctx context.Context, userID string) (*LockStatusResponse, error)
}

// LockStatusResponse 锁状态响应
type LockStatusResponse struct {
	Enabled      bool      `json:"enabled"`
	FailCount    int       `json:"fail_count"`
	LockUntil    time.Time `json:"lock_until"`
	IsLocked     bool      `json:"is_locked"`
	LockDuration int       `json:"lock_duration"` // 锁定剩余时间（秒）
}

type appLockService struct {
	repo repository.AppLockRepository
}

// NewAppLockService 创建应用锁服务
func NewAppLockService(repo repository.AppLockRepository) AppLockService {
	return &appLockService{repo: repo}
}

// SetLock 设置应用锁
func (s *appLockService) SetLock(ctx context.Context, userID string, password string) error {
	// 验证密码格式（4-6位数字）
	if !utils.IsValidLockPassword(password) {
		return errors.New("密码必须是4-6位数字")
	}

	// 密码哈希
	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	// 检查是否已存在
	existingLock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil && !errors.Is(err, repository.ErrAppLockNotFound) {
		return err
	}

	if existingLock != nil {
		// 更新现有锁
		existingLock.PasswordHash = passwordHash
		existingLock.Enabled = true
		existingLock.FailCount = 0
		existingLock.LockUntil = time.Time{}
		existingLock.UpdatedAt = time.Now()
		return s.repo.Update(ctx, existingLock)
	}

	// 创建新锁
	lock := &model.AppLock{
		ID:           utils.GenerateID(),
		UserID:       userID,
		PasswordHash: passwordHash,
		Enabled:      true,
		FailCount:    0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return s.repo.Create(ctx, lock)
}

// VerifyLock 验证应用锁密码
func (s *appLockService) VerifyLock(ctx context.Context, userID string, password string) (bool, error) {
	lock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrAppLockNotFound) {
			return false, errors.New("应用锁未设置")
		}
		return false, err
	}

	// 检查是否被锁定
	if time.Now().Before(lock.LockUntil) {
		return false, errors.New("应用锁已被锁定，请稍后再试")
	}

	// 验证密码
	if !utils.VerifyPassword(password, lock.PasswordHash) {
		// 密码错误，增加失败次数
		lock.FailCount++

		// 计算锁定时间
		if lock.FailCount >= 3 {
			// 3次错误后锁定5分钟，之后每错一次增加2分钟×错误次数
			lockDuration := 5 * time.Minute
			if lock.FailCount > 3 {
				lockDuration = time.Duration(5+(lock.FailCount-3)*2) * time.Minute
			}
			lock.LockUntil = time.Now().Add(lockDuration)
		}

		lock.UpdatedAt = time.Now()
		s.repo.Update(ctx, lock)
		return false, nil
	}

	// 密码正确，重置失败次数
	if lock.FailCount > 0 {
		lock.FailCount = 0
		lock.LockUntil = time.Time{}
		lock.UpdatedAt = time.Now()
		s.repo.Update(ctx, lock)
	}

	return true, nil
}

// UpdateLock 更新应用锁密码
func (s *appLockService) UpdateLock(ctx context.Context, userID string, oldPassword string, newPassword string) error {
	// 验证旧密码
	valid, err := s.VerifyLock(ctx, userID, oldPassword)
	if err != nil {
		return err
	}
	if !valid {
		return errors.New("旧密码错误")
	}

	// 验证新密码格式
	if !utils.IsValidLockPassword(newPassword) {
		return errors.New("新密码必须是4-6位数字")
	}

	// 新密码哈希
	newPasswordHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	lock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	lock.PasswordHash = newPasswordHash
	lock.UpdatedAt = time.Now()
	return s.repo.Update(ctx, lock)
}

// RemoveLock 移除应用锁
func (s *appLockService) RemoveLock(ctx context.Context, userID string, password string) error {
	// 验证密码
	valid, err := s.VerifyLock(ctx, userID, password)
	if err != nil {
		return err
	}
	if !valid {
		return errors.New("密码错误")
	}

	lock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	lock.Enabled = false
	lock.UpdatedAt = time.Now()
	return s.repo.Update(ctx, lock)
}

// IsLocked 检查应用锁是否被锁定
func (s *appLockService) IsLocked(ctx context.Context, userID string) (bool, error) {
	lock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrAppLockNotFound) {
			return false, nil
		}
		return false, err
	}

	if !lock.Enabled {
		return false, nil
	}

	return time.Now().Before(lock.LockUntil), nil
}

// GetLockStatus 获取应用锁状态
func (s *appLockService) GetLockStatus(ctx context.Context, userID string) (*LockStatusResponse, error) {
	lock, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrAppLockNotFound) {
			return &LockStatusResponse{
				Enabled:  false,
				IsLocked: false,
			}, nil
		}
		return nil, err
	}

	isLocked := time.Now().Before(lock.LockUntil)
	lockDuration := 0
	if isLocked {
		lockDuration = int(time.Until(lock.LockUntil).Seconds())
	}

	return &LockStatusResponse{
		Enabled:      lock.Enabled,
		FailCount:    lock.FailCount,
		LockUntil:    lock.LockUntil,
		IsLocked:     isLocked,
		LockDuration: lockDuration,
	}, nil
}
