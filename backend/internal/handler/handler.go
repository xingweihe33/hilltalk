package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"hilltalk/backend/config"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/repository"
	"hilltalk/backend/internal/service"
	"hilltalk/backend/internal/utils"
	"hilltalk/backend/pkg/oss"
	"net/http"
)

type Handler struct {
	Service *service.Service
	Config  config.Config
	Filter  middleware.ContentFilter
	OSS     oss.Store
}

func New(s *service.Service, cfg config.Config, objectStore oss.Store) *Handler {
	return &Handler{Service: s, Config: cfg, Filter: middleware.NewContentFilter(cfg.SensitiveWords), OSS: objectStore}
}
func (h *Handler) blocked(c *gin.Context, values ...string) bool {
	if _, ok := h.Filter.Match(values...); ok {
		utils.Error(c, http.StatusUnprocessableEntity, "CONTENT_REJECTED", "内容未通过安全检查", nil)
		return true
	}
	return false
}
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		utils.Error(c, 422, "VALIDATION_ERROR", "请求内容不符合要求", nil)
	case errors.Is(err, service.ErrUnauthorized):
		utils.Error(c, 401, "UNAUTHORIZED", "请先登录", nil)
	case errors.Is(err, service.ErrForbidden):
		utils.Error(c, 403, "FORBIDDEN", "没有权限执行此操作", nil)
	case errors.Is(err, repository.ErrNotFound):
		utils.Error(c, 404, "NOT_FOUND", "资源不存在", nil)
	case errors.Is(err, repository.ErrConflict):
		utils.Error(c, 409, "CONFLICT", "资源已存在", nil)
	default:
		utils.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误", nil)
	}
}
