package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/model"
)

type SessionRepository interface {
	Create(ctx context.Context, session *model.Session, ttl time.Duration) error
	GetByToken(ctx context.Context, token string) (*model.Session, error)
	Delete(ctx context.Context, token string) error
	DeleteByUserID(ctx context.Context, userID int64) error
}

type sessionRepository struct {
	rdb *redis.Client
}

func NewSessionRepository(rdb *redis.Client) SessionRepository {
	return &sessionRepository{rdb: rdb}
}

func (r *sessionRepository) sessionKey(token string) string {
	return fmt.Sprintf("session:%s", token)
}

func (r *sessionRepository) userSessionsKey(userID int64) string {
	return fmt.Sprintf("user_sessions:%d", userID)
}

func (r *sessionRepository) Create(ctx context.Context, session *model.Session, ttl time.Duration) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}

	key := r.sessionKey(session.RefreshToken)
	pipe := r.rdb.TxPipeline()

	// Store session data with expiration
	pipe.Set(ctx, key, data, ttl)

	// Keep track of user session tokens
	userKey := r.userSessionsKey(session.UserID)
	pipe.SAdd(ctx, userKey, session.RefreshToken)
	pipe.Expire(ctx, userKey, ttl)

	_, err = pipe.Exec(ctx)
	return err
}

func (r *sessionRepository) GetByToken(ctx context.Context, token string) (*model.Session, error) {
	key := r.sessionKey(token)
	data, err := r.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, apperrors.ErrSessionNotFound
		}
		return nil, err
	}

	var session model.Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

func (r *sessionRepository) Delete(ctx context.Context, token string) error {
	session, err := r.GetByToken(ctx, token)
	if err != nil && !errors.Is(err, apperrors.ErrSessionNotFound) {
		return err
	}

	key := r.sessionKey(token)
	pipe := r.rdb.TxPipeline()
	pipe.Del(ctx, key)

	if session != nil {
		userKey := r.userSessionsKey(session.UserID)
		pipe.SRem(ctx, userKey, token)
	}

	_, err = pipe.Exec(ctx)
	return err
}

func (r *sessionRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	userKey := r.userSessionsKey(userID)
	tokens, err := r.rdb.SMembers(ctx, userKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return err
	}

	if len(tokens) == 0 {
		return nil
	}

	pipe := r.rdb.TxPipeline()
	for _, tok := range tokens {
		pipe.Del(ctx, r.sessionKey(tok))
	}
	pipe.Del(ctx, userKey)

	_, err = pipe.Exec(ctx)
	return err
}
