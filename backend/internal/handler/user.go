package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/service"
	"hilltalk/backend/internal/utils"
)

func (h *Handler) Me(c *gin.Context) {
	me, err := h.Service.Data().GetMe(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, me)
}
func (h *Handler) UpdateMe(c *gin.Context) {
	var patch service.ProfilePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	values := []string{}
	if patch.Nickname != nil {
		values = append(values, *patch.Nickname)
	}
	if patch.Bio != nil {
		values = append(values, *patch.Bio)
	}
	if h.blocked(c, values...) {
		return
	}
	me, err := h.Service.UpdateProfile(c.Request.Context(), middleware.UserID(c), patch)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, me)
}
func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var privacy model.Privacy
	if err := c.ShouldBindJSON(&privacy); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	value, err := h.Service.Data().UpdatePrivacy(c.Request.Context(), middleware.UserID(c), privacy)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, value)
}
