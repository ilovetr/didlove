package service

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// AdminService 管理端服务接口
type AdminService interface {
	// 管理员登录
	Login(ctx context.Context, username, password string) (*AdminLoginResponse, error)
	
	// 管理员管理
	CreateAdmin(ctx context.Context, req *CreateAdminRequest) (*model.AdminUser, error)
	GetAdmins(ctx context.Context) ([]*model.AdminUser, error)
	UpdateAdmin(ctx context.Context, adminID string, req *UpdateAdminRequest) error
	DeleteAdmin(ctx context.Context, adminID string) error
	
	// 内容管理
	CreateGuidePage(ctx context.Context, req *CreateGuidePageRequest) (*model.GuidePage, error)
	GetGuidePages(ctx context.Context) ([]*model.GuidePage, error)
	UpdateGuidePage(ctx context.Context, pageID string, req *UpdateGuidePageRequest) error
	PublishGuidePage(ctx context.Context, pageID string) error
	
	// 社交软件配置
	CreateSocialApp(ctx context.Context, req *CreateSocialAppRequest) (*model.SocialApp, error)
	GetSocialApps(ctx context.Context) ([]*model.SocialApp, error)
	UpdateSocialApp(ctx context.Context, appID string, req *UpdateSocialAppRequest) error
	DeleteSocialApp(ctx context.Context, appID string) error
	
	// 用户管理
	GetUsers(ctx context.Context, page, size int) ([]*model.User, int64, error)
	GetUserDetail(ctx context.Context, userID string) (*model.User, error)
	DisableUser(ctx context.Context, userID string) error
	
	// 风险报告管理
	GetRiskReports(ctx context.Context, status string, page, size int) ([]*model.RiskReport, int64, error)
	ProcessRiskReport(ctx context.Context, reportID string, action string) error
	
	// 数据统计
	GetDashboardStats(ctx context.Context) (*DashboardStatsResponse, error)
}

// AdminLoginResponse 管理员登录响应
type AdminLoginResponse struct {
	Admin     *model.AdminUser `json:"admin"`
	Token     string           `json:"token"`
	ExpiresIn int              `json:"expires_in"`
}

// CreateAdminRequest 创建管理员请求
type CreateAdminRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role" binding:"required,oneof=super_admin operator compliance"`
}

// UpdateAdminRequest 更新管理员请求
type UpdateAdminRequest struct {
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Role   string `json:"role" binding:"omitempty,oneof=super_admin operator compliance"`
	Status int    `json:"status"`
}

// CreateGuidePageRequest 创建引导页请求
type CreateGuidePageRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Image   string `json:"image"`
}

// UpdateGuidePageRequest 更新引导页请求
type UpdateGuidePageRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Image   string `json:"image"`
}

// CreateSocialAppRequest 创建社交软件请求
type CreateSocialAppRequest struct {
	Name      string `json:"name" binding:"required"`
	Code      string `json:"code" binding:"required"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

// UpdateSocialAppRequest 更新社交软件请求
type UpdateSocialAppRequest struct {
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
	Enabled   *bool  `json:"enabled"`
}

// DashboardStatsResponse 仪表盘统计响应
type DashboardStatsResponse struct {
	TotalUsers        int64   `json:"total_users"`
	TodayNewUsers     int64   `json:"today_new_users"`
	SubscriptionUsers int64   `json:"subscription_users"`
	RiskReports       int64   `json:"risk_reports"`
	TodayIncome       float64 `json:"today_income"`
	PendingReports    int64   `json:"pending_reports"`
}

type adminService struct {
	repo      repository.AdminRepository
	userRepo  repository.UserRepository
	authSvc   AuthService
}

// NewAdminService 创建管理端服务
func NewAdminService(repo repository.AdminRepository, userRepo repository.UserRepository, authSvc AuthService) AdminService {
	return &adminService{
		repo:      repo,
		userRepo:  userRepo,
		authSvc:   authSvc,
	}
}

// Login 管理员登录
func (s *adminService) Login(ctx context.Context, username, password string) (*AdminLoginResponse, error) {
	admin, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, errors.New("账号或密码错误")
	}

	// 验证密码
	if !utils.VerifyPassword(password, admin.PasswordHash) {
		return nil, errors.New("账号或密码错误")
	}

	// 检查状态
	if admin.Status != 0 {
		return nil, errors.New("账号已被禁用")
	}

	// 更新最后登录时间
	admin.LastLoginAt = time.Now()
	s.repo.Update(ctx, admin)

	// 生成Token
	token, _, expiresIn, err := s.authSvc.GenerateToken(admin.ID)
	if err != nil {
		return nil, err
	}

	return &AdminLoginResponse{
		Admin:     admin,
		Token:     token,
		ExpiresIn: expiresIn,
	}, nil
}

// CreateAdmin 创建管理员
func (s *adminService) CreateAdmin(ctx context.Context, req *CreateAdminRequest) (*model.AdminUser, error) {
	// 检查用户名是否已存在
	_, err := s.repo.GetByUsername(ctx, req.Username)
	if err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 密码哈希
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	admin := &model.AdminUser{
		ID:           utils.GenerateID(),
		Username:     req.Username,
		PasswordHash: passwordHash,
		Email:        req.Email,
		Phone:        req.Phone,
		Role:         req.Role,
		Status:       0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, admin); err != nil {
		return nil, err
	}

	return admin, nil
}

// GetAdmins 获取管理员列表
func (s *adminService) GetAdmins(ctx context.Context) ([]*model.AdminUser, error) {
	return s.repo.GetAll(ctx)
}

// UpdateAdmin 更新管理员
func (s *adminService) UpdateAdmin(ctx context.Context, adminID string, req *UpdateAdminRequest) error {
	admin, err := s.repo.GetByID(ctx, adminID)
	if err != nil {
		return err
	}

	if req.Email != "" {
		admin.Email = req.Email
	}
	if req.Phone != "" {
		admin.Phone = req.Phone
	}
	if req.Role != "" {
		admin.Role = req.Role
	}
	admin.Status = req.Status
	admin.UpdatedAt = time.Now()

	return s.repo.Update(ctx, admin)
}

// DeleteAdmin 删除管理员
func (s *adminService) DeleteAdmin(ctx context.Context, adminID string) error {
	return s.repo.Delete(ctx, adminID)
}

// CreateGuidePage 创建引导页
func (s *adminService) CreateGuidePage(ctx context.Context, req *CreateGuidePageRequest) (*model.GuidePage, error) {
	page := &model.GuidePage{
		ID:        utils.GenerateID(),
		Title:     req.Title,
		Content:   req.Content,
		Image:     req.Image,
		Version:   1,
		Status:    "draft",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateGuidePage(ctx, page); err != nil {
		return nil, err
	}

	return page, nil
}

// GetGuidePages 获取引导页列表
func (s *adminService) GetGuidePages(ctx context.Context) ([]*model.GuidePage, error) {
	return s.repo.GetGuidePages(ctx)
}

// UpdateGuidePage 更新引导页
func (s *adminService) UpdateGuidePage(ctx context.Context, pageID string, req *UpdateGuidePageRequest) error {
	page, err := s.repo.GetGuidePageByID(ctx, pageID)
	if err != nil {
		return err
	}

	if req.Title != "" {
		page.Title = req.Title
	}
	if req.Content != "" {
		page.Content = req.Content
	}
	if req.Image != "" {
		page.Image = req.Image
	}
	page.Version++
	page.UpdatedAt = time.Now()

	return s.repo.UpdateGuidePage(ctx, page)
}

// PublishGuidePage 发布引导页
func (s *adminService) PublishGuidePage(ctx context.Context, pageID string) error {
	page, err := s.repo.GetGuidePageByID(ctx, pageID)
	if err != nil {
		return err
	}

	page.Status = "published"
	page.PublishedAt = time.Now()
	page.UpdatedAt = time.Now()

	return s.repo.UpdateGuidePage(ctx, page)
}

// CreateSocialApp 创建社交软件
func (s *adminService) CreateSocialApp(ctx context.Context, req *CreateSocialAppRequest) (*model.SocialApp, error) {
	// 检查code是否已存在
	_, err := s.repo.GetSocialAppByCode(ctx, req.Code)
	if err == nil {
		return nil, errors.New("社交软件代码已存在")
	}

	app := &model.SocialApp{
		ID:        utils.GenerateID(),
		Name:      req.Name,
		Code:      req.Code,
		Icon:      req.Icon,
		SortOrder: req.SortOrder,
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateSocialApp(ctx, app); err != nil {
		return nil, err
	}

	return app, nil
}

// GetSocialApps 获取社交软件列表
func (s *adminService) GetSocialApps(ctx context.Context) ([]*model.SocialApp, error) {
	return s.repo.GetSocialApps(ctx)
}

// UpdateSocialApp 更新社交软件
func (s *adminService) UpdateSocialApp(ctx context.Context, appID string, req *UpdateSocialAppRequest) error {
	app, err := s.repo.GetSocialAppByID(ctx, appID)
	if err != nil {
		return err
	}

	if req.Name != "" {
		app.Name = req.Name
	}
	if req.Icon != "" {
		app.Icon = req.Icon
	}
	if req.SortOrder != 0 {
		app.SortOrder = req.SortOrder
	}
	if req.Enabled != nil {
		app.Enabled = *req.Enabled
	}
	app.UpdatedAt = time.Now()

	return s.repo.UpdateSocialApp(ctx, app)
}

// DeleteSocialApp 删除社交软件
func (s *adminService) DeleteSocialApp(ctx context.Context, appID string) error {
	return s.repo.DeleteSocialApp(ctx, appID)
}

// GetUsers 获取用户列表
func (s *adminService) GetUsers(ctx context.Context, page, size int) ([]*model.User, int64, error) {
	return s.userRepo.GetList(ctx, page, size)
}

// GetUserDetail 获取用户详情
func (s *adminService) GetUserDetail(ctx context.Context, userID string) (*model.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

// DisableUser 禁用用户
func (s *adminService) DisableUser(ctx context.Context, userID string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	user.Status = 1
	return s.userRepo.Update(ctx, user)
}

// GetRiskReports 获取风险报告列表
func (s *adminService) GetRiskReports(ctx context.Context, status string, page, size int) ([]*model.RiskReport, int64, error) {
	return s.repo.GetRiskReports(ctx, status, page, size)
}

// ProcessRiskReport 处理风险报告
func (s *adminService) ProcessRiskReport(ctx context.Context, reportID string, action string) error {
	report, err := s.repo.GetRiskReportByID(ctx, reportID)
	if err != nil {
		return err
	}

	report.Status = "processed"
	return s.repo.UpdateRiskReport(ctx, report)
}

// GetDashboardStats 获取仪表盘统计
func (s *adminService) GetDashboardStats(ctx context.Context) (*DashboardStatsResponse, error) {
	stats := &DashboardStatsResponse{}

	// 获取总用户数
	totalUsers, err := s.userRepo.GetTotalCount(ctx)
	if err != nil {
		return nil, err
	}
	stats.TotalUsers = totalUsers

	// 获取今日新增用户数
	todayNewUsers, err := s.userRepo.GetTodayNewCount(ctx)
	if err != nil {
		return nil, err
	}
	stats.TodayNewUsers = todayNewUsers

	// 获取待处理风险报告数
	pendingReports, err := s.repo.GetPendingRiskReportCount(ctx)
	if err != nil {
		return nil, err
	}
	stats.PendingReports = pendingReports

	return stats, nil
}
