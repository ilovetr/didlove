package service

import (
	"context"
	"time"

	"didlove-backend/internal/config"
	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
)

// Services 服务集合
type Services struct {
	User         UserService
	Auth         AuthService
	Wechat       WechatService
	Record       RecordService
	Partner      PartnerService
	AppLock      AppLockService
	Subscription SubscriptionService
	Risk         RiskService
	Admin        AdminService
}

// NewServices 创建服务集合
func NewServices(repos *repository.Repositories, cfg *config.Config) *Services {
	// 创建认证服务
	authSvc := NewAuthService(cfg.JWT.Secret, cfg.JWT.ExpiresIn)

	// 创建微信服务（模拟实现）
	wechatSvc := &mockWechatService{}

	// 创建用户服务
	userSvc := NewUserService(repos.User, authSvc, wechatSvc)

	// 创建应用锁服务
	appLockSvc := NewAppLockService(repos.AppLock)

	// 创建订阅服务
	subscriptionSvc := NewSubscriptionService(repos.Subscription, repos.SubscriptionPlan, repos.Order)

	// 创建风控服务
	riskSvc := NewRiskService(repos.Risk, repos.Record, repos.User)

	// 创建管理端服务
	adminSvc := NewAdminService(repos.Admin, repos.User, authSvc)

	return &Services{
		User:         userSvc,
		Auth:         authSvc,
		Wechat:       wechatSvc,
		Record:       NewRecordService(repos.Record),
		Partner:      NewPartnerService(repos.Partner),
		AppLock:      appLockSvc,
		Subscription: subscriptionSvc,
		Risk:         riskSvc,
		Admin:        adminSvc,
	}
}

// RecordService 记录服务接口
type RecordService interface {
	// 性爱记录
	CreateSexRecord(ctx context.Context, userID string, req *CreateSexRecordRequest) (*model.SexRecord, error)
	GetSexRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.SexRecord, error)
	GetSexRecordByID(ctx context.Context, userID, recordID string) (*model.SexRecord, error)
	UpdateSexRecord(ctx context.Context, userID string, recordID string, req *UpdateSexRecordRequest) error
	DeleteSexRecord(ctx context.Context, userID, recordID string) error

	// 自慰记录
	CreateMasturbationRecord(ctx context.Context, userID string, req *CreateMasturbationRecordRequest) (*model.MasturbationRecord, error)
	GetMasturbationRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.MasturbationRecord, error)
	GetMasturbationRecordByID(ctx context.Context, userID, recordID string) (*model.MasturbationRecord, error)
	UpdateMasturbationRecord(ctx context.Context, userID string, recordID string, req *UpdateMasturbationRecordRequest) error
	DeleteMasturbationRecord(ctx context.Context, userID, recordID string) error

	// 统计
	GetStatistics(ctx context.Context, userID string, startDate, endDate time.Time) (*StatisticsResponse, error)
}

// PartnerService 伴侣服务接口
type PartnerService interface {
	CreatePartner(ctx context.Context, userID string, req *CreatePartnerRequest) (*model.Partner, error)
	GetPartners(ctx context.Context, userID string) ([]*model.Partner, error)
	GetPartnerByID(ctx context.Context, userID, partnerID string) (*model.Partner, error)
	UpdatePartner(ctx context.Context, userID string, partnerID string, req *UpdatePartnerRequest) error
	DeletePartner(ctx context.Context, userID, partnerID string) error
	CheckPartnerHasRecords(ctx context.Context, partnerID string) (bool, error)
}

// AppLockService 应用锁服务接口
type AppLockService interface {
	SetLock(ctx context.Context, userID string, password string) error
	VerifyLock(ctx context.Context, userID string, password string) (bool, error)
	UpdateLock(ctx context.Context, userID string, oldPassword string, newPassword string) error
	RemoveLock(ctx context.Context, userID string, password string) error
	IsLocked(ctx context.Context, userID string) (bool, error)
	GetLockStatus(ctx context.Context, userID string) (*LockStatusResponse, error)
}

type recordService struct {
	repo repository.RecordRepository
}

// NewRecordService 创建记录服务
func NewRecordService(repo repository.RecordRepository) RecordService {
	return &recordService{repo: repo}
}

type partnerService struct {
	repo repository.PartnerRepository
}

// NewPartnerService 创建伴侣服务
func NewPartnerService(repo repository.PartnerRepository) PartnerService {
	return &partnerService{repo: repo}
}

type appLockService struct {
	repo repository.AppLockRepository
}

// NewAppLockService 创建应用锁服务
func NewAppLockService(repo repository.AppLockRepository) AppLockService {
	return &appLockService{repo: repo}
}

// mockWechatService 微信服务模拟实现
type mockWechatService struct{}

func (m *mockWechatService) Code2Session(ctx context.Context, code string) (*WechatSessionResponse, error) {
	// 模拟微信登录响应
	return &WechatSessionResponse{
		OpenID:     "mock_openid_" + code,
		SessionKey: "mock_session_key",
		UnionID:    "mock_unionid",
	}, nil
}
