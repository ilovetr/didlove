package repository

import (
	"context"
	"errors"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// RiskRepository 风控仓库接口
type RiskRepository interface {
	// 风险报告
	CreateReport(ctx context.Context, report *model.RiskReport) error
	GetReportsByUserID(ctx context.Context, userID string) ([]*model.RiskReport, error)
	GetReportByID(ctx context.Context, id string) (*model.RiskReport, error)

	// 风险通知
	CreateNotification(ctx context.Context, notification *model.RiskNotification) error
	GetNotificationsByUserID(ctx context.Context, userID string) ([]*model.RiskNotification, error)
	GetUnreadNotifications(ctx context.Context, userID string) ([]*model.RiskNotification, error)
	GetNotificationByID(ctx context.Context, id string) (*model.RiskNotification, error)
	UpdateNotification(ctx context.Context, notification *model.RiskNotification) error
}

var (
	ErrRiskReportNotFound      = errors.New("risk report not found")
	ErrRiskNotificationNotFound = errors.New("risk notification not found")
)

type riskRepository struct {
	db *gorm.DB
}

// NewRiskRepository 创建风控仓库
func NewRiskRepository(db *gorm.DB) RiskRepository {
	return &riskRepository{db: db}
}

// CreateReport 创建风险报告
func (r *riskRepository) CreateReport(ctx context.Context, report *model.RiskReport) error {
	return r.db.WithContext(ctx).Create(report).Error
}

// GetReportsByUserID 根据用户ID获取风险报告
func (r *riskRepository) GetReportsByUserID(ctx context.Context, userID string) ([]*model.RiskReport, error) {
	var reports []*model.RiskReport
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&reports).Error
	return reports, err
}

// GetReportByID 根据ID获取风险报告
func (r *riskRepository) GetReportByID(ctx context.Context, id string) (*model.RiskReport, error) {
	var report model.RiskReport
	if err := r.db.WithContext(ctx).First(&report, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRiskReportNotFound
		}
		return nil, err
	}
	return &report, nil
}

// CreateNotification 创建风险通知
func (r *riskRepository) CreateNotification(ctx context.Context, notification *model.RiskNotification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// GetNotificationsByUserID 根据用户ID获取风险通知
func (r *riskRepository) GetNotificationsByUserID(ctx context.Context, userID string) ([]*model.RiskNotification, error) {
	var notifications []*model.RiskNotification
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

// GetUnreadNotifications 获取未读风险通知
func (r *riskRepository) GetUnreadNotifications(ctx context.Context, userID string) ([]*model.RiskNotification, error) {
	var notifications []*model.RiskNotification
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_read = ?", userID, false).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

// GetNotificationByID 根据ID获取风险通知
func (r *riskRepository) GetNotificationByID(ctx context.Context, id string) (*model.RiskNotification, error) {
	var notification model.RiskNotification
	if err := r.db.WithContext(ctx).First(&notification, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRiskNotificationNotFound
		}
		return nil, err
	}
	return &notification, nil
}

// UpdateNotification 更新风险通知
func (r *riskRepository) UpdateNotification(ctx context.Context, notification *model.RiskNotification) error {
	return r.db.WithContext(ctx).Save(notification).Error
}
