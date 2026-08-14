package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/utils"
	"net/http"
	"strings"
)

func (h *Handler) CreateReport(c *gin.Context) {
	var req struct {
		TargetType string `json:"targetType"`
		TargetID   int64  `json:"targetId"`
		Reason     string `json:"reason"`
		Details    string `json:"details"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	req.TargetType = strings.TrimSpace(req.TargetType)
	req.Reason = strings.TrimSpace(req.Reason)
	req.Details = strings.TrimSpace(req.Details)
	if (req.TargetType != "post" && req.TargetType != "comment" && req.TargetType != "review" && req.TargetType != "user") || req.TargetID < 1 || len([]rune(req.Reason)) < 2 || len([]rune(req.Reason)) > 100 || len([]rune(req.Details)) > 500 {
		utils.Error(c, 422, "VALIDATION_ERROR", "举报内容不符合要求", nil)
		return
	}
	value, err := h.Service.Data().CreateReport(c.Request.Context(), model.Report{ReporterID: middleware.UserID(c), TargetType: req.TargetType, TargetID: req.TargetID, Reason: req.Reason, Details: req.Details})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, value)
}

func (h *Handler) AdminReports(c *gin.Context) {
	items, err := h.Service.Data().ListReports(c.Request.Context(), c.DefaultQuery("status", "pending"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, items)
}
func (h *Handler) AdminReviews(c *gin.Context) {
	items, err := h.Service.Data().ListPendingReviews(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, items)
}
func (h *Handler) AdminNominations(c *gin.Context) {
	items, err := h.Service.Data().ListPendingNominations(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, items)
}
func (h *Handler) AdminActions(c *gin.Context) {
	items, err := h.Service.Data().ListModerationActions(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, items)
}

func (h *Handler) ModerateReview(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if err := h.Service.Data().ModerateReview(c.Request.Context(), middleware.UserID(c), id, req.Status, h.Config.CurrentSemester, req.Reason); err != nil {
		writeServiceError(c, err)
		return
	}
	h.clearRankingCache(c)
	c.Status(204)
}
func (h *Handler) ModerateNomination(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Status         string `json:"status"`
		MergedObjectID *int64 `json:"mergedObjectId"`
		Reason         string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if err := h.Service.Data().ModerateNomination(c.Request.Context(), middleware.UserID(c), id, req.Status, req.MergedObjectID, req.Reason); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(204)
}
func (h *Handler) ModerateReport(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if err := h.Service.Data().ModerateReport(c.Request.Context(), middleware.UserID(c), id, req.Status, req.Reason); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(204)
}
func (h *Handler) ModerateTarget(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	target := c.Param("target")
	var req struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if err := h.Service.Data().ModerateTarget(c.Request.Context(), middleware.UserID(c), target, id, req.Action, req.Reason); err != nil {
		writeServiceError(c, err)
		return
	}
	if target == "user" && (req.Action == "muted" || req.Action == "banned") {
		_ = h.Service.Sessions().DeleteUserSessions(c.Request.Context(), id)
	}
	c.Status(204)
}

func (h *Handler) clearRankingCache(c *gin.Context) {
	if cache := h.Service.Cache(); cache != nil {
		_ = cache.Delete(c.Request.Context(), "hilltalk:cache:ranking:critic:semester", "hilltalk:cache:ranking:critic:all", "hilltalk:cache:ranking:foodie:semester", "hilltalk:cache:ranking:foodie:all")
	}
}
