package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// SubscriptionService 订阅服务接口
type SubscriptionService interface {
	GetPlans(ctx context.Context) ([]*model.SubscriptionPlan, error)
	CreateSubscription(ctx context.Context, userID string, req *CreateSubscriptionRequest) (*CreateSubscriptionResponse, error)
	GetSubscriptionStatus(ctx context.Context, userID string) (*SubscriptionStatusResponse, error)
	CancelSubscription(ctx context.Context, userID string) error
	CheckSubscriptionValid(ctx context.Context, userID string, planType string) (bool, error)
}

// CreateSubscriptionRequest 创建订阅请求
type CreateSubscriptionRequest struct {
	PlanType   string `json:"plan_type" binding:"required,oneof=premium stealth"`
	PlanCycle  string `json:"plan_cycle" binding:"required,oneof=monthly yearly"`
	PayMethod  string `json:"pay_method" binding:"required,oneof=wechat alipay"`
}

// CreateSubscriptionResponse 创建订阅响应
type CreateSubscriptionResponse struct {
	OrderID        string                 `json:"order_id"`
	SubscriptionID string                 `json:"subscription_id"`
	PayParams      map[string]interface{} `json:"pay_params"`
}

// SubscriptionStatusResponse 订阅状态响应
type SubscriptionStatusResponse struct {
	HasSubscription bool      `json:"has_subscription"`
	PlanType        string    `json:"plan_type"`
	PlanCycle       string    `json:"plan_cycle"`
	Status          string    `json:"status"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	AutoRenew       bool      `json:"auto_renew"`
	DaysRemaining   int       `json:"days_remaining"`
}

type subscriptionService struct {
	repo    repository.SubscriptionRepository
	planRepo repository.SubscriptionPlanRepository
	orderRepo repository.OrderRepository
}

// NewSubscriptionService 创建订阅服务
func NewSubscriptionService(repo repository.SubscriptionRepository, planRepo repository.SubscriptionPlanRepository, orderRepo repository.OrderRepository) SubscriptionService {
	return &subscriptionService{
		repo:      repo,
		planRepo:  planRepo,
		orderRepo: orderRepo,
	}
}

// GetPlans 获取订阅套餐列表
func (s *subscriptionService) GetPlans(ctx context.Context) ([]*model.SubscriptionPlan, error) {
	return s.planRepo.GetActivePlans(ctx)
}

// CreateSubscription 创建订阅
func (s *subscriptionService) CreateSubscription(ctx context.Context, userID string, req *CreateSubscriptionRequest) (*CreateSubscriptionResponse, error) {
	// 获取套餐信息
	plan, err := s.planRepo.GetByType(ctx, req.PlanType)
	if err != nil {
		return nil, err
	}

	// 计算价格
	var amount float64
	if req.PlanCycle == "monthly" {
		amount = plan.MonthlyPrice
	} else {
		amount = plan.YearlyPrice
	}

	// 创建订阅
	now := time.Now()
	var endDate time.Time
	if req.PlanCycle == "monthly" {
		endDate = now.AddDate(0, 1, 0)
	} else {
		endDate = now.AddDate(1, 0, 0)
	}

	subscription := &model.Subscription{
		ID:        utils.GenerateID(),
		UserID:    userID,
		PlanType:  req.PlanType,
		PlanCycle: req.PlanCycle,
		Status:    "pending",
		StartDate: now,
		EndDate:   endDate,
		AutoRenew: true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, subscription); err != nil {
		return nil, err
	}

	// 创建订单
	order := &model.Order{
		ID:             utils.GenerateOrderID(),
		UserID:         userID,
		SubscriptionID: subscription.ID,
		Amount:         amount,
		Currency:       "CNY",
		Status:         "pending",
		PayMethod:      req.PayMethod,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// 生成支付参数（模拟）
	payParams := map[string]interface{}{
		"appId":     "wx_app_id",
		"timeStamp": fmt.Sprintf("%d", now.Unix()),
		"nonceStr":  utils.GenerateID(),
		"package":   "prepay_id=xxx",
		"signType":  "RSA",
		"paySign":   "signature",
	}

	return &CreateSubscriptionResponse{
		OrderID:        order.ID,
		SubscriptionID: subscription.ID,
		PayParams:      payParams,
	}, nil
}

// GetSubscriptionStatus 获取订阅状态
func (s *subscriptionService) GetSubscriptionStatus(ctx context.Context, userID string) (*SubscriptionStatusResponse, error) {
	subscription, err := s.repo.GetActiveByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return &SubscriptionStatusResponse{
				HasSubscription: false,
			}, nil
		}
		return nil, err
	}

	daysRemaining := int(time.Until(subscription.EndDate).Hours() / 24)
	if daysRemaining < 0 {
		daysRemaining = 0
	}

	return &SubscriptionStatusResponse{
		HasSubscription: true,
		PlanType:        subscription.PlanType,
		PlanCycle:       subscription.PlanCycle,
		Status:          subscription.Status,
		StartDate:       subscription.StartDate,
		EndDate:         subscription.EndDate,
		AutoRenew:       subscription.AutoRenew,
		DaysRemaining:   daysRemaining,
	}, nil
}

// CancelSubscription 取消订阅
func (s *subscriptionService) CancelSubscription(ctx context.Context, userID string) error {
	subscription, err := s.repo.GetActiveByUserID(ctx, userID)
	if err != nil {
		return err
	}

	subscription.AutoRenew = false
	subscription.UpdatedAt = time.Now()
	return s.repo.Update(ctx, subscription)
}

// CheckSubscriptionValid 检查订阅是否有效
func (s *subscriptionService) CheckSubscriptionValid(ctx context.Context, userID string, planType string) (bool, error) {
	subscription, err := s.repo.GetActiveByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return false, nil
		}
		return false, err
	}

	// 检查订阅是否过期
	if time.Now().After(subscription.EndDate) {
		return false, nil
	}

	// 检查套餐类型
	if planType != "" && subscription.PlanType != planType {
		// 如果是高级版，包含防尴尬模式
		if subscription.PlanType == "premium" && planType == "stealth" {
			return true, nil
		}
		return false, nil
	}

	return true, nil
}
