package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func ValidRanking(kind, period string) bool {
	return (kind == "critic" || kind == "foodie") && (period == "semester" || period == "all")
}

func (s *Service) Ranking(ctx context.Context, kind, period string) ([][]any, error) {
	key := fmt.Sprintf("hilltalk:cache:ranking:%s:%s", kind, period)
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, key); err == nil {
			var items [][]any
			if json.Unmarshal(raw, &items) == nil {
				return items, nil
			}
		}
	}
	items, err := s.data.Ranking(ctx, kind, period)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		if raw, marshalErr := json.Marshal(items); marshalErr == nil {
			_ = s.cache.Set(ctx, key, raw, 5*time.Minute)
		}
	}
	return items, nil
}
