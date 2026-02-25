package handler

import (
	"net/http"
	"time"

	"didlove-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// RecordHandler 记录处理器
type RecordHandler struct {
	service service.RecordService
}

// NewRecordHandler 创建记录处理器
func NewRecordHandler(s service.RecordService) *RecordHandler {
	return &RecordHandler{service: s}
}

// CreateSexRecord 创建性爱记录
func (h *RecordHandler) CreateSexRecord(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	var req service.CreateSexRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"errors":  err.Error(),
		})
		return
	}

	record, err := h.service.CreateSexRecord(c.Request.Context(), userID.(string), &req)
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
		"data":    record,
	})
}

// CreateMasturbationRecord 创建自慰记录
func (h *RecordHandler) CreateMasturbationRecord(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	var req service.CreateMasturbationRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"errors":  err.Error(),
		})
		return
	}

	record, err := h.service.CreateMasturbationRecord(c.Request.Context(), userID.(string), &req)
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
		"data":    record,
	})
}

// GetRecords 获取记录列表
func (h *RecordHandler) GetRecords(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	// 获取日期范围参数
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// 默认查询最近30天
	startDate := time.Now().AddDate(0, 0, -30)
	endDate := time.Now()

	if startDateStr != "" {
		if d, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = d
		}
	}
	if endDateStr != "" {
		if d, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = d.Add(24 * time.Hour) // 包含当天
		}
	}

	// 获取性爱记录
	sexRecords, err := h.service.GetSexRecords(c.Request.Context(), userID.(string), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	// 获取自慰记录
	masturbationRecords, err := h.service.GetMasturbationRecords(c.Request.Context(), userID.(string), startDate, endDate)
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
		"data": gin.H{
			"sex_records":         sexRecords,
			"masturbation_records": masturbationRecords,
		},
	})
}

// GetStatistics 获取统计数据
func (h *RecordHandler) GetStatistics(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	// 获取日期范围参数
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// 默认查询最近30天
	startDate := time.Now().AddDate(0, 0, -30)
	endDate := time.Now()

	if startDateStr != "" {
		if d, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = d
		}
	}
	if endDateStr != "" {
		if d, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = d.Add(24 * time.Hour)
		}
	}

	stats, err := h.service.GetStatistics(c.Request.Context(), userID.(string), startDate, endDate)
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
		"data":    stats,
	})
}
