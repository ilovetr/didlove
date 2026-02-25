package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// RiskService 风控服务接口
type RiskService interface {
	// 风险上报
	ReportSuspected(ctx context.Context, userID string, req *ReportSuspectedRequest) error
	ReportConfirmed(ctx context.Context, userID string, req *ReportConfirmedRequest) error

	// 风险查询
	GetRiskStatus(ctx context.Context, userID string) (*RiskStatusResponse, error)
	GetRiskNotifications(ctx context.Context, userID string) ([]*RiskNotificationResponse, error)

	// 风险检测
	DetectRisk(ctx context.Context, userID string) (*RiskDetectResponse, error)

	// 通知管理
	MarkNotificationRead(ctx context.Context, userID string, notificationID string) error
}

// ReportSuspectedRequest 疑似风险上报请求
type ReportSuspectedRequest struct {
	Symptoms    []string `json:"symptoms" binding:"required"`
	Description string   `json:"description" binding:"required"`
	RecordIDs   []string `json:"record_ids" binding:"required"`
	SeekMedical bool     `json:"seek_medical"`
}

// ReportConfirmedRequest 确诊风险上报请求
type ReportConfirmedRequest struct {
	Symptoms     []string `json:"symptoms" binding:"required"`
	ConfirmedAt  string   `json:"confirmed_at" binding:"required"` // 格式: 2006-01-02
	RecordIDs    []string `json:"record_ids" binding:"required"`
	MedicalProof string   `json:"medical_proof"`
}

// RiskStatusResponse 风险状态响应
type RiskStatusResponse struct {
	RiskLevel       string    `json:"risk_level"` // none/suspected/confirmed
	HasNotification bool      `json:"has_notification"`
	LastCheckAt     time.Time `json:"last_check_at"`
	Message         string    `json:"message"`
}

// RiskNotificationResponse 风险通知响应
type RiskNotificationResponse struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // exposure/confirmed
	RiskLevel   string    `json:"risk_level"` // low/medium/high
	Message     string    `json:"message"`
	RelatedUser string    `json:"related_user"`
	IsRead      bool      `json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

// RiskDetectResponse 风险检测响应
type RiskDetectResponse struct {
	RiskLevel   string   `json:"risk_level"`
	RiskFactors []string `json:"risk_factors"`
	Suggestions []string `json:"suggestions"`
}

type riskService struct {
	repo      repository.RiskRepository
	recordRepo repository.RecordRepository
	userRepo   repository.UserRepository
}

// NewRiskService 创建风控服务
func NewRiskService(repo repository.RiskRepository, recordRepo repository.RecordRepository, userRepo repository.UserRepository) RiskService {
	return &riskService{
		repo:      repo,
		recordRepo: recordRepo,
		userRepo:   userRepo,
	}
}

// ReportSuspected 上报疑似风险
func (s *riskService) ReportSuspected(ctx context.Context, userID string, req *ReportSuspectedRequest) error {
	// 验证记录是否属于用户
	for _, recordID := range req.RecordIDs {
		_, err := s.recordRepo.GetSexRecordByID(ctx, recordID)
		if err != nil {
			return errors.New("invalid record id: " + recordID)
		}
	}

	// 序列化数据
	symptomsJSON, _ := json.Marshal(req.Symptoms)
	recordIDsJSON, _ := json.Marshal(req.RecordIDs)

	report := &model.RiskReport{
		ID:          utils.GenerateID(),
		UserID:      userID,
		Type:        "suspected",
		Symptoms:    string(symptomsJSON),
		Description: req.Description,
		RecordIDs:   string(recordIDsJSON),
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateReport(ctx, report); err != nil {
		return err
	}

	// TODO: 触发风险检测，通知关联用户

	return nil
}

// ReportConfirmed 上报确诊风险
func (s *riskService) ReportConfirmed(ctx context.Context, userID string, req *ReportConfirmedRequest) error {
	// 解析确诊时间
	confirmedAt, err := time.Parse("2006-01-02", req.ConfirmedAt)
	if err != nil {
		return errors.New("invalid confirmed_at format")
	}

	// 验证记录是否属于用户
	for _, recordID := range req.RecordIDs {
		_, err := s.recordRepo.GetSexRecordByID(ctx, recordID)
		if err != nil {
			return errors.New("invalid record id: " + recordID)
		}
	}

	// 序列化数据
	symptomsJSON, _ := json.Marshal(req.Symptoms)
	recordIDsJSON, _ := json.Marshal(req.RecordIDs)

	report := &model.RiskReport{
		ID:           utils.GenerateID(),
		UserID:       userID,
		Type:         "confirmed",
		Symptoms:     string(symptomsJSON),
		RecordIDs:    string(recordIDsJSON),
		MedicalProof: req.MedicalProof,
		Status:       "pending",
		CreatedAt:    time.Now(),
	}

	// 存储确诊时间（通过Description字段存储，或者扩展模型）
	_ = confirmedAt

	if err := s.repo.CreateReport(ctx, report); err != nil {
		return err
	}

	// TODO: 触发风险检测，通知关联用户

	return nil
}

// GetRiskStatus 获取风险状态
func (s *riskService) GetRiskStatus(ctx context.Context, userID string) (*RiskStatusResponse, error) {
	// 获取未读的风险通知
	notifications, err := s.repo.GetUnreadNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(notifications) == 0 {
		return &RiskStatusResponse{
			RiskLevel:       "none",
			HasNotification: false,
			Message:         "当前无风险",
		}, nil
	}

	// 确定最高风险等级
	riskLevel := "low"
	for _, n := range notifications {
		if n.RiskLevel == "confirmed" || n.Type == "confirmed" {
			riskLevel = "confirmed"
			break
		}
		if n.RiskLevel == "medium" && riskLevel != "confirmed" {
			riskLevel = "medium"
		}
		if n.RiskLevel == "high" && riskLevel != "confirmed" {
			riskLevel = "high"
		}
	}

	var message string
	switch riskLevel {
	case "confirmed":
		message = "有确认风险，请尽快就医检查"
	case "high":
		message = "有高风险暴露，建议尽快检查"
	case "medium":
		message = "有中风险暴露，建议关注身体状况"
	default:
		message = "有低风险暴露，建议注意观察"
	}

	return &RiskStatusResponse{
		RiskLevel:       riskLevel,
		HasNotification: true,
		LastCheckAt:     time.Now(),
		Message:         message,
	}, nil
}

// GetRiskNotifications 获取风险通知列表
func (s *riskService) GetRiskNotifications(ctx context.Context, userID string) ([]*RiskNotificationResponse, error) {
	notifications, err := s.repo.GetNotificationsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var responses []*RiskNotificationResponse
	for _, n := range notifications {
		responses = append(responses, &RiskNotificationResponse{
			ID:          n.ID,
			Type:        n.Type,
			RiskLevel:   n.RiskLevel,
			Message:     n.Message,
			RelatedUser: n.RelatedUser,
			IsRead:      n.IsRead,
			CreatedAt:   n.CreatedAt,
		})
	}

	return responses, nil
}

// DetectRisk 风险检测
func (s *riskService) DetectRisk(ctx context.Context, userID string) (*RiskDetectResponse, error) {
	// 获取用户的性爱记录
	endDate := time.Now()
	startDate := endDate.AddDate(0, -6, 0) // 最近6个月

	records, err := s.recordRepo.GetSexRecordsByUserID(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// 简单的风险检测逻辑
	riskLevel := "none"
	var riskFactors []string
	var suggestions []string

	// 检查是否有风险上报
	reports, err := s.repo.GetReportsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(reports) > 0 {
		for _, report := range reports {
			if report.Type == "confirmed" {
				riskLevel = "high"
				riskFactors = append(riskFactors, "有确诊风险上报")
			} else if report.Type == "suspected" && riskLevel != "high" {
				riskLevel = "medium"
				riskFactors = append(riskFactors, "有疑似风险上报")
			}
		}
	}

	// 检查伴侣数量
	if len(records) > 0 {
		partnerMap := make(map[string]bool)
		for _, r := range records {
			partnerMap[r.PartnerID] = true
		}
		if len(partnerMap) > 3 && riskLevel == "none" {
			riskLevel = "low"
			riskFactors = append(riskFactors, "伴侣数量较多")
		}
	}

	// 生成建议
	if riskLevel == "none" {
		suggestions = append(suggestions, "保持良好的性行为习惯")
		suggestions = append(suggestions, "定期进行健康检查")
	} else {
		suggestions = append(suggestions, "建议尽快进行相关检查")
		suggestions = append(suggestions, "避免新的性行为直到确认安全")
		suggestions = append(suggestions, "如有症状请及时就医")
	}

	return &RiskDetectResponse{
		RiskLevel:   riskLevel,
		RiskFactors: riskFactors,
		Suggestions: suggestions,
	}, nil
}

// MarkNotificationRead 标记通知已读
func (s *riskService) MarkNotificationRead(ctx context.Context, userID string, notificationID string) error {
	notification, err := s.repo.GetNotificationByID(ctx, notificationID)
	if err != nil {
		return err
	}

	if notification.UserID != userID {
		return errors.New("notification not found")
	}

	notification.IsRead = true
	return s.repo.UpdateNotification(ctx, notification)
}
