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

// RecordService 记录服务接口
type RecordService interface {
	// 性爱记录
	CreateSexRecord(ctx context.Context, userID string, req *CreateSexRecordRequest) (*model.SexRecord, error)
	GetSexRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.SexRecord, error)
	GetSexRecordByID(ctx context.Context, userID, recordID string) (*model.SexRecord, error)
	UpdateSexRecord(ctx context.Context, userID string, recordID string, req *UpdateSexRecordRequest) error
	DeleteSexRecord(ctx context.Context, userID, recordID string) error

	// 自慰记录
	CreateMasturbationRecord(ctx context.Context, userID string, req *CreateMasturbationRecordRequest) (*model.MasturbationRecord, error)
	GetMasturbationRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.MasturbationRecord, error)
	GetMasturbationRecordByID(ctx context.Context, userID, recordID string) (*model.MasturbationRecord, error)
	UpdateMasturbationRecord(ctx context.Context, userID string, recordID string, req *UpdateMasturbationRecordRequest) error
	DeleteMasturbationRecord(ctx context.Context, userID, recordID string) error

	// 统计
	GetStatistics(ctx context.Context, userID string, startDate, endDate time.Time) (*StatisticsResponse, error)
}

// CreateSexRecordRequest 创建性爱记录请求
type CreateSexRecordRequest struct {
	PartnerID      string   `json:"partner_id" binding:"required"`
	RecordTime     string   `json:"record_time" binding:"required"` // 格式: 2006-01-02 15:04
	Duration       int      `json:"duration" binding:"required,min=1,max=720"` // 分钟，最大12小时
	Protection     string   `json:"protection"` // 保护措施
	Ejaculation    int      `json:"ejaculation"` // 射精次数
	EjaculationPos []string `json:"ejaculation_position"` // 射精位置
	QualityScore   int      `json:"quality_score" binding:"min=0,max=5"` // 质量评分
	Location       []string `json:"location"` // 地点
	Positions      []string `json:"positions"` // 姿势
	Initiator      []string `json:"initiator"` // 发起者
	Toys           []string `json:"toys"` // 情趣道具
	Photos         []string `json:"photos"` // 照片
}

// UpdateSexRecordRequest 更新性爱记录请求
type UpdateSexRecordRequest struct {
	PartnerID      string   `json:"partner_id"`
	RecordTime     string   `json:"record_time"`
	Duration       int      `json:"duration" binding:"min=0,max=720"`
	Protection     string   `json:"protection"`
	Ejaculation    int      `json:"ejaculation"`
	EjaculationPos []string `json:"ejaculation_position"`
	QualityScore   int      `json:"quality_score" binding:"min=0,max=5"`
	Location       []string `json:"location"`
	Positions      []string `json:"positions"`
	Initiator      []string `json:"initiator"`
	Toys           []string `json:"toys"`
	Photos         []string `json:"photos"`
}

// CreateMasturbationRecordRequest 创建自慰记录请求
type CreateMasturbationRecordRequest struct {
	RecordTime  string   `json:"record_time" binding:"required"`
	Duration    int      `json:"duration" binding:"required,min=1,max=720"`
	Methods     []string `json:"methods"` // 自慰方式
	Ejaculation int      `json:"ejaculation"`
	Aids        []string `json:"aids"` // 辅助工具
	Photos      []string `json:"photos"`
}

// UpdateMasturbationRecordRequest 更新自慰记录请求
type UpdateMasturbationRecordRequest struct {
	RecordTime  string   `json:"record_time"`
	Duration    int      `json:"duration" binding:"min=0,max=720"`
	Methods     []string `json:"methods"`
	Ejaculation int      `json:"ejaculation"`
	Aids        []string `json:"aids"`
	Photos      []string `json:"photos"`
}

// StatisticsResponse 统计响应
type StatisticsResponse struct {
	SexCount              int     `json:"sex_count"`
	MasturbationCount     int     `json:"masturbation_count"`
	TotalDuration         int     `json:"total_duration"`
	AvgSexDuration        float64 `json:"avg_sex_duration"`
	AvgMasturbationDuration float64 `json:"avg_masturbation_duration"`
	AvgQualityScore       float64 `json:"avg_quality_score"`
}

type recordService struct {
	repo repository.RecordRepository
}

// NewRecordService 创建记录服务
func NewRecordService(repo repository.RecordRepository) RecordService {
	return &recordService{repo: repo}
}

// CreateSexRecord 创建性爱记录
func (s *recordService) CreateSexRecord(ctx context.Context, userID string, req *CreateSexRecordRequest) (*model.SexRecord, error) {
	// 解析时间
	recordTime, err := time.Parse("2006-01-02 15:04", req.RecordTime)
	if err != nil {
		return nil, errors.New("invalid record time format")
	}

	// 序列化JSON数组
	ejaculationPosJSON, _ := json.Marshal(req.EjaculationPos)
	locationJSON, _ := json.Marshal(req.Location)
	positionsJSON, _ := json.Marshal(req.Positions)
	initiatorJSON, _ := json.Marshal(req.Initiator)
	toysJSON, _ := json.Marshal(req.Toys)
	photosJSON, _ := json.Marshal(req.Photos)

	record := &model.SexRecord{
		ID:             utils.GenerateRecordID(),
		UserID:         userID,
		PartnerID:      req.PartnerID,
		RecordTime:     recordTime,
		Duration:       req.Duration,
		Protection:     req.Protection,
		Ejaculation:    req.Ejaculation,
		EjaculationPos: string(ejaculationPosJSON),
		QualityScore:   req.QualityScore,
		Location:       string(locationJSON),
		Positions:      string(positionsJSON),
		Initiator:      string(initiatorJSON),
		Toys:           string(toysJSON),
		Photos:         string(photosJSON),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.repo.CreateSexRecord(ctx, record); err != nil {
		return nil, err
	}

	return record, nil
}

// GetSexRecords 获取性爱记录列表
func (s *recordService) GetSexRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.SexRecord, error) {
	return s.repo.GetSexRecordsByUserID(ctx, userID, startDate, endDate)
}

// GetSexRecordByID 根据ID获取性爱记录
func (s *recordService) GetSexRecordByID(ctx context.Context, userID, recordID string) (*model.SexRecord, error) {
	record, err := s.repo.GetSexRecordByID(ctx, recordID)
	if err != nil {
		return nil, err
	}
	if record.UserID != userID {
		return nil, errors.New("record not found")
	}
	return record, nil
}

// UpdateSexRecord 更新性爱记录
func (s *recordService) UpdateSexRecord(ctx context.Context, userID string, recordID string, req *UpdateSexRecordRequest) error {
	record, err := s.GetSexRecordByID(ctx, userID, recordID)
	if err != nil {
		return err
	}

	// 更新字段
	if req.PartnerID != "" {
		record.PartnerID = req.PartnerID
	}
	if req.RecordTime != "" {
		recordTime, err := time.Parse("2006-01-02 15:04", req.RecordTime)
		if err != nil {
			return errors.New("invalid record time format")
		}
		record.RecordTime = recordTime
	}
	if req.Duration > 0 {
		record.Duration = req.Duration
	}
	if req.Protection != "" {
		record.Protection = req.Protection
	}
	if req.Ejaculation >= 0 {
		record.Ejaculation = req.Ejaculation
	}
	if len(req.EjaculationPos) > 0 {
		ejaculationPosJSON, _ := json.Marshal(req.EjaculationPos)
		record.EjaculationPos = string(ejaculationPosJSON)
	}
	if req.QualityScore > 0 {
		record.QualityScore = req.QualityScore
	}
	if len(req.Location) > 0 {
		locationJSON, _ := json.Marshal(req.Location)
		record.Location = string(locationJSON)
	}
	if len(req.Positions) > 0 {
		positionsJSON, _ := json.Marshal(req.Positions)
		record.Positions = string(positionsJSON)
	}
	if len(req.Initiator) > 0 {
		initiatorJSON, _ := json.Marshal(req.Initiator)
		record.Initiator = string(initiatorJSON)
	}
	if len(req.Toys) > 0 {
		toysJSON, _ := json.Marshal(req.Toys)
		record.Toys = string(toysJSON)
	}
	if len(req.Photos) > 0 {
		photosJSON, _ := json.Marshal(req.Photos)
		record.Photos = string(photosJSON)
	}

	record.UpdatedAt = time.Now()
	return s.repo.UpdateSexRecord(ctx, record)
}

// DeleteSexRecord 删除性爱记录
func (s *recordService) DeleteSexRecord(ctx context.Context, userID, recordID string) error {
	_, err := s.GetSexRecordByID(ctx, userID, recordID)
	if err != nil {
		return err
	}
	return s.repo.DeleteSexRecord(ctx, recordID)
}

// CreateMasturbationRecord 创建自慰记录
func (s *recordService) CreateMasturbationRecord(ctx context.Context, userID string, req *CreateMasturbationRecordRequest) (*model.MasturbationRecord, error) {
	// 解析时间
	recordTime, err := time.Parse("2006-01-02 15:04", req.RecordTime)
	if err != nil {
		return nil, errors.New("invalid record time format")
	}

	// 序列化JSON数组
	methodsJSON, _ := json.Marshal(req.Methods)
	aidsJSON, _ := json.Marshal(req.Aids)
	photosJSON, _ := json.Marshal(req.Photos)

	record := &model.MasturbationRecord{
		ID:          utils.GenerateRecordID(),
		UserID:      userID,
		RecordTime:  recordTime,
		Duration:    req.Duration,
		Methods:     string(methodsJSON),
		Ejaculation: req.Ejaculation,
		Aids:        string(aidsJSON),
		Photos:      string(photosJSON),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateMasturbationRecord(ctx, record); err != nil {
		return nil, err
	}

	return record, nil
}

// GetMasturbationRecords 获取自慰记录列表
func (s *recordService) GetMasturbationRecords(ctx context.Context, userID string, startDate, endDate time.Time) ([]*model.MasturbationRecord, error) {
	return s.repo.GetMasturbationRecordsByUserID(ctx, userID, startDate, endDate)
}

// GetMasturbationRecordByID 根据ID获取自慰记录
func (s *recordService) GetMasturbationRecordByID(ctx context.Context, userID, recordID string) (*model.MasturbationRecord, error) {
	record, err := s.repo.GetMasturbationRecordByID(ctx, recordID)
	if err != nil {
		return nil, err
	}
	if record.UserID != userID {
		return nil, errors.New("record not found")
	}
	return record, nil
}

// UpdateMasturbationRecord 更新自慰记录
func (s *recordService) UpdateMasturbationRecord(ctx context.Context, userID string, recordID string, req *UpdateMasturbationRecordRequest) error {
	record, err := s.GetMasturbationRecordByID(ctx, userID, recordID)
	if err != nil {
		return err
	}

	// 更新字段
	if req.RecordTime != "" {
		recordTime, err := time.Parse("2006-01-02 15:04", req.RecordTime)
		if err != nil {
			return errors.New("invalid record time format")
		}
		record.RecordTime = recordTime
	}
	if req.Duration > 0 {
		record.Duration = req.Duration
	}
	if len(req.Methods) > 0 {
		methodsJSON, _ := json.Marshal(req.Methods)
		record.Methods = string(methodsJSON)
	}
	if req.Ejaculation >= 0 {
		record.Ejaculation = req.Ejaculation
	}
	if len(req.Aids) > 0 {
		aidsJSON, _ := json.Marshal(req.Aids)
		record.Aids = string(aidsJSON)
	}
	if len(req.Photos) > 0 {
		photosJSON, _ := json.Marshal(req.Photos)
		record.Photos = string(photosJSON)
	}

	record.UpdatedAt = time.Now()
	return s.repo.UpdateMasturbationRecord(ctx, record)
}

// DeleteMasturbationRecord 删除自慰记录
func (s *recordService) DeleteMasturbationRecord(ctx context.Context, userID, recordID string) error {
	_, err := s.GetMasturbationRecordByID(ctx, userID, recordID)
	if err != nil {
		return err
	}
	return s.repo.DeleteMasturbationRecord(ctx, recordID)
}

// GetStatistics 获取统计数据
func (s *recordService) GetStatistics(ctx context.Context, userID string, startDate, endDate time.Time) (*StatisticsResponse, error) {
	// 获取性爱记录统计
	sexRecords, err := s.repo.GetSexRecordsByUserID(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// 获取自慰记录统计
	masturbationRecords, err := s.repo.GetMasturbationRecordsByUserID(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// 计算统计
	sexCount := len(sexRecords)
	masturbationCount := len(masturbationRecords)

	var totalDuration int
	var totalSexDuration int
	var totalQualityScore int

	for _, record := range sexRecords {
		totalDuration += record.Duration
		totalSexDuration += record.Duration
		totalQualityScore += record.QualityScore
	}

	var totalMasturbationDuration int
	for _, record := range masturbationRecords {
		totalDuration += record.Duration
		totalMasturbationDuration += record.Duration
	}

	var avgSexDuration float64
	if sexCount > 0 {
		avgSexDuration = float64(totalSexDuration) / float64(sexCount)
	}

	var avgMasturbationDuration float64
	if masturbationCount > 0 {
		avgMasturbationDuration = float64(totalMasturbationDuration) / float64(masturbationCount)
	}

	var avgQualityScore float64
	if sexCount > 0 {
		avgQualityScore = float64(totalQualityScore) / float64(sexCount)
	}

	return &StatisticsResponse{
		SexCount:                sexCount,
		MasturbationCount:       masturbationCount,
		TotalDuration:           totalDuration,
		AvgSexDuration:          avgSexDuration,
		AvgMasturbationDuration: avgMasturbationDuration,
		AvgQualityScore:         avgQualityScore,
	}, nil
}
