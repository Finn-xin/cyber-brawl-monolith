package service

import (
	"context"

	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type MatchService struct {
	redis      *store.RedisStore
	sqlite     *store.SQLiteStore
	scoreRange int
}

func NewMatchService(redis *store.RedisStore, sqlite *store.SQLiteStore, scoreRange int) *MatchService {
	return &MatchService{
		redis:      redis,
		sqlite:     sqlite,
		scoreRange: scoreRange,
	}
}

func (s *MatchService) FindOpponent(ctx context.Context, userID string, myCard *model.UserCard) (*model.UserCard, error) {
	if s.redis != nil {
		_, opCardID, found, err := s.redis.FindOpponent(ctx, userID, myCard.Score, s.scoreRange)
		if err == nil && found {
			uc, err := s.sqlite.GetUserCard(opCardID)
			if err == nil {
				return uc, nil
			}
		}

		_, opCardID, found, err = s.redis.FindOpponent(ctx, userID, myCard.Score, s.scoreRange*2)
		if err == nil && found {
			uc, err := s.sqlite.GetUserCard(opCardID)
			if err == nil {
				return uc, nil
			}
		}
	}

	return s.sqlite.GetRandomUserCard(userID)
}

func (s *MatchService) JoinQueue(ctx context.Context, userID, userCardID string, score int) error {
	if s.redis == nil {
		return nil
	}
	return s.redis.JoinQueue(ctx, userID, userCardID, score)
}
