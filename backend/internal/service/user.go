package service

import (
	"context"
	"errors"
	"time"

	"didlove-backend/internal/model"
	"didlove-backend/internal/repository"
	"didlove-backend/pkg/utils"
)

// UserService 用户服务接口
type UserService interface {
	Register(ctx context.Context, req *RegisterRequest) (*model.User, error)
	WechatLogin(ctx context.Context, req *WechatLoginRequest) (*LoginResponse, error)
	GetUserByID(ctx context.Context, userID string) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) error
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Gender   string `json:"gender" binding:"required,oneof=male female"`
	Birthday string `json:"birthday" binding:"required"`
}

// WechatLoginRequest 微信登录请求
type WechatLoginRequest struct {
	Code   string `json:"code" binding:"required"`
	Gender string `json:"gender" binding:"required,oneof=male female"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User         *model.User `json:"user"`
	Token        string      `json:"token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int         `json:"expires_in"`
	IsNew        bool        `json:"is_new"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	Birthday string `json:"birthday"`
	Phone    string `json:"phone"`
	WechatID string `json:"wechat_id"`
	WeiboID  string `json:"weibo_id"`
}

type userService struct {
	repo      repository.UserRepository
	authSvc   AuthService
	wechatSvc WechatService
}

// NewUserService 创建用户服务
func NewUserService(repo repository.UserRepository, authSvc AuthService, wechatSvc WechatService) UserService {
	return &userService{
		repo:      repo,
		authSvc:   authSvc,
		wechatSvc: wechatSvc,
	}
}

// Register 用户注册
func (s *userService) Register(ctx context.Context, req *RegisterRequest) (*model.User, error) {
	// 解析生日
	birthday, err := time.Parse("2006-01-02", req.Birthday)
	if err != nil {
		return nil, errors.New("invalid birthday format")
	}

	// 生成用户ID
	userID := utils.GenerateID()

	user := &model.User{
		ID:        userID,
		Gender:    req.Gender,
		Birthday:  birthday,
		Status:    0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// WechatLogin 微信登录
func (s *userService) WechatLogin(ctx context.Context, req *WechatLoginRequest) (*LoginResponse, error) {
	// 调用微信接口获取openid
	wechatResp, err := s.wechatSvc.Code2Session(ctx, req.Code)
	if err != nil {
		return nil, err
	}

	// 查询用户是否存在
	user, err := s.repo.GetByWechatOpenID(ctx, wechatResp.OpenID)
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, err
	}

	isNew := false
	if user == nil {
		// 新用户，创建账号
		isNew = true
		birthday, _ := time.Parse("2006-01-02", "1990-01-01")
		
		user = &model.User{
			ID:           utils.GenerateID(),
			WechatOpenID: wechatResp.OpenID,
			Gender:       req.Gender,
			Birthday:     birthday,
			Status:       0,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := s.repo.Create(ctx, user); err != nil {
			return nil, err
		}
	}

	// 生成JWT token
	token, refreshToken, expiresIn, err := s.authSvc.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		IsNew:        isNew,
	}, nil
}

// GetUserByID 根据ID获取用户
func (s *userService) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	return s.repo.GetByID(ctx, userID)
}

// UpdateUser 更新用户信息
func (s *userService) UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) error {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Birthday != "" {
		birthday, err := time.Parse("2006-01-02", req.Birthday)
		if err != nil {
			return errors.New("invalid birthday format")
		}
		user.Birthday = birthday
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.WechatID != "" {
		user.WechatID = req.WechatID
	}
	if req.WeiboID != "" {
		user.WeiboID = req.WeiboID
	}

	user.UpdatedAt = time.Now()
	return s.repo.Update(ctx, user)
}

// WechatService 微信服务接口
type WechatService interface {
	Code2Session(ctx context.Context, code string) (*WechatSessionResponse, error)
}

// WechatSessionResponse 微信session响应
type WechatSessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
}
