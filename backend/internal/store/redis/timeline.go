package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/incidentiq/backend/internal/models"
)

// timelineKey returns the sorted-set key used for an incident's live timeline.
// The set is scored by occurred_at unix-nano so ZRANGE returns chronological order.
func timelineKey(incidentID uuid.UUID) string {
	return "incident:timeline:" + incidentID.String()
}

// AppendIncidentEvent stores an event in Redis for fast timeline reads.
// The same event is also persisted to Postgres by the consumer; Redis is the
// hot path for live-incident dashboards.
//
// TTL of 7 days on the key — enough to cover the longest plausible
// pre-postmortem window. Postgres remains the durable source of truth.
func (c *Client) AppendIncidentEvent(ctx context.Context, ev *models.IncidentEvent) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal incident event: %w", err)
	}
	key := timelineKey(ev.IncidentID)
	score := float64(ev.OccurredAt.UnixNano())

	pipe := c.rdb.TxPipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: score, Member: payload})
	pipe.Expire(ctx, key, 7*24*time.Hour)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("zadd incident event: %w", err)
	}
	return nil
}

// GetIncidentTimeline returns events for an incident in chronological order.
// Results may be empty if the incident is older than the Redis TTL — callers
// should fall back to GetIncidentContext on the postgres store in that case.
func (c *Client) GetIncidentTimeline(ctx context.Context, incidentID uuid.UUID) ([]models.IncidentEvent, error) {
	raw, err := c.rdb.ZRange(ctx, timelineKey(incidentID), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("zrange timeline: %w", err)
	}
	out := make([]models.IncidentEvent, 0, len(raw))
	for _, s := range raw {
		var ev models.IncidentEvent
		if err := json.Unmarshal([]byte(s), &ev); err != nil {
			return nil, fmt.Errorf("unmarshal event: %w", err)
		}
		out = append(out, ev)
	}
	return out, nil
}
