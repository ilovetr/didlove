package handler

import (
	"didlove-backend/internal/middleware"
	"didlove-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// Handlers 处理器集合
type Handlers struct {
	User    *UserHandler
	Record  *RecordHandler
	Partner *PartnerHandler
	Admin   *AdminHandler
	authSvc service.AuthService
}

// NewHandlers 创建处理器集合
func NewHandlers(services *service.Services) *Handlers {
	return &Handlers{
		User:    NewUserHandler(services.User),
		Record:  NewRecordHandler(services.Record),
		Partner: NewPartnerHandler(services.Partner),
		Admin:   NewAdminHandler(services.Admin),
		authSvc: services.Auth,
	}
}

// RegisterRoutes 注册路由
func (h *Handlers) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	// 健康检查
	api.GET("/health", h.HealthCheck)

	// 用户相关（公开接口）
	user := api.Group("/users")
	{
		user.POST("/register", h.User.Register)
		user.POST("/wechat-login", h.User.WechatLogin)
	}

	// 需要认证的接口
	auth := api.Group("")
	auth.Use(middleware.JWTAuth(h.authSvc))
	{
		// 用户相关
		auth.GET("/users/profile", h.User.GetProfile)
		auth.PUT("/users/profile", h.User.UpdateProfile)

		// 记录相关
		auth.POST("/records/sex", h.Record.CreateSexRecord)
		auth.POST("/records/masturbation", h.Record.CreateMasturbationRecord)
		auth.GET("/records", h.Record.GetRecords)
		auth.GET("/records/statistics", h.Record.GetStatistics)

		// 伴侣相关
		auth.POST("/partners", h.Partner.CreatePartner)
		auth.GET("/partners", h.Partner.GetPartners)
		auth.GET("/partners/:id", h.Partner.GetPartner)
		auth.PUT("/partners/:id", h.Partner.UpdatePartner)
		auth.DELETE("/partners/:id", h.Partner.DeletePartner)
	}

	// 管理端API
	admin := api.Group("/admin")
	{
		// 公开接口
		admin.POST("/login", h.Admin.Login)

		// 需要管理员认证
		adminAuth := admin.Group("")
		adminAuth.Use(middleware.JWTAuth(h.authSvc))
		{
			// 仪表盘
			adminAuth.GET("/dashboard", h.Admin.GetDashboard)

			// 用户管理
			adminAuth.GET("/users", h.Admin.GetUsers)
			adminAuth.GET("/users/:id", h.Admin.GetUserDetail)
			adminAuth.PUT("/users/:id/disable", h.Admin.DisableUser)

			// 管理员管理
			adminAuth.GET("/admins", h.Admin.GetAdmins)
			adminAuth.POST("/admins", h.Admin.CreateAdmin)
			adminAuth.PUT("/admins/:id", h.Admin.UpdateAdmin)
			adminAuth.DELETE("/admins/:id", h.Admin.DeleteAdmin)

			// 引导页管理
			adminAuth.GET("/guide-pages", h.Admin.GetGuidePages)
			adminAuth.POST("/guide-pages", h.Admin.CreateGuidePage)
			adminAuth.PUT("/guide-pages/:id", h.Admin.UpdateGuidePage)
			adminAuth.POST("/guide-pages/:id/publish", h.Admin.PublishGuidePage)

			// 社交软件管理
			adminAuth.GET("/social-apps", h.Admin.GetSocialApps)
			adminAuth.POST("/social-apps", h.Admin.CreateSocialApp)
			adminAuth.PUT("/social-apps/:id", h.Admin.UpdateSocialApp)
			adminAuth.DELETE("/social-apps/:id", h.Admin.DeleteSocialApp)

			// 风险报告管理
			adminAuth.GET("/risk-reports", h.Admin.GetRiskReports)
			adminAuth.PUT("/risk-reports/:id/process", h.Admin.ProcessRiskReport)
		}
	}
}

// HealthCheck 健康检查
func (h *Handlers) HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"status": "ok",
			"time":   "2026-02-01",
		},
	})
}
