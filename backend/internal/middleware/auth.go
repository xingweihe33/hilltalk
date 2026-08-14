package middleware

import (
	"crypto/subtle"
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/repository"
	"hilltalk/backend/internal/utils"
	"strings"
	"time"
)

const userIDKey = "hilltalk_user_id"
const authSourceKey = "hilltalk_auth_source"

func SessionCookieName(secure bool) string {
	if secure {
		return "__Host-hilltalk_session"
	}
	return "hilltalk_session"
}

func OptionalAuth(store repository.SessionStore, secureCookie bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, source := BearerToken(c), "bearer"
		if token == "" {
			token, _ = c.Cookie(SessionCookieName(secureCookie))
			source = "cookie"
		}
		if token != "" {
			if userID, ok, err := store.ResolveSession(c.Request.Context(), token, time.Now()); err == nil && ok {
				c.Set(userIDKey, userID)
				c.Set(authSourceKey, source)
			}
		}
		c.Next()
	}
}

func SessionToken(c *gin.Context, secureCookie bool) string {
	if token := BearerToken(c); token != "" {
		return token
	}
	token, _ := c.Cookie(SessionCookieName(secureCookie))
	return token
}

func RequireCSRF(secureCookie bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" || c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}
		source, _ := c.Get(authSourceKey)
		if source != "cookie" {
			c.Next()
			return
		}
		cookie, err := c.Cookie("hilltalk_csrf")
		header := c.GetHeader("X-CSRF-Token")
		if err != nil || len(cookie) < 32 || len(cookie) != len(header) || subtle.ConstantTimeCompare([]byte(cookie), []byte(header)) != 1 {
			utils.Error(c, 403, "CSRF_REJECTED", "请求安全校验失败，请刷新页面后重试", nil)
			return
		}
		c.Next()
	}
}
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if UserID(c) == 0 {
			utils.Error(c, 401, "UNAUTHORIZED", "请先登录", nil)
			return
		}
		c.Next()
	}
}

func RequireModerator(data repository.DataStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := data.GetUser(c.Request.Context(), UserID(c))
		if err != nil || (user.Role != "moderator" && user.Role != "admin") {
			utils.Error(c, 403, "FORBIDDEN", "需要内容管理员权限", nil)
			return
		}
		c.Next()
	}
}
func UserID(c *gin.Context) int64 {
	value, exists := c.Get(userIDKey)
	if !exists {
		return 0
	}
	userID, _ := value.(int64)
	return userID
}
func BearerToken(c *gin.Context) string {
	value := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(value) > 7 && strings.EqualFold(value[:7], "Bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return ""
}
