package store

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/redis/go-redis/v9"
)

const matchQueueKey = "match:queue"

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return &RedisStore{client: client}, nil
}

func (r *RedisStore) Close() error {
	return r.client.Close()
}

func (r *RedisStore) JoinQueue(ctx context.Context, userID, userCardID string, score int) error {
	member := fmt.Sprintf("%s:%s", userID, userCardID)
	return r.client.ZAdd(ctx, matchQueueKey, redis.Z{
		Score:  float64(score),
		Member: member,
	}).Err()
}

func (r *RedisStore) LeaveQueue(ctx context.Context, userID, userCardID string) error {
	member := fmt.Sprintf("%s:%s", userID, userCardID)
	return r.client.ZRem(ctx, matchQueueKey, member).Err()
}

func (r *RedisStore) FindOpponent(ctx context.Context, userID string, score int, scoreRange int) (opponentUserID, opponentCardID string, found bool, err error) {
	minScore := float64(score - scoreRange)
	maxScore := float64(score + scoreRange)

	members, err := r.client.ZRangeByScore(ctx, matchQueueKey, &redis.ZRangeBy{
		Min: fmt.Sprintf("%f", minScore),
		Max: fmt.Sprintf("%f", maxScore),
	}).Result()
	if err != nil {
		return "", "", false, err
	}

	var candidates []string
	for _, m := range members {
		uid, _ := parseMember(m)
		if uid != userID {
			candidates = append(candidates, m)
		}
	}

	if len(candidates) == 0 {
		return "", "", false, nil
	}

	chosen := candidates[rand.Intn(len(candidates))]
	uid, ucid := parseMember(chosen)
	return uid, ucid, true, nil
}

func parseMember(m string) (userID, userCardID string) {
	for i := len(m) - 1; i >= 0; i-- {
		if m[i] == ':' {
			return m[:i], m[i+1:]
		}
	}
	return m, ""
}
