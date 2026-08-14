package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "hilltalk:session:" + hex.EncodeToString(sum[:])
}
func userSessionsKey(userID int64) string {
	return "hilltalk:user-sessions:" + strconv.FormatInt(userID, 10)
}

func (s *Store) CreateSession(ctx context.Context, token string, userID int64, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}
	key := sessionKey(token)
	index := userSessionsKey(userID)
	pipe := s.client.TxPipeline()
	pipe.Set(ctx, key, userID, ttl)
	pipe.SAdd(ctx, index, key)
	pipe.Expire(ctx, index, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *Store) ResolveSession(ctx context.Context, token string, now time.Time) (int64, bool, error) {
	value, err := s.client.Get(ctx, sessionKey(token)).Result()
	if err == goredis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	userID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false, err
	}
	return userID, true, nil
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	key := sessionKey(token)
	value, err := s.client.Get(ctx, key).Int64()
	if err != nil && err != goredis.Nil {
		return err
	}
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, key)
	if err == nil {
		pipe.SRem(ctx, userSessionsKey(value), key)
	}
	_, err = pipe.Exec(ctx)
	return err
}

func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) error {
	index := userSessionsKey(userID)
	keys, err := s.client.SMembers(ctx, index).Result()
	if err != nil {
		return err
	}
	pipe := s.client.TxPipeline()
	if len(keys) > 0 {
		pipe.Del(ctx, keys...)
	}
	pipe.Del(ctx, index)
	_, err = pipe.Exec(ctx)
	return err
}
