package model

import (
	"time"
)

// RiskReport 风险报告模型
type RiskReport struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID       string    `json:"user_id" gorm:"index;type:varchar(32)"`
	Type         string    `json:"type" gorm:"type:varchar(32)"` // suspected/confirmed
	Symptoms     string    `json:"symptoms" gorm:"type:text"` // JSON数组
	Description  string    `json:"description" gorm:"type:text"`
	RecordIDs    string    `json:"record_ids" gorm:"type:text"` // JSON数组
	MedicalProof string    `json:"medical_proof" gorm:"type:varchar(255)"`
	Status       string    `json:"status" gorm:"type:varchar(32);default:'pending'"` // pending/processed
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (RiskReport) TableName() string {
	return "risk_reports"
}

// RiskNotification 风险通知模型
type RiskNotification struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(32)"`
	UserID      string    `json:"user_id" gorm:"index;type:varchar(32)"`
	Type        string    `json:"type" gorm:"type:varchar(32)"` // exposure/confirmed
	RiskLevel   string    `json:"risk_level" gorm:"type:varchar(32)"` // low/medium/high
	Message     string    `json:"message" gorm:"type:text"`
	RelatedUser string    `json:"related_user" gorm:"type:varchar(32)"`
	IsRead      bool      `json:"is_read" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (RiskNotification) TableName() string {
	return "risk_notifications"
}
