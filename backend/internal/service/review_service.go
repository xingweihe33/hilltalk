package service

import (
	"context"
	"hilltalk/backend/internal/model"
	"strings"
	"time"
)

func (s *Service) CreateReview(ctx context.Context, objectID, userID int64, score float64, metrics map[string]float64, content string, images []string) (model.Review, error) {
	if userID == 0 {
		return model.Review{}, ErrUnauthorized
	}
	user, err := s.data.GetUser(ctx, userID)
	if err != nil {
		return model.Review{}, ErrUnauthorized
	}
	content = strings.TrimSpace(content)
	if score < 1 || score > 5 || len([]rune(content)) < 15 || len([]rune(content)) > 500 || len(images) > 9 {
		return model.Review{}, ErrValidation
	}
	for _, value := range metrics {
		if value < 1 || value > 5 {
			return model.Review{}, ErrValidation
		}
	}
	review := model.Review{ObjectID: objectID, Author: user.Nickname, AuthorID: userID, Score: score, Metrics: metrics, Content: content, Images: images, Valid: false, ReviewState: "pending", Semester: s.semester, CreatedAt: time.Now()}
	created, err := s.data.CreateReview(ctx, review)
	if err == nil && s.cache != nil {
		_ = s.cache.Delete(ctx, "hilltalk:cache:ranking:critic:semester", "hilltalk:cache:ranking:critic:all", "hilltalk:cache:ranking:foodie:semester", "hilltalk:cache:ranking:foodie:all")
	}
	return created, err
}

func (s *Service) Nominate(ctx context.Context, userID int64, kind, title, content string) (model.Nomination, error) {
	if userID == 0 {
		return model.Nomination{}, ErrUnauthorized
	}
	if _, err := s.data.GetUser(ctx, userID); err != nil {
		return model.Nomination{}, ErrUnauthorized
	}
	kind, title, content = strings.TrimSpace(kind), strings.TrimSpace(title), strings.TrimSpace(content)
	if kind != "course" && kind != "food" {
		return model.Nomination{}, ErrValidation
	}
	if len([]rune(title)) < 2 || len([]rune(title)) > 50 || len([]rune(content)) < 10 || len([]rune(content)) > 800 {
		return model.Nomination{}, ErrValidation
	}
	return s.data.CreateNomination(ctx, model.Nomination{Type: kind, Title: title, Content: content, Status: "pending", UserID: userID, CreatedAt: time.Now()})
}
