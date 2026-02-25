package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	WechatOpenID string    `json:"wechat_open_id" gorm:"uniqueIndex;type:varchar(64)"`
	Nickname     string    `json:"nickname" gorm:"type:varchar(64)"`
	Gender       string    `json:"gender" gorm:"type:varchar(10)"` // male/female
	Birthday     time.Time `json:"birthday"`
	Phone        string    `json:"phone" gorm:"type:varchar(20)"`
	WechatID     string    `json:"wechat_id" gorm:"type:varchar(64)"`
	WeiboID      string    `json:"weibo_id" gorm:"type:varchar(64)"`
	Status       int       `json:"status" gorm:"default:0"` // 0:正常 1:禁用
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// AppLock 应用锁模型
type AppLock struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID       string    `json:"user_id" gorm:"uniqueIndex;type:varchar(32)"`
	PasswordHash string    `json:"password_hash" gorm:"type:varchar(255)"`
	Enabled      bool      `json:"enabled" gorm:"default:false"`
	FailCount    int       `json:"fail_count" gorm:"default:0"`
	LockUntil    time.Time `json:"lock_until"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (AppLock) TableName() string {
	return "app_locks"
}
