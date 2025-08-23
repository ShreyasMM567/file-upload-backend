package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ShreyasMM567/file-upload-backend/internal/types"
	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
	ctx    context.Context
	ttl    time.Duration
}

func NewRedisStore(addr string, password string, db int, ttl time.Duration) *RedisStore {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	fmt.Println("[Redis] Connected to", addr)

	return &RedisStore{
		client: rdb,
		ctx:    context.Background(),
		ttl:    ttl,
	}
}

func (r *RedisStore) Put(session *types.UploadSession) error {
	key := "upload:" + session.ID
	session.UpdatedAt = time.Now() // ✅ always keep timestamps fresh

	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	fmt.Println("[Redis] SET", key)
	return r.client.Set(r.ctx, key, data, r.ttl).Err()
}

func (r *RedisStore) Get(sessionID string) (*types.UploadSession, bool, error) {
	key := "upload:" + sessionID
	fmt.Println("[Redis] GET", key)
	val, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var session types.UploadSession
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		return nil, false, err
	}
	return &session, true, nil
}

func (r *RedisStore) Update(session *types.UploadSession) error {
	// ✅ Update timestamp, then save
	session.UpdatedAt = time.Now()
	fmt.Println("[Redis] UPDATE upload:" + session.ID)
	return r.Put(session)
}

func (r *RedisStore) Delete(sessionID string) error {
	key := "upload:" + sessionID
	fmt.Println("[Redis] DEL", key)
	return r.client.Del(r.ctx, key).Err()
}
