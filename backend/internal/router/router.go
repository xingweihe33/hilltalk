package router

import (
	"github.com/gin-gonic/gin"
	"hilltalk/backend/config"
	"hilltalk/backend/internal/handler"
	"hilltalk/backend/internal/middleware"
	"hilltalk/backend/internal/repository"
	"hilltalk/backend/internal/service"
	"hilltalk/backend/pkg/oss"
	"net/http"
)

func New(cfg config.Config, data repository.DataStore, sessions repository.SessionStore, cache repository.CacheStore, objectStore oss.Store) *gin.Engine {
	gin.SetMode(cfg.Mode)
	engine := gin.New()
	_ = engine.SetTrustedProxies(cfg.TrustedProxies)
	engine.Use(gin.Logger(), gin.Recovery(), middleware.SecurityHeaders(), middleware.BodyLimit(cfg.MaxBodyBytes), middleware.CORS(cfg.AllowedOrigins), middleware.RateLimit(cfg.RateLimitPerMin, cache), middleware.OptionalAuth(sessions, cfg.CookieSecure))
	h := handler.New(service.New(data, sessions, cache, cfg.CurrentSemester), cfg, objectStore)
	engine.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	api := engine.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "hilltalk-api"}) })
	api.GET("/system/info", h.SystemInfo)
	auth := api.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/logout", middleware.RequireAuth(), middleware.RequireCSRF(cfg.CookieSecure), h.Logout)
	auth.POST("/logout-all", middleware.RequireAuth(), middleware.RequireCSRF(cfg.CookieSecure), h.LogoutAll)
	auth.POST("/change-password", middleware.RequireAuth(), middleware.RequireCSRF(cfg.CookieSecure), h.ChangePassword)
	reads := api.Group("")
	if cfg.RequireAuthReads {
		reads.Use(middleware.RequireAuth())
	}
	reads.GET("/posts", h.ListPosts)
	reads.GET("/posts/:id", h.GetPost)
	reads.GET("/posts/:id/comments", h.ListComments)
	reads.GET("/review-objects", h.ListReviewObjects)
	reads.GET("/review-objects/:id", h.GetReviewObject)
	reads.GET("/news", h.ListNews)
	reads.GET("/news/:id", h.GetNews)
	reads.GET("/rankings", h.Ranking)
	secured := api.Group("")
	secured.Use(middleware.RequireAuth(), middleware.RequireCSRF(cfg.CookieSecure))
	secured.POST("/content", h.SubmitContent)
	secured.POST("/posts", h.CreatePost)
	secured.POST("/posts/:id/like", h.TogglePostLike)
	secured.POST("/posts/:id/comments", h.CreateComment)
	secured.POST("/review-objects/:id/reviews", h.CreateReview)
	secured.POST("/nominations", h.Nominate)
	secured.POST("/reports", h.CreateReport)
	secured.GET("/users/me", h.Me)
	secured.PATCH("/users/me", h.UpdateMe)
	secured.PATCH("/users/me/privacy", h.UpdatePrivacy)
	secured.POST("/uploads/presign", h.PresignUpload)
	secured.POST("/uploads/image", h.UploadImage)
	admin := api.Group("/admin")
	admin.Use(middleware.RequireAuth(), middleware.RequireCSRF(cfg.CookieSecure), middleware.RequireModerator(data))
	admin.GET("/reports", h.AdminReports)
	admin.GET("/reviews", h.AdminReviews)
	admin.GET("/nominations", h.AdminNominations)
	admin.GET("/actions", h.AdminActions)
	admin.PATCH("/reviews/:id", h.ModerateReview)
	admin.PATCH("/nominations/:id", h.ModerateNomination)
	admin.PATCH("/reports/:id", h.ModerateReport)
	admin.PATCH("/:target/:id", h.ModerateTarget)
	return engine
}
