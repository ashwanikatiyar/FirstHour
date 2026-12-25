// Package ratelimit limits how often each visitor may do something.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows each key a number of actions per period. Unused actions come
// back gradually.
type Limiter struct {
	most   float64
	period time.Duration

	mu     sync.Mutex
	left   map[string]allowance
	pruned time.Time
}

type allowance struct {
	actions float64
	at      time.Time
}

// New returns a limiter that allows most actions per period.
func New(most int, period time.Duration) *Limiter {
	return &Limiter{most: float64(most), period: period, left: make(map[string]allowance), pruned: time.Now()}
}

// Allow reports whether key may act now, and counts the action if so.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.prune(now)

	current, known := l.left[key]
	if !known {
		current = allowance{actions: l.most, at: now}
	}
	regained := l.most * float64(now.Sub(current.at)) / float64(l.period)
	current.actions, current.at = min(current.actions+regained, l.most), now
	allowed := current.actions >= 1
	if allowed {
		current.actions--
	}
	l.left[key] = current
	return allowed
}

// prune forgets keys that have regained everything, so memory stays small.
func (l *Limiter) prune(now time.Time) {
	if now.Sub(l.pruned) < l.period {
		return
	}
	l.pruned = now
	for key, current := range l.left {
		if now.Sub(current.at) >= l.period {
			delete(l.left, key)
		}
	}
}
