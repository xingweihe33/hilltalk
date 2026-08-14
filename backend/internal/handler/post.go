package handler

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/utils"
	"net/http"
	"strings"
)

func (h *Handler) ListPosts(c *gin.Context) {
	posts, err := h.Service.Data().ListPosts(c.Request.Context(), c.Query("query"), c.Query("channel"), middleware.UserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Header("X-Total-Count", stringInt(len(posts)))
	c.JSON(200, posts)
}
func (h *Handler) GetPost(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	post, err := h.Service.Data().GetPost(c.Request.Context(), id, middleware.UserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, post)
}
func (h *Handler) CreatePost(c *gin.Context) {
	var input model.CreatePost
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if h.blocked(c, input.Title, input.Content, strings.Join(input.Tags, " ")) {
		return
	}
	post, err := h.Service.CreatePost(c.Request.Context(), input, middleware.UserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, post)
}
func (h *Handler) TogglePostLike(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	post, err := h.Service.TogglePostLike(c.Request.Context(), id, middleware.UserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, gin.H{"id": post.ID, "likes": post.Likes, "liked": post.Liked})
}
func (h *Handler) ListComments(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	comments, err := h.Service.Data().ListComments(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(200, comments)
}
func (h *Handler) CreateComment(c *gin.Context) {
	id, ok := utils.IDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if h.blocked(c, req.Content) {
		return
	}
	comment, err := h.Service.CreateComment(c.Request.Context(), id, middleware.UserID(c), req.Content)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, comment)
}

type contentRequest struct {
	Type       string `json:"type"`
	ObjectType string `json:"objectType"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Channel    string `json:"channel"`
	Tags       any    `json:"tags"`
	Image      string `json:"image"`
}

func (h *Handler) SubmitContent(c *gin.Context) {
	var req contentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if h.blocked(c, req.Title, req.Content) {
		return
	}
	if req.Type == "post" {
		tags := parseTags(req.Tags)
		post, err := h.Service.CreatePost(c.Request.Context(), model.CreatePost{Channel: req.Channel, Title: req.Title, Content: req.Content, Tags: tags, Image: req.Image}, middleware.UserID(c))
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(201, gin.H{"id": post.ID, "type": "post", "title": post.Title, "content": post.Content})
		return
	}
	if req.Type == "nominate" {
		kind := req.ObjectType
		if kind == "" {
			kind = "course"
		}
		nomination, err := h.Service.Nominate(c.Request.Context(), middleware.UserID(c), kind, req.Title, req.Content)
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(201, gin.H{"id": nomination.ID, "type": "nominate", "objectType": nomination.Type, "title": nomination.Title, "content": nomination.Content, "status": nomination.Status})
		return
	}
	utils.Error(c, 422, "VALIDATION_ERROR", "type 必须是 post 或 nominate", nil)
}
func parseTags(value any) []string {
	switch tags := value.(type) {
	case string:
		return strings.Fields(tags)
	case []any:
		result := []string{}
		for _, tag := range tags {
			if text, ok := tag.(string); ok {
				result = append(result, text)
			}
		}
		return result
	default:
		return nil
	}
}
