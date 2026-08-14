package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/utils"
)

func (h *Handler) ListNews(c *gin.Context) {
	items, err := h.Service.ListNews(c.Request.Context(), c.Query("type"), c.Query("query"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Header("X-Total-Count", stringInt(len(items)))
	c.JSON(200, items)
}
func (h *Handler) GetNews(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.Service.Data().GetNews(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, item)
}
