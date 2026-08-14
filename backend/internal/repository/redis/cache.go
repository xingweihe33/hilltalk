package redis

import (
	"context"
	"hilltalk/backend/internal/repository"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Store struct{ client *goredis.Client }

func New(addr, password string, db int) *Store {
	return &Store{client: goredis.NewClient(&goredis.Options{Addr: addr, Password: password, DB: db, PoolSize: 20, MinIdleConns: 2})}
}

func (s *Store) Ping(ctx context.Context) error { return s.client.Ping(ctx).Err() }
func (s *Store) Close() error                   { return s.client.Close() }

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := s.client.Get(ctx, key).Bytes()
	if err == goredis.Nil {
		return nil, repository.ErrCacheMiss
	}
	return value, err
}

func (s *Store) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *Store) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return s.client.Del(ctx, keys...).Err()
}

var allowScript = goredis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
local ttl = redis.call('PTTL', KEYS[1])
return {count, ttl}
`)

func (s *Store) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	result, err := allowScript.Run(ctx, s.client, []string{key}, window.Milliseconds()).Slice()
	if err != nil {
		return false, 0, err
	}
	count, ok1 := result[0].(int64)
	ttlMS, ok2 := result[1].(int64)
	if !ok1 || !ok2 {
		return false, 0, repository.ErrConflict
	}
	return count <= int64(limit), time.Duration(ttlMS) * time.Millisecond, nil
}
