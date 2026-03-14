package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/go-redis-tracker/internal/models"
)

const (
	trackingStreamKey = "tracking:requests"
)

// TrackingRepository defines the contract for tracking persistence.
type TrackingRepository interface {
	Store(ctx context.Context, entry models.TrackingEntry) error
	GetRecent(ctx context.Context, count int64) ([]models.TrackingEntry, error)
}

// redisTrackingRepository implements TrackingRepository using Redis Streams.
type redisTrackingRepository struct {
	client *redis.Client
}

// NewTrackingRepository returns a new Redis Stream-backed tracking repository.
func NewTrackingRepository(client *redis.Client) TrackingRepository {
	return &redisTrackingRepository{client: client}
}

func (r *redisTrackingRepository) Store(ctx context.Context, entry models.TrackingEntry) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal tracking entry: %w", err)
	}

	_, err = r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: trackingStreamKey,
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).Result()
	if err != nil {
		return fmt.Errorf("failed to store tracking entry: %w", err)
	}

	return nil
}

func (r *redisTrackingRepository) GetRecent(ctx context.Context, count int64) ([]models.TrackingEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	msgs, err := r.client.XRevRangeN(ctx, trackingStreamKey, "+", "-", count).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to read tracking stream: %w", err)
	}

	entries := make([]models.TrackingEntry, 0, len(msgs))
	for _, msg := range msgs {
		raw, ok := msg.Values["data"].(string)
		if !ok {
			continue
		}
		var entry models.TrackingEntry
		if err := json.Unmarshal([]byte(raw), &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}
