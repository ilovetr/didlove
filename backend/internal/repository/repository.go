package repository

import (
	"context"
	"time"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// Repositories 仓库集合
type Repositories struct {
	User            UserRepository
	Record          RecordRepository
	Partner         PartnerRepository
	AppLock         AppLockRepository
	Subscription    SubscriptionRepository
	SubscriptionPlan SubscriptionPlanRepository
	Order           OrderRepository
	Risk            RiskRepository
	Admin           AdminRepository
}

// NewRepositories 创建仓库集合
func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		User:             NewUserRepository(db),
		Record:           NewRecordRepository(db),
		Partner:          NewPartnerRepository(db),
		AppLock:          NewAppLockRepository(db),
		Subscription:     NewSubscriptionRepository(db),
		SubscriptionPlan: NewSubscriptionPlanRepository(db),
		Order:            NewOrderRepository(db),
		Risk:             NewRiskRepository(db),
		Admin:            NewAdminRepository(db),
	}
}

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

// PartnerRepository 伴侣仓库接口
type PartnerRepository interface {
	Create(ctx context.Context, partner *model.Partner) error
	GetByID(ctx context.Context, id string) (*model.Partner, error)
	GetByUserID(ctx context.Context, userID string) ([]*model.Partner, error)
	Update(ctx context.Context, partner *model.Partner) error
	Delete(ctx context.Context, id string) error
	HasRecords(ctx context.Context, partnerID string) (bool, error)
}

// AppLockRepository 应用锁仓库接口
type AppLockRepository interface {
	Create(ctx context.Context, lock *model.AppLock) error
	GetByUserID(ctx context.Context, userID string) (*model.AppLock, error)
	Update(ctx context.Context, lock *model.AppLock) error
}

type recordRepository struct {
	db *gorm.DB
}

// NewRecordRepository 创建记录仓库
func NewRecordRepository(db *gorm.DB) RecordRepository {
	return &recordRepository{db: db}
}

type partnerRepository struct {
	db *gorm.DB
}

// NewPartnerRepository 创建伴侣仓库
func NewPartnerRepository(db *gorm.DB) PartnerRepository {
	return &partnerRepository{db: db}
}

type appLockRepository struct {
	db *gorm.DB
}

// NewAppLockRepository 创建应用锁仓库
func NewAppLockRepository(db *gorm.DB) AppLockRepository {
	return &appLockRepository{db: db}
}
