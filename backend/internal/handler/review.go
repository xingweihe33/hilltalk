package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/utils"
	"net/http"
	"strings"
)

func (h *Handler) ListReviewObjects(c *gin.Context) {
	kind := c.Query("type")
	if kind != "" && kind != "course" && kind != "food" {
		utils.Error(c, 400, "INVALID_ARGUMENT", "type 必须是 course 或 food", nil)
		return
	}
	items, err := h.Service.Data().ListReviewObjects(c.Request.Context(), kind, c.Query("query"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Header("X-Total-Count", stringInt(len(items)))
	c.JSON(200, items)
}
func (h *Handler) GetReviewObject(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.Service.Data().GetReviewObject(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, item)
}
func (h *Handler) CreateReview(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Score   float64            `json:"score"`
		Metrics map[string]float64 `json:"metrics"`
		Content string             `json:"content"`
		Images  []string           `json:"images"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if h.blocked(c, req.Content, strings.Join(req.Images, " ")) {
		return
	}
	review, err := h.Service.CreateReview(c.Request.Context(), id, middleware.UserID(c), req.Score, req.Metrics, req.Content, req.Images)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, review)
}
func (h *Handler) Nominate(c *gin.Context) {
	var req struct {
		Type    string `json:"type"`
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if h.blocked(c, req.Title, req.Content) {
		return
	}
	nomination, err := h.Service.Nominate(c.Request.Context(), middleware.UserID(c), req.Type, req.Title, req.Content)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, nomination)
}
