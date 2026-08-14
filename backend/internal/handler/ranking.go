package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/service"
	"hilltalk/backend/internal/utils"
)

func (h *Handler) Ranking(c *gin.Context) {
	kind, period := c.DefaultQuery("type", "critic"), c.DefaultQuery("period", "semester")
	if !service.ValidRanking(kind, period) {
		utils.Error(c, 400, "INVALID_ARGUMENT", "榜单 type 或 period 无效", nil)
		return
	}
	items, err := h.Service.Ranking(c.Request.Context(), kind, period)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, items)
}
