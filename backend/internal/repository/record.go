package repository

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// RecordRepository 记录仓库接口
type RecordRepository interface {
	// 性爱记录
	CreateSexRecord(ctx context.Context, record *model.SexRecord) error
	GetSexRecordsByUserID(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.SexRecord, error)
	GetSexRecordByID(ctx context.Context, id string) (*model.SexRecord, error)
	UpdateSexRecord(ctx context.Context, record *model.SexRecord) error
	DeleteSexRecord(ctx context.Context, id string) error

	// 自慰记录
	CreateMasturbationRecord(ctx context.Context, record *model.MasturbationRecord) error
	GetMasturbationRecordsByUserID(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.MasturbationRecord, error)
	GetMasturbationRecordByID(ctx context.Context, id string) (*model.MasturbationRecord, error)
	UpdateMasturbationRecord(ctx context.Context, record *model.MasturbationRecord) error
	DeleteMasturbationRecord(ctx context.Context, id string) error
}

var (
	ErrRecordNotFound = errors.New("record not found")
)

type recordRepository struct {
	db *gorm.DB
}

// NewRecordRepository 创建记录仓库
func NewRecordRepository(db *gorm.DB) RecordRepository {
	return &recordRepository{db: db}
}

// CreateSexRecord 创建性爱记录
func (r *recordRepository) CreateSexRecord(ctx context.Context, record *model.SexRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetSexRecordsByUserID 根据用户ID获取性爱记录列表
func (r *recordRepository) GetSexRecordsByUserID(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.SexRecord, error) {
	var records []*model.SexRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND record_time BETWEEN ? AND ?", userID, startDate, endDate).
		Order("record_time DESC").
		Find(&records).Error
	return records, err
}

// GetSexRecordByID 根据ID获取性爱记录
func (r *recordRepository) GetSexRecordByID(ctx context.Context, id string) (*model.SexRecord, error) {
	var record model.SexRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &record, nil
}

// UpdateSexRecord 更新性爱记录
func (r *recordRepository) UpdateSexRecord(ctx context.Context, record *model.SexRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// DeleteSexRecord 删除性爱记录
func (r *recordRepository) DeleteSexRecord(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.SexRecord{}, "id = ?", id).Error
}

// CreateMasturbationRecord 创建自慰记录
func (r *recordRepository) CreateMasturbationRecord(ctx context.Context, record *model.MasturbationRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetMasturbationRecordsByUserID 根据用户ID获取自慰记录列表
func (r *recordRepository) GetMasturbationRecordsByUserID(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.MasturbationRecord, error) {
	var records []*model.MasturbationRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND record_time BETWEEN ? AND ?", userID, startDate, endDate).
		Order("record_time DESC").
		Find(&records).Error
	return records, err
}

// GetMasturbationRecordByID 根据ID获取自慰记录
func (r *recordRepository) GetMasturbationRecordByID(ctx context.Context, id string) (*model.MasturbationRecord, error) {
	var record model.MasturbationRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &record, nil
}

// UpdateMasturbationRecord 更新自慰记录
func (r *recordRepository) UpdateMasturbationRecord(ctx context.Context, record *model.MasturbationRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// DeleteMasturbationRecord 删除自慰记录
func (r *recordRepository) DeleteMasturbationRecord(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.MasturbationRecord{}, "id = ?", id).Error
}
