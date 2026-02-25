package handler

import (
	"net/http"

	"didlove-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// PartnerHandler 伴侣处理器
type PartnerHandler struct {
	service service.PartnerService
}

// NewPartnerHandler 创建伴侣处理器
func NewPartnerHandler(s service.PartnerService) *PartnerHandler {
	return &PartnerHandler{service: s}
}

// CreatePartner 创建伴侣
func (h *PartnerHandler) CreatePartner(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	var req service.CreatePartnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"errors":  err.Error(),
		})
		return
	}

	partner, err := h.service.CreatePartner(c.Request.Context(), userID.(string), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    partner,
	})
}

// GetPartners 获取伴侣列表
func (h *PartnerHandler) GetPartners(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	partners, err := h.service.GetPartners(c.Request.Context(), userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    partners,
	})
}

// GetPartner 获取单个伴侣
func (h *PartnerHandler) GetPartner(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	partnerID := c.Param("id")
	if partnerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "伴侣ID不能为空",
		})
		return
	}

	partner, err := h.service.GetPartnerByID(c.Request.Context(), userID.(string), partnerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    partner,
	})
}

// UpdatePartner 更新伴侣
func (h *PartnerHandler) UpdatePartner(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	partnerID := c.Param("id")
	if partnerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "伴侣ID不能为空",
		})
		return
	}

	var req service.UpdatePartnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"errors":  err.Error(),
		})
		return
	}

	if err := h.service.UpdatePartner(c.Request.Context(), userID.(string), partnerID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
	})
}

// DeletePartner 删除伴侣
func (h *PartnerHandler) DeletePartner(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	partnerID := c.Param("id")
	if partnerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "伴侣ID不能为空",
		})
		return
	}

	if err := h.service.DeletePartner(c.Request.Context(), userID.(string), partnerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
	})
}
