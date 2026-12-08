package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/amu-muha/stockpilot/internal/response"
)

// RateLimit enforces a Redis-backed fixed-window rate limit keyed by user ID (if authenticated) or client IP.
func RateLimit(redisCache *cache.Client, prefix string, limit int, window time.Duration, byUser bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if redisCache == nil || limit <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			identifier := clientIP(r)
			if byUser {
				if claims, ok := ClaimsFromContext(r.Context()); ok && claims.UserID != "" {
					identifier = "user:" + claims.UserID
				}
			}

			key := fmt.Sprintf("rl:%s:%s", prefix, identifier)
			allowed, remaining, resetAfter, err := redisCache.AllowRate(r.Context(), key, limit, window)
			if err == nil {
				w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
				w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
				if !allowed {
					w.Header().Set("Retry-After", strconv.Itoa(int(resetAfter.Seconds())+1))
					response.Error(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests, please try again later")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
