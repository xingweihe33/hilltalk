package service

import (
	"context"
	"encoding/json"
	"fmt"
	"hilltalk/backend/internal/model"
	"time"
)

// News ingestion is intentionally separated from handlers. The production crawler can
// write through a repository implementation after authorization from the source owner.

func (s *Service) ListNews(ctx context.Context, category, query string) ([]model.News, error) {
	key := fmt.Sprintf("hilltalk:cache:news:%s:%s", category, query)
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, key); err == nil {
			var items []model.News
			if json.Unmarshal(raw, &items) == nil {
				return items, nil
			}
		}
	}
	items, err := s.data.ListNews(ctx, category, query)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		if raw, marshalErr := json.Marshal(items); marshalErr == nil {
			_ = s.cache.Set(ctx, key, raw, 2*time.Minute)
		}
	}
	return items, nil
}
