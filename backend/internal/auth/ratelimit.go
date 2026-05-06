package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	idiqredis "github.com/incidentiq/backend/internal/store/redis"
)

// Token-bucket rate limiter keyed by tenant_id. Sustained rate `refillPerSec`,
// burst capacity `capacity`. Implemented as an atomic Lua script so concurrent
// requests can't double-spend tokens.
//
// Returns 1 if the request is allowed (token deducted), 0 if denied.
const tokenBucketLua = `
local key      = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill   = tonumber(ARGV[2])
local now      = tonumber(ARGV[3])

local data    = redis.call('HMGET', key, 'tokens', 'last')
local tokens  = tonumber(data[1]) or capacity
local last    = tonumber(data[2]) or now
local elapsed = math.max(0, now - last)

tokens = math.min(capacity, tokens + elapsed * refill)
if tokens < 1 then
    redis.call('HMSET', key, 'tokens', tokens, 'last', now)
    redis.call('EXPIRE', key, 3600)
    return 0
end

tokens = tokens - 1
redis.call('HMSET', key, 'tokens', tokens, 'last', now)
redis.call('EXPIRE', key, 3600)
return 1
`

type RateLimiter struct {
	rdb      *redis.Client
	script   *redis.Script
	capacity int
	refill   float64 // tokens per second
}

func NewRateLimiter(c *idiqredis.Client, capacity int, refillPerSec float64) *RateLimiter {
	return &RateLimiter{
		rdb:      c.Raw(),
		script:   redis.NewScript(tokenBucketLua),
		capacity: capacity,
		refill:   refillPerSec,
	}
}

// Allow consumes one token from the bucket associated with key. Returns true
// if the request should proceed. Errors are logged and treated as failures
// open — i.e. if Redis is down we don't take the whole API down with us.
func (r *RateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	now := time.Now().Unix()
	res, err := r.script.Run(ctx, r.rdb,
		[]string{"ratelimit:" + key},
		r.capacity, r.refill, now,
	).Int()
	if err != nil {
		return true, fmt.Errorf("ratelimit script: %w", err) // fail-open
	}
	return res == 1, nil
}

// Middleware returns a chi-compatible middleware that consumes a token per
// request, keyed by tenant_id (must be set on context by the auth verifier).
// On exhaustion it returns 429 with a Retry-After header.
func (r *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		log := zerolog.Ctx(ctx)

		tenantID, err := TenantIDFrom(ctx)
		if err != nil {
			// No tenant on context — happens in local no-auth mode. Skip rate
			// limiting and let the handler decide whether to 401 with the
			// canonical JSON shape.
			next.ServeHTTP(w, req)
			return
		}

		ok, err := r.Allow(ctx, tenantID.String())
		if err != nil {
			log.Warn().Err(err).Msg("rate limiter error (failing open)")
		}
		if !ok {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"error":"rate_limited"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, req)
	})
}
