package repository

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// AdminRepository 管理员仓库接口
type AdminRepository interface {
	Create(ctx context.Context, admin *model.AdminUser) error
	GetByID(ctx context.Context, id string) (*model.AdminUser, error)
	GetByUsername(ctx context.Context, username string) (*model.AdminUser, error)
	GetAll(ctx context.Context) ([]*model.AdminUser, error)
	Update(ctx context.Context, admin *model.AdminUser) error
	Delete(ctx context.Context, id string) error

	// 引导页管理
	CreateGuidePage(ctx context.Context, page *model.GuidePage) error
	GetGuidePages(ctx context.Context) ([]*model.GuidePage, error)
	GetGuidePageByID(ctx context.Context, id string) (*model.GuidePage, error)
	UpdateGuidePage(ctx context.Context, page *model.GuidePage) error

	// 社交软件管理
	CreateSocialApp(ctx context.Context, app *model.SocialApp) error
	GetSocialApps(ctx context.Context) ([]*model.SocialApp, error)
	GetSocialAppByID(ctx context.Context, id string) (*model.SocialApp, error)
	GetSocialAppByCode(ctx context.Context, code string) (*model.SocialApp, error)
	UpdateSocialApp(ctx context.Context, app *model.SocialApp) error
	DeleteSocialApp(ctx context.Context, id string) error

	// 风险报告管理
	GetRiskReports(ctx context.Context, status string, page, size int) ([]*model.RiskReport, int64, error)
	GetRiskReportByID(ctx context.Context, id string) (*model.RiskReport, error)
	UpdateRiskReport(ctx context.Context, report *model.RiskReport) error
	GetPendingRiskReportCount(ctx context.Context) (int64, error)
}

var (
	ErrAdminNotFound      = errors.New("admin not found")
	ErrGuidePageNotFound  = errors.New("guide page not found")
	ErrSocialAppNotFound  = errors.New("social app not found")
	ErrRiskReportNotFound = errors.New("risk report not found")
)

type adminRepository struct {
	db *gorm.DB
}

// NewAdminRepository 创建管理员仓库
func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

// Create 创建管理员
func (r *adminRepository) Create(ctx context.Context, admin *model.AdminUser) error {
	return r.db.WithContext(ctx).Create(admin).Error
}

// GetByID 根据ID获取管理员
func (r *adminRepository) GetByID(ctx context.Context, id string) (*model.AdminUser, error) {
	var admin model.AdminUser
	if err := r.db.WithContext(ctx).First(&admin, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAdminNotFound
		}
		return nil, err
	}
	return &admin, nil
}

// GetByUsername 根据用户名获取管理员
func (r *adminRepository) GetByUsername(ctx context.Context, username string) (*model.AdminUser, error) {
	var admin model.AdminUser
	if err := r.db.WithContext(ctx).First(&admin, "username = ?", username).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAdminNotFound
		}
		return nil, err
	}
	return &admin, nil
}

// GetAll 获取所有管理员
func (r *adminRepository) GetAll(ctx context.Context) ([]*model.AdminUser, error) {
	var admins []*model.AdminUser
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&admins).Error
	return admins, err
}

// Update 更新管理员
func (r *adminRepository) Update(ctx context.Context, admin *model.AdminUser) error {
	return r.db.WithContext(ctx).Save(admin).Error
}

// Delete 删除管理员
func (r *adminRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.AdminUser{}, "id = ?", id).Error
}

// CreateGuidePage 创建引导页
func (r *adminRepository) CreateGuidePage(ctx context.Context, page *model.GuidePage) error {
	return r.db.WithContext(ctx).Create(page).Error
}

// GetGuidePages 获取引导页列表
func (r *adminRepository) GetGuidePages(ctx context.Context) ([]*model.GuidePage, error) {
	var pages []*model.GuidePage
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&pages).Error
	return pages, err
}

// GetGuidePageByID 根据ID获取引导页
func (r *adminRepository) GetGuidePageByID(ctx context.Context, id string) (*model.GuidePage, error) {
	var page model.GuidePage
	if err := r.db.WithContext(ctx).First(&page, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGuidePageNotFound
		}
		return nil, err
	}
	return &page, nil
}

// UpdateGuidePage 更新引导页
func (r *adminRepository) UpdateGuidePage(ctx context.Context, page *model.GuidePage) error {
	return r.db.WithContext(ctx).Save(page).Error
}

// CreateSocialApp 创建社交软件
func (r *adminRepository) CreateSocialApp(ctx context.Context, app *model.SocialApp) error {
	return r.db.WithContext(ctx).Create(app).Error
}

// GetSocialApps 获取社交软件列表
func (r *adminRepository) GetSocialApps(ctx context.Context) ([]*model.SocialApp, error) {
	var apps []*model.SocialApp
	err := r.db.WithContext(ctx).Order("sort_order ASC").Find(&apps).Error
	return apps, err
}

// GetSocialAppByID 根据ID获取社交软件
func (r *adminRepository) GetSocialAppByID(ctx context.Context, id string) (*model.SocialApp, error) {
	var app model.SocialApp
	if err := r.db.WithContext(ctx).First(&app, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSocialAppNotFound
		}
		return nil, err
	}
	return &app, nil
}

// GetSocialAppByCode 根据Code获取社交软件
func (r *adminRepository) GetSocialAppByCode(ctx context.Context, code string) (*model.SocialApp, error) {
	var app model.SocialApp
	if err := r.db.WithContext(ctx).First(&app, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSocialAppNotFound
		}
		return nil, err
	}
	return &app, nil
}

// UpdateSocialApp 更新社交软件
func (r *adminRepository) UpdateSocialApp(ctx context.Context, app *model.SocialApp) error {
	return r.db.WithContext(ctx).Save(app).Error
}

// DeleteSocialApp 删除社交软件
func (r *adminRepository) DeleteSocialApp(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.SocialApp{}, "id = ?", id).Error
}

// GetRiskReports 获取风险报告列表
func (r *adminRepository) GetRiskReports(ctx context.Context, status string, page, size int) ([]*model.RiskReport, int64, error) {
	var reports []*model.RiskReport
	var total int64

	query := r.db.WithContext(ctx).Model(&model.RiskReport{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&reports).Error; err != nil {
		return nil, 0, err
	}

	return reports, total, nil
}

// GetRiskReportByID 根据ID获取风险报告
func (r *adminRepository) GetRiskReportByID(ctx context.Context, id string) (*model.RiskReport, error) {
	var report model.RiskReport
	if err := r.db.WithContext(ctx).First(&report, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRiskReportNotFound
		}
		return nil, err
	}
	return &report, nil
}

// UpdateRiskReport 更新风险报告
func (r *adminRepository) UpdateRiskReport(ctx context.Context, report *model.RiskReport) error {
	return r.db.WithContext(ctx).Save(report).Error
}

// GetPendingRiskReportCount 获取待处理风险报告数量
func (r *adminRepository) GetPendingRiskReportCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.RiskReport{}).Where("status = ?", "pending").Count(&count).Error
	return count, err
}
