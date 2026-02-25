package model

import (
	"time"
)

// SexRecord 性爱记录模型
type SexRecord struct {
	ID               string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID           string    `json:"user_id" gorm:"index;type:varchar(32)"`
	PartnerID        string    `json:"partner_id" gorm:"type:varchar(32)"`
	RecordTime       time.Time `json:"record_time"`
	Duration         int       `json:"duration"` // 分钟
	Protection       string    `json:"protection" gorm:"type:varchar(32)"` // 保护措施
	Ejaculation      int       `json:"ejaculation"` // 射精次数
	EjaculationPos   string    `json:"ejaculation_position" gorm:"type:text"` // JSON数组
	QualityScore     int       `json:"quality_score"` // 1-5星
	Location         string    `json:"location" gorm:"type:text"` // JSON数组
	Positions        string    `json:"positions" gorm:"type:text"` // JSON数组
	Initiator        string    `json:"initiator" gorm:"type:text"` // JSON数组
	Toys             string    `json:"toys" gorm:"type:text"` // JSON数组
	Photos           string    `json:"photos" gorm:"type:text"` // JSON数组
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (SexRecord) TableName() string {
	return "sex_records"
}

// MasturbationRecord 自慰记录模型
type MasturbationRecord struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID      string    `json:"user_id" gorm:"index;type:varchar(32)"`
	RecordTime  time.Time `json:"record_time"`
	Duration    int       `json:"duration"` // 分钟
	Methods     string    `json:"methods" gorm:"type:text"` // JSON数组
	Ejaculation int       `json:"ejaculation"`
	Aids        string    `json:"aids" gorm:"type:text"` // JSON数组
	Photos      string    `json:"photos" gorm:"type:text"` // JSON数组
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (MasturbationRecord) TableName() string {
	return "masturbation_records"
}
