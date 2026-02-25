package service

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// PartnerService 伴侣服务接口
type PartnerService interface {
	CreatePartner(ctx context.Context, userID string, req *CreatePartnerRequest) (*model.Partner, error)
	GetPartners(ctx context.Context, userID string) ([]*model.Partner, error)
	GetPartnerByID(ctx context.Context, userID, partnerID string) (*model.Partner, error)
	UpdatePartner(ctx context.Context, userID string, partnerID string, req *UpdatePartnerRequest) error
	DeletePartner(ctx context.Context, userID, partnerID string) error
	CheckPartnerHasRecords(ctx context.Context, partnerID string) (bool, error)
}

// CreatePartnerRequest 创建伴侣请求
type CreatePartnerRequest struct {
	Name     string `json:"name" binding:"required,max=64"`
	Gender   string `json:"gender" binding:"required,oneof=male female"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	WechatID string `json:"wechat_id"`
	WeiboID  string `json:"weibo_id"`
}

// UpdatePartnerRequest 更新伴侣请求
type UpdatePartnerRequest struct {
	Name     string `json:"name" binding:"max=64"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	WechatID string `json:"wechat_id"`
	WeiboID  string `json:"weibo_id"`
}

type partnerService struct {
	repo repository.PartnerRepository
}

// NewPartnerService 创建伴侣服务
func NewPartnerService(repo repository.PartnerRepository) PartnerService {
	return &partnerService{repo: repo}
}

// CreatePartner 创建伴侣
func (s *partnerService) CreatePartner(ctx context.Context, userID string, req *CreatePartnerRequest) (*model.Partner, error) {
	partner := &model.Partner{
		ID:        utils.GeneratePartnerID(),
		UserID:    userID,
		Name:      req.Name,
		Gender:    req.Gender,
		Avatar:    req.Avatar,
		Phone:     req.Phone,
		WechatID:  req.WechatID,
		WeiboID:   req.WeiboID,
		Status:    0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, partner); err != nil {
		return nil, err
	}

	return partner, nil
}

// GetPartners 获取伴侣列表
func (s *partnerService) GetPartners(ctx context.Context, userID string) ([]*model.Partner, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// GetPartnerByID 根据ID获取伴侣
func (s *partnerService) GetPartnerByID(ctx context.Context, userID, partnerID string) (*model.Partner, error) {
	partner, err := s.repo.GetByID(ctx, partnerID)
	if err != nil {
		return nil, err
	}
	if partner.UserID != userID {
		return nil, errors.New("partner not found")
	}
	return partner, nil
}

// UpdatePartner 更新伴侣
func (s *partnerService) UpdatePartner(ctx context.Context, userID string, partnerID string, req *UpdatePartnerRequest) error {
	partner, err := s.GetPartnerByID(ctx, userID, partnerID)
	if err != nil {
		return err
	}

	// 更新字段
	if req.Name != "" {
		partner.Name = req.Name
	}
	if req.Avatar != "" {
		partner.Avatar = req.Avatar
	}
	if req.Phone != "" {
		partner.Phone = req.Phone
	}
	if req.WechatID != "" {
		partner.WechatID = req.WechatID
	}
	if req.WeiboID != "" {
		partner.WeiboID = req.WeiboID
	}

	partner.UpdatedAt = time.Now()
	return s.repo.Update(ctx, partner)
}

// DeletePartner 删除伴侣
func (s *partnerService) DeletePartner(ctx context.Context, userID, partnerID string) error {
	// 检查伴侣是否存在
	_, err := s.GetPartnerByID(ctx, userID, partnerID)
	if err != nil {
		return err
	}

	// 检查伴侣是否有关联记录
	hasRecords, err := s.CheckPartnerHasRecords(ctx, partnerID)
	if err != nil {
		return err
	}
	if hasRecords {
		return errors.New("cannot delete partner with associated records")
	}

	return s.repo.Delete(ctx, partnerID)
}

// CheckPartnerHasRecords 检查伴侣是否有关联记录
func (s *partnerService) CheckPartnerHasRecords(ctx context.Context, partnerID string) (bool, error) {
	return s.repo.HasRecords(ctx, partnerID)
}
