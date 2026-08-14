package service

import (
	"context"
	"hilltalk/backend/internal/model"
	"strings"
)

type ProfilePatch struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	College  *string `json:"college"`
	Major    *string `json:"major"`
	Grade    *string `json:"grade"`
	Bio      *string `json:"bio"`
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, patch ProfilePatch) (model.Me, error) {
	if userID == 0 {
		return model.Me{}, ErrUnauthorized
	}
	user, err := s.data.GetUser(ctx, userID)
	if err != nil {
		return model.Me{}, ErrUnauthorized
	}
	if patch.Nickname != nil {
		value := strings.TrimSpace(*patch.Nickname)
		if len([]rune(value)) < 1 || len([]rune(value)) > 24 {
			return model.Me{}, ErrValidation
		}
		user.Nickname = value
	}
	if patch.Avatar != nil {
		user.Avatar = strings.TrimSpace(*patch.Avatar)
	}
	if patch.College != nil {
		user.College = strings.TrimSpace(*patch.College)
	}
	if patch.Major != nil {
		user.Major = strings.TrimSpace(*patch.Major)
	}
	if patch.Grade != nil {
		user.Grade = strings.TrimSpace(*patch.Grade)
	}
	if patch.Bio != nil {
		value := strings.TrimSpace(*patch.Bio)
		if len([]rune(value)) > 160 {
			return model.Me{}, ErrValidation
		}
		user.Bio = value
	}
	if _, err := s.data.UpdateUser(ctx, user); err != nil {
		return model.Me{}, err
	}
	return s.data.GetMe(ctx, userID)
}
