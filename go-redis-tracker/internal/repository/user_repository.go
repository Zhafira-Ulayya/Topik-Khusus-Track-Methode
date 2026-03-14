package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/go-redis-tracker/internal/models"
)

const (
	userKeyPrefix = "user:"
	userSetKey    = "users"
)

// UserRepository defines the contract for user persistence.
type UserRepository interface {
	Create(ctx context.Context, req models.CreateUserRequest) (*models.User, error)
	GetAll(ctx context.Context) ([]models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
	Delete(ctx context.Context, id string) error
}

// redisUserRepository implements UserRepository backed by Redis.
type redisUserRepository struct {
	client *redis.Client
}

// NewUserRepository returns a new Redis-backed user repository.
func NewUserRepository(client *redis.Client) UserRepository {
	return &redisUserRepository{client: client}
}

func (r *redisUserRepository) Create(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	user := &models.User{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now().UTC(),
	}

	data, err := json.Marshal(user)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user: %w", err)
	}

	pipe := r.client.Pipeline()
	pipe.Set(ctx, userKeyPrefix+user.ID, data, 0)
	pipe.SAdd(ctx, userSetKey, user.ID)
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, fmt.Errorf("failed to store user: %w", err)
	}

	return user, nil
}

func (r *redisUserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ids, err := r.client.SMembers(ctx, userSetKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user ids: %w", err)
	}

	if len(ids) == 0 {
		return []models.User{}, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = userKeyPrefix + id
	}

	vals, err := r.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	users := make([]models.User, 0, len(vals))
	for _, v := range vals {
		if v == nil {
			continue
		}
		var user models.User
		if err := json.Unmarshal([]byte(v.(string)), &user); err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *redisUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	data, err := r.client.Get(ctx, userKeyPrefix+id).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	var user models.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

func (r *redisUserRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	pipe := r.client.Pipeline()
	pipe.Del(ctx, userKeyPrefix+id)
	pipe.SRem(ctx, userSetKey, id)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
