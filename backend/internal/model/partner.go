package model

import (
	"time"
)

// Partner 伴侣模型
type Partner struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID    string    `json:"user_id" gorm:"index;type:varchar(32)"`
	Name      string    `json:"name" gorm:"type:varchar(64)"`
	Gender    string    `json:"gender" gorm:"type:varchar(10)"` // male/female
	Avatar    string    `json:"avatar" gorm:"type:varchar(255)"`
	Phone     string    `json:"phone" gorm:"type:varchar(20)"`
	WechatID  string    `json:"wechat_id" gorm:"type:varchar(64)"`
	WeiboID   string    `json:"weibo_id" gorm:"type:varchar(64)"`
	Status    int       `json:"status" gorm:"default:0"` // 0:正常 1:删除
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Partner) TableName() string {
	return "partners"
}
