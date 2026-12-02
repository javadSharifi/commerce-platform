package booking

import (
	"sync"
	"time"
)

const defaultRateLimiterMaxKeys = 10_000

// RateLimiter provides an in-memory sliding-window rate limiter for guest requests
// with bounded key capacity and periodic stale-key eviction.
type RateLimiter struct {
	mu          sync.Mutex
	limits      map[string][]time.Time
	maxRequests int
	maxKeys     int
	window      time.Duration
	lastCleanup time.Time
}

// NewRateLimiter creates a new sliding-window rate limiter.
func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limits:      make(map[string][]time.Time),
		maxRequests: maxRequests,
		maxKeys:     defaultRateLimiterMaxKeys,
		window:      window,
	}
}

// WithMaxKeys configures the maximum number of tracked client keys in memory.
func (rl *RateLimiter) WithMaxKeys(maxKeys int) *RateLimiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if maxKeys > 0 {
		rl.maxKeys = maxKeys
	}
	return rl
}

// Len returns the number of currently tracked keys.
func (rl *RateLimiter) Len() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return len(rl.limits)
}

// Allow checks if the given key (e.g. client IP or tenant:IP) is allowed to perform a request at `now`.
func (rl *RateLimiter) Allow(key string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if rl.lastCleanup.IsZero() || !now.Before(rl.lastCleanup.Add(rl.window)) {
		rl.cleanupLocked(now)
	}

	cutoff := now.Add(-rl.window)
	timestamps, exists := rl.limits[key]

	// Retain only timestamps within the active sliding window.
	valid := timestamps[:0]
	for _, t := range timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if !exists && rl.maxKeys > 0 && len(rl.limits) >= rl.maxKeys {
		rl.cleanupLocked(now)
		for len(rl.limits) >= rl.maxKeys {
			rl.evictOldestLocked()
		}
	}

	if len(valid) >= rl.maxRequests {
		rl.limits[key] = valid
		return false
	}

	rl.limits[key] = append(valid, now)
	return true
}

// Reset clears the rate limit state for a key.
func (rl *RateLimiter) Reset(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.limits, key)
}

// Cleanup removes stale records to prevent memory growth over time.
func (rl *RateLimiter) Cleanup(now time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.cleanupLocked(now)
}

func (rl *RateLimiter) cleanupLocked(now time.Time) {
	cutoff := now.Add(-rl.window)
	for key, timestamps := range rl.limits {
		valid := timestamps[:0]
		for _, t := range timestamps {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		if len(valid) == 0 {
			delete(rl.limits, key)
		} else {
			rl.limits[key] = valid
		}
	}
	rl.lastCleanup = now
}

func (rl *RateLimiter) evictOldestLocked() {
	var oldestKey string
	var oldestSeen time.Time
	first := true
	for key, timestamps := range rl.limits {
		var latest time.Time
		if len(timestamps) > 0 {
			latest = timestamps[len(timestamps)-1]
		}
		if first || latest.Before(oldestSeen) {
			oldestKey = key
			oldestSeen = latest
			first = false
		}
	}
	if !first {
		delete(rl.limits, oldestKey)
	}
}
