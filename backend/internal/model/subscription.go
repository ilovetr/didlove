package model

import (
	"time"
)

// Subscription 订阅模型
type Subscription struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID      string    `json:"user_id" gorm:"index;type:varchar(32)"`
	PlanType    string    `json:"plan_type" gorm:"type:varchar(32)"` // premium/anti-embarrassment
	PlanCycle   string    `json:"plan_cycle" gorm:"type:varchar(32)"` // monthly/yearly
	Status      string    `json:"status" gorm:"type:varchar(32)"` // active/expired/cancelled
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	AutoRenew   bool      `json:"auto_renew" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

// SubscriptionPlan 订阅套餐模型
type SubscriptionPlan struct {
	ID           string  `json:"id" gorm:"primaryKey;type:varchar(32)"`
	Name         string  `json:"name" gorm:"type:varchar(64)"`
	Type         string  `json:"type" gorm:"type:varchar(32)"`
	MonthlyPrice float64 `json:"monthly_price"`
	YearlyPrice  float64 `json:"yearly_price"`
	Features     string  `json:"features" gorm:"type:text"` // JSON数组
	IsActive     bool    `json:"is_active" gorm:"default:true"`
}

func (SubscriptionPlan) TableName() string {
	return "subscription_plans"
}

// Order 订单模型
type Order struct {
	ID             string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID         string    `json:"user_id" gorm:"index;type:varchar(32)"`
	SubscriptionID string    `json:"subscription_id" gorm:"type:varchar(32)"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency" gorm:"type:varchar(10);default:'CNY'"`
	Status         string    `json:"status" gorm:"type:varchar(32)"` // pending/paid/failed/refunded
	PayMethod      string    `json:"pay_method" gorm:"type:varchar(32)"`
	PayTime        time.Time `json:"pay_time"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Order) TableName() string {
	return "orders"
}
