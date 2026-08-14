package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/utils"
	"net/http"
	"strings"
	"time"
)

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

func (h *Handler) Register(c *gin.Context) {
	if !h.Config.AllowRegistration {
		utils.Error(c, 403, "REGISTRATION_DISABLED", "当前不开放自主注册", nil)
		return
	}
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	token, user, err := h.Service.Register(c.Request.Context(), req.Username, req.Password, req.Nickname, h.Config.SessionTTL)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	h.setSessionCookies(c, token)
	c.JSON(http.StatusCreated, gin.H{"user": user, "expiresIn": int(h.Config.SessionTTL.Seconds())})
}

func (h *Handler) Login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	userKey := fmt.Sprintf("hilltalk:login:user:%x", sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(req.Username)))))
	ipKey := "hilltalk:login:ip:" + c.ClientIP()
	if cache := h.Service.Cache(); cache != nil {
		allowedUser, retryUser, err := cache.Allow(c.Request.Context(), userKey, h.Config.LoginAttempts, h.Config.LoginWindow)
		if err != nil {
			utils.Error(c, 503, "DEPENDENCY_UNAVAILABLE", "登录保护服务暂时不可用", nil)
			return
		}
		allowedIP, retryIP, err := cache.Allow(c.Request.Context(), ipKey, h.Config.LoginAttempts*5, h.Config.LoginWindow)
		if err != nil {
			utils.Error(c, 503, "DEPENDENCY_UNAVAILABLE", "登录保护服务暂时不可用", nil)
			return
		}
		if !allowedUser || !allowedIP {
			retry := retryUser
			if retryIP > retry {
				retry = retryIP
			}
			c.Header("Retry-After", fmt.Sprint(max(1, int(retry.Seconds()))))
			utils.Error(c, 429, "LOGIN_RATE_LIMITED", "登录失败次数过多，请稍后再试", nil)
			return
		}
	}
	token, user, err := h.Service.Login(c.Request.Context(), req.Username, req.Password, h.Config.SessionTTL)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if cache := h.Service.Cache(); cache != nil {
		_ = cache.Delete(c.Request.Context(), userKey, ipKey)
	}
	h.setSessionCookies(c, token)
	c.JSON(200, gin.H{"user": user, "expiresIn": int(h.Config.SessionTTL.Seconds())})
}

func (h *Handler) Logout(c *gin.Context) {
	if token := middleware.SessionToken(c, h.Config.CookieSecure); token != "" {
		_ = h.Service.Sessions().DeleteSession(c.Request.Context(), token)
	}
	h.clearSessionCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) LogoutAll(c *gin.Context) {
	if err := h.Service.Sessions().DeleteUserSessions(c.Request.Context(), middleware.UserID(c)); err != nil {
		writeServiceError(c, err)
		return
	}
	h.clearSessionCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "INVALID_JSON", "请求体不是有效 JSON", nil)
		return
	}
	if err := h.Service.ChangePassword(c.Request.Context(), middleware.UserID(c), req.CurrentPassword, req.NewPassword); err != nil {
		writeServiceError(c, err)
		return
	}
	h.clearSessionCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) setSessionCookies(c *gin.Context, token string) {
	expires := time.Now().Add(h.Config.SessionTTL)
	http.SetCookie(c.Writer, &http.Cookie{Name: middleware.SessionCookieName(h.Config.CookieSecure), Value: token, Path: "/", Expires: expires, MaxAge: int(h.Config.SessionTTL.Seconds()), HttpOnly: true, Secure: h.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	csrf := base64.RawURLEncoding.EncodeToString(raw)
	http.SetCookie(c.Writer, &http.Cookie{Name: "hilltalk_csrf", Value: csrf, Path: "/", Expires: expires, MaxAge: int(h.Config.SessionTTL.Seconds()), HttpOnly: false, Secure: h.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
}

func (h *Handler) clearSessionCookies(c *gin.Context) {
	for _, name := range []string{middleware.SessionCookieName(h.Config.CookieSecure), "hilltalk_csrf"} {
		http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: name != "hilltalk_csrf", Secure: h.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
	}
}
