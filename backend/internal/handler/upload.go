package handler

import (
	"bytes"
	"errors"
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/utils"
	"hilltalk/backend/pkg/oss"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) PresignUpload(c *gin.Context) {
	if !h.Config.AllowPresignedUploads {
		utils.Error(c, 403, "PRESIGNED_UPLOADS_DISABLED", "生产环境请使用安全图片上传接口", nil)
		return
	}
	var req struct {
		Kind     string `json:"kind"`
		Filename string `json:"filename"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if !validUploadKind(req.Kind) {
		utils.Error(c, 422, "VALIDATION_ERROR", "kind 必须是 post、review 或 avatar", nil)
		return
	}
	if h.OSS == nil {
		utils.Error(c, 503, "OSS_NOT_CONFIGURED", "对象存储尚未配置", nil)
		return
	}
	ticket, err := h.OSS.Presign(c.Request.Context(), req.Kind, req.Filename, middleware.UserID(c))
	if errors.Is(err, oss.ErrNotConfigured) {
		utils.Error(c, 503, "OSS_NOT_CONFIGURED", "对象存储尚未配置", nil)
		return
	}
	if err != nil {
		utils.Error(c, 422, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	c.JSON(200, ticket)
}

func (h *Handler) UploadImage(c *gin.Context) {
	if h.OSS == nil {
		utils.Error(c, 503, "OSS_NOT_CONFIGURED", "对象存储尚未配置", nil)
		return
	}
	kind := strings.TrimSpace(c.PostForm("kind"))
	if !validUploadKind(kind) {
		utils.Error(c, 422, "VALIDATION_ERROR", "kind 必须是 post、review 或 avatar", nil)
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.Error(c, 400, "INVALID_FILE", "请选择图片文件", nil)
		return
	}
	defer file.Close()
	maxSize := int64(8 << 20)
	if kind == "avatar" {
		maxSize = 2 << 20
	}
	if header.Size < 1 || header.Size > maxSize {
		utils.Error(c, 413, "FILE_TOO_LARGE", "图片大小超出限制", nil)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil || int64(len(raw)) > maxSize {
		utils.Error(c, 413, "FILE_TOO_LARGE", "图片大小超出限制", nil)
		return
	}
	detected := http.DetectContentType(raw)
	if detected != "image/jpeg" && detected != "image/png" && detected != "image/gif" {
		utils.Error(c, 422, "INVALID_IMAGE", "只允许真实的 JPEG、PNG 或 GIF 图片", nil)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		utils.Error(c, 422, "INVALID_IMAGE", "图片文件无法解析", nil)
		return
	}
	bounds := img.Bounds()
	pixels := int64(bounds.Dx()) * int64(bounds.Dy())
	if bounds.Dx() < 1 || bounds.Dy() < 1 || pixels > 20000000 {
		utils.Error(c, 422, "INVALID_IMAGE", "图片尺寸无效或过大", nil)
		return
	}
	if cache := h.Service.Cache(); cache != nil {
		allowed, retry, e := cache.Allow(c.Request.Context(), "hilltalk:upload:"+stringInt(int(middleware.UserID(c))), 50, 24*time.Hour)
		if e != nil {
			utils.Error(c, 503, "DEPENDENCY_UNAVAILABLE", "上传保护服务暂时不可用", nil)
			return
		}
		if !allowed {
			c.Header("Retry-After", stringInt(max(1, int(retry.Seconds()))))
			utils.Error(c, 429, "UPLOAD_LIMITED", "今日上传次数已达上限", nil)
			return
		}
	}
	var output bytes.Buffer
	extension, contentType := ".jpg", "image/jpeg"
	if detected == "image/png" || detected == "image/gif" {
		extension, contentType = ".png", "image/png"
		err = png.Encode(&output, img)
	} else {
		err = jpeg.Encode(&output, img, &jpeg.Options{Quality: 88})
	}
	if err != nil {
		utils.Error(c, 500, "IMAGE_PROCESSING_FAILED", "图片安全处理失败", nil)
		return
	}
	result, err := h.OSS.Put(c.Request.Context(), kind, extension, contentType, middleware.UserID(c), bytes.NewReader(output.Bytes()), int64(output.Len()))
	if err != nil {
		utils.Error(c, 503, "UPLOAD_FAILED", "图片存储失败", nil)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func validUploadKind(kind string) bool { return kind == "post" || kind == "review" || kind == "avatar" }
