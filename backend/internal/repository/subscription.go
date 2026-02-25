package repository

import (
	"context"
	"errors"

	"didlove-backend/internal/model"

	"gorm.io/gorm"
)

// SubscriptionRepository 订阅仓库接口
type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *model.Subscription) error
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	GetActiveByUserID(ctx context.Context, userID string) (*model.Subscription, error)
	Update(ctx context.Context, subscription *model.Subscription) error
}

// SubscriptionPlanRepository 订阅套餐仓库接口
type SubscriptionPlanRepository interface {
	GetActivePlans(ctx context.Context) ([]*model.SubscriptionPlan, error)
	GetByType(ctx context.Context, planType string) (*model.SubscriptionPlan, error)
}

// OrderRepository 订单仓库接口
type OrderRepository interface {
	Create(ctx context.Context, order *model.Order) error
	GetByID(ctx context.Context, id string) (*model.Order, error)
	Update(ctx context.Context, order *model.Order) error
}

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrPlanNotFound         = errors.New("subscription plan not found")
	ErrOrderNotFound        = errors.New("order not found")
)

type subscriptionRepository struct {
	db *gorm.DB
}

// NewSubscriptionRepository 创建订阅仓库
func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

// Create 创建订阅
func (r *subscriptionRepository) Create(ctx context.Context, subscription *model.Subscription) error {
	return r.db.WithContext(ctx).Create(subscription).Error
}

// GetByID 根据ID获取订阅
func (r *subscriptionRepository) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	var subscription model.Subscription
	if err := r.db.WithContext(ctx).First(&subscription, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}
	return &subscription, nil
}

// GetActiveByUserID 获取用户有效的订阅
func (r *subscriptionRepository) GetActiveByUserID(ctx context.Context, userID string) (*model.Subscription, error) {
	var subscription model.Subscription
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND status IN (?, ?)", userID, "active", "pending").
		Order("created_at DESC").
		First(&subscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}
	return &subscription, nil
}

// Update 更新订阅
func (r *subscriptionRepository) Update(ctx context.Context, subscription *model.Subscription) error {
	return r.db.WithContext(ctx).Save(subscription).Error
}

type subscriptionPlanRepository struct {
	db *gorm.DB
}

// NewSubscriptionPlanRepository 创建订阅套餐仓库
func NewSubscriptionPlanRepository(db *gorm.DB) SubscriptionPlanRepository {
	return &subscriptionPlanRepository{db: db}
}

// GetActivePlans 获取有效的订阅套餐
func (r *subscriptionPlanRepository) GetActivePlans(ctx context.Context) ([]*model.SubscriptionPlan, error) {
	var plans []*model.SubscriptionPlan
	err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("monthly_price ASC").
		Find(&plans).Error
	return plans, err
}

// GetByType 根据类型获取订阅套餐
func (r *subscriptionPlanRepository) GetByType(ctx context.Context, planType string) (*model.SubscriptionPlan, error) {
	var plan model.SubscriptionPlan
	if err := r.db.WithContext(ctx).
		Where("type = ? AND is_active = ?", planType, true).
		First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	return &plan, nil
}

type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository 创建订单仓库
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create 创建订单
func (r *orderRepository) Create(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetByID 根据ID获取订单
func (r *orderRepository) GetByID(ctx context.Context, id string) (*model.Order, error) {
	var order model.Order
	if err := r.db.WithContext(ctx).First(&order, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &order, nil
}

// Update 更新订单
func (r *orderRepository) Update(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}
