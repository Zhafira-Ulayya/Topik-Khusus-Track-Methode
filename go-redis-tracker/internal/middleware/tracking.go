package middleware

import (
	"net/http"
	"time"

	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/tracker"
)

// Tracking middleware records every HTTP request into the tracker.
func Tracking(t *tracker.Tracker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(sw, r)

			entry := models.TrackingEntry{
				Endpoint:   r.URL.Path,
				Method:     r.Method,
				StatusCode: sw.status,
				DurationMs: time.Since(start).Milliseconds(),
				Timestamp:  time.Now().UTC(),
				RequestID:  GetRequestID(r.Context()),
			}

			t.Record(entry)
		})
	}
}
