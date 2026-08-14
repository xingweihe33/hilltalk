package repository

import (
	"context"
	"errors"
	"hilltalk/backend/internal/model"
	"time"
)

var (
	ErrNotFound  = errors.New("resource not found")
	ErrConflict  = errors.New("resource already exists")
	ErrCacheMiss = errors.New("cache miss")
)

type DataStore interface {
	ListPosts(context.Context, string, string, int64) ([]model.Post, error)
	GetPost(context.Context, int64, int64) (model.Post, error)
	CreatePost(context.Context, model.Post) (model.Post, error)
	TogglePostLike(context.Context, int64, int64) (model.Post, error)
	ListComments(context.Context, int64) ([]model.Comment, error)
	CreateComment(context.Context, model.Comment) (model.Comment, error)
	ListReviewObjects(context.Context, string, string) ([]model.ReviewObject, error)
	GetReviewObject(context.Context, int64) (model.ReviewObject, error)
	CreateReview(context.Context, model.Review) (model.Review, error)
	CreateNomination(context.Context, model.Nomination) (model.Nomination, error)
	ListNews(context.Context, string, string) ([]model.News, error)
	GetNews(context.Context, int64) (model.News, error)
	Ranking(context.Context, string, string) ([][]any, error)
	CreateUser(context.Context, model.User, model.Privacy) (model.User, error)
	FindUserByUsername(context.Context, string) (model.User, error)
	GetUser(context.Context, int64) (model.User, error)
	UpdateUser(context.Context, model.User) (model.User, error)
	UpdatePassword(context.Context, int64, string) error
	GetMe(context.Context, int64) (model.Me, error)
	UpdatePrivacy(context.Context, int64, model.Privacy) (model.Privacy, error)
	CreateReport(context.Context, model.Report) (model.Report, error)
	ListReports(context.Context, string) ([]model.Report, error)
	ListPendingReviews(context.Context) ([]model.Review, error)
	ListPendingNominations(context.Context) ([]model.Nomination, error)
	ModerateReview(context.Context, int64, int64, string, string, string) error
	ModerateNomination(context.Context, int64, int64, string, *int64, string) error
	ModerateReport(context.Context, int64, int64, string, string) error
	ModerateTarget(context.Context, int64, string, int64, string, string) error
	ListModerationActions(context.Context) ([]model.ModerationAction, error)
}

type SessionStore interface {
	CreateSession(context.Context, string, int64, time.Time) error
	ResolveSession(context.Context, string, time.Time) (int64, bool, error)
	DeleteSession(context.Context, string) error
	DeleteUserSessions(context.Context, int64) error
}

type CacheStore interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, ...string) error
	Allow(context.Context, string, int, time.Duration) (bool, time.Duration, error)
}
