package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	redisTimeout   = 2 * time.Second
	transactionTTL = 5 * time.Minute
	sessionTTL     = 15 * time.Minute
)

type stateStore interface {
	SetNX(context.Context, string, any, time.Duration) *redis.BoolCmd
	GetDel(context.Context, string) *redis.StringCmd
	Get(context.Context, string) *redis.StringCmd
	Del(context.Context, ...string) *redis.IntCmd
}

func stateKey(kind, credential string) string {
	digest := sha256.Sum256([]byte(credential))
	return "certischolar:auth:" + kind + ":" + hex.EncodeToString(digest[:])
}

func putState(ctx context.Context, store stateStore, key string, value any, ttl time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	return store.SetNX(ctx, key, data, ttl).Result()
}

func deleteState(ctx context.Context, store stateStore, key string) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	return store.Del(ctx, key).Err()
}
