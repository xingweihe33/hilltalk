package service

import (
	"context"
	"encoding/json"
	"fmt"
	"hilltalk/backend/internal/model"
	"strings"
	"time"
)

func (s *Service) TogglePostLike(ctx context.Context, postID, userID int64) (model.Post, error) {
	post, err := s.data.TogglePostLike(ctx, postID, userID)
	if err != nil {
		return model.Post{}, err
	}
	if s.cache != nil {
		count, _ := json.Marshal(post.Likes)
		liked, _ := json.Marshal(post.Liked)
		_ = s.cache.Set(ctx, fmt.Sprintf("hilltalk:cache:post:%d:likes", postID), count, 24*time.Hour)
		_ = s.cache.Set(ctx, fmt.Sprintf("hilltalk:cache:post:%d:liked:%d", postID, userID), liked, 24*time.Hour)
	}
	return post, nil
}

var allowedChannels = map[string]bool{"官方通知": true, "校园生活": true, "学习互助": true, "失物招领": true}

func (s *Service) CreatePost(ctx context.Context, input model.CreatePost, userID int64) (model.Post, error) {
	if userID == 0 {
		return model.Post{}, ErrUnauthorized
	}
	user, err := s.data.GetUser(ctx, userID)
	if err != nil {
		return model.Post{}, ErrUnauthorized
	}
	input.Title, input.Content, input.Channel = strings.TrimSpace(input.Title), strings.TrimSpace(input.Content), strings.TrimSpace(input.Channel)
	if input.Channel == "" {
		input.Channel = "校园生活"
	}
	if !allowedChannels[input.Channel] || input.Channel == "官方通知" || len([]rune(input.Title)) < 4 || len([]rune(input.Title)) > 50 || len([]rune(input.Content)) < 10 || len([]rune(input.Content)) > 800 || len(input.Tags) > 8 {
		return model.Post{}, ErrValidation
	}
	now := time.Now()
	excerpt := input.Content
	if runes := []rune(excerpt); len(runes) > 100 {
		excerpt = string(runes[:100])
	}
	return s.data.CreatePost(ctx, model.Post{Channel: input.Channel, Title: input.Title, Content: input.Content, Excerpt: excerpt, Author: user.Nickname, AuthorID: userID, Time: "刚刚", Tags: cleanTags(input.Tags), Image: strings.TrimSpace(input.Image), CreatedAt: now})
}

func (s *Service) CreateComment(ctx context.Context, postID, userID int64, content string) (model.Comment, error) {
	if userID == 0 {
		return model.Comment{}, ErrUnauthorized
	}
	user, err := s.data.GetUser(ctx, userID)
	if err != nil {
		return model.Comment{}, ErrUnauthorized
	}
	content = strings.TrimSpace(content)
	if len([]rune(content)) < 2 || len([]rune(content)) > 500 {
		return model.Comment{}, ErrValidation
	}
	return s.data.CreateComment(ctx, model.Comment{PostID: postID, Author: user.Nickname, AuthorID: userID, Content: content, CreatedAt: time.Now()})
}

func cleanTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.Trim(strings.TrimSpace(tag), "#")
		if tag != "" && len([]rune(tag)) <= 12 && !seen[tag] {
			seen[tag] = true
			result = append(result, tag)
		}
	}
	return result
}
