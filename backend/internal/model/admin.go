package model

import (
	"time"
)

// AdminUser 管理员模型
type AdminUser struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	Username     string    `json:"username" gorm:"uniqueIndex;type:varchar(64)"`
	PasswordHash string    `json:"password_hash" gorm:"type:varchar(255)"`
	Email        string    `json:"email" gorm:"type:varchar(128)"`
	Phone        string    `json:"phone" gorm:"type:varchar(20)"`
	Role         string    `json:"role" gorm:"type:varchar(32)"` // super_admin/operator/compliance
	Status       int       `json:"status" gorm:"default:0"` // 0:正常 1:禁用
	LastLoginAt  time.Time `json:"last_login_at"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (AdminUser) TableName() string {
	return "admin_users"
}

// AdminRole 管理员角色模型
type AdminRole struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	Name        string    `json:"name" gorm:"type:varchar(64)"`
	Code        string    `json:"code" gorm:"uniqueIndex;type:varchar(64)"`
	Permissions string    `json:"permissions" gorm:"type:text"` // JSON数组
	Description string    `json:"description" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (AdminRole) TableName() string {
	return "admin_roles"
}

// AuditLog 审计日志模型
type AuditLog struct {
	ID         string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	AdminID    string    `json:"admin_id" gorm:"index;type:varchar(32)"`
	AdminName  string    `json:"admin_name" gorm:"type:varchar(64)"`
	Module     string    `json:"module" gorm:"type:varchar(64)"`
	Action     string    `json:"action" gorm:"type:varchar(64)"`
	TargetID   string    `json:"target_id" gorm:"type:varchar(32)"`
	TargetType string    `json:"target_type" gorm:"type:varchar(64)"`
	Detail     string    `json:"detail" gorm:"type:text"`
	IP         string    `json:"ip" gorm:"type:varchar(64)"`
	UserAgent  string    `json:"user_agent" gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

// GuidePage 引导页内容模型
type GuidePage struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	Title       string    `json:"title" gorm:"type:varchar(128)"`
	Content     string    `json:"content" gorm:"type:text"` // HTML富文本
	Image       string    `json:"image" gorm:"type:varchar(255)"`
	Version     int       `json:"version"`
	Status      string    `json:"status" gorm:"type:varchar(32);default:'draft'"` // draft/published/offline
	PublishedAt time.Time `json:"published_at"`
	CreatedBy   string    `json:"created_by" gorm:"type:varchar(32)"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (GuidePage) TableName() string {
	return "guide_pages"
}

// SocialApp 社交软件配置模型
type SocialApp struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	Name      string    `json:"name" gorm:"type:varchar(64)"`
	Code      string    `json:"code" gorm:"uniqueIndex;type:varchar(64)"`
	Icon      string    `json:"icon" gorm:"type:varchar(255)"`
	SortOrder int       `json:"sort_order" gorm:"default:0"`
	Enabled   bool      `json:"enabled" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (SocialApp) TableName() string {
	return "social_apps"
}
