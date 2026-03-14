package tracker

import (
	"context"
	"log"
	"time"

	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/repository"
)

// Tracker records HTTP request metrics to Redis.
type Tracker struct {
	repo repository.TrackingRepository
}

// New creates a new Tracker.
func New(repo repository.TrackingRepository) *Tracker {
	return &Tracker{repo: repo}
}

// Record persists a tracking entry. It runs in the background
// so it does not block the response to the client.
func (t *Tracker) Record(entry models.TrackingEntry) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := t.repo.Store(ctx, entry); err != nil {
			log.Printf("[tracker] failed to store entry: %v", err)
		}
	}()
}

// GetRecent returns the most recent tracking entries.
func (t *Tracker) GetRecent(ctx context.Context, count int64) ([]models.TrackingEntry, error) {
	return t.repo.GetRecent(ctx, count)
}
