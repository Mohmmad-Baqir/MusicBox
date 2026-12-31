package Limiter

import (
	"sync"
	"time"
)

type window struct {
	count int
	start time.Time
}

// Limiter allows each key a fixed number of requests per time window.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	period time.Duration
	now    func() time.Time
	users  map[string]*window
}

func New(limit int, period time.Duration) *Limiter {
	return &Limiter{limit: limit, period: period, now: time.Now, users: make(map[string]*window)}
}

// Allow counts a request for key. When the key is over its limit it returns
// false and how long until the window resets.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	user, ok := l.users[key]
	if !ok || now.Sub(user.start) >= l.period {
		user = &window{start: now}
		l.users[key] = user
	}
	if user.count >= l.limit {
		return false, l.period - now.Sub(user.start)
	}
	user.count++
	return true, 0
}

// StartCleaner drops expired windows in the background so the map can't grow forever.
func (l *Limiter) StartCleaner(interval time.Duration) {
	go func() {
		for range time.Tick(interval) {
			l.clean()
		}
	}()
}

func (l *Limiter) clean() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, user := range l.users {
		if l.now().Sub(user.start) >= l.period {
			delete(l.users, key)
		}
	}
}
