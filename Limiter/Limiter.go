package limiter

import (
	"errors"
	"log"
	"sync"
	"time"
)

type Limiter struct {
	mu        sync.RWMutex
	Counter   int       `json:"count"`
	Start     time.Time `json:"starts at"`
	IsBlocked bool      `json:"is blocked"`
}

var (
	DoesNotExistError = errors.New("This IP doesn't Exist")
)

func NewLimiter() *Limiter {
	return &Limiter{Counter: 0, Start: time.Now(), IsBlocked: false}
}

func (l *Limiter) CheckAndReset() bool {
	l.mu.Lock()
	if l.Start.Add(2*time.Hour).Compare(time.Now()) == -1 {
		return false
	} else {
		l.IsBlocked = false
		l.Counter = 0
		return true
	}
}

func (l *Limiter) overLimit() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.Counter >= 10
}

func (l *Limiter) isActive() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return !l.IsBlocked
}

func (l *Limiter) increment() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.Counter > 10 {
		l.IsBlocked = true
		return
	}
	l.Counter++

}

type UserTImeoutChecker struct {
	mu    sync.RWMutex
	users map[string]*Limiter
}

func NewUserTimeoutChecker() *UserTImeoutChecker {
	return &UserTImeoutChecker{
		users: make(map[string]*Limiter),
	}
}
func (utc *UserTImeoutChecker) add(ipAddr string) bool {
	utc.mu.Lock()
	defer utc.mu.Unlock()
	if _, exist := utc.users[ipAddr]; exist {
		return false
	}
	utc.users[ipAddr] = NewLimiter()
	return true
}

func (utc *UserTImeoutChecker) get(ipAddr string) (*Limiter, bool) {
	utc.mu.RLock()
	defer utc.mu.RUnlock()
	if user, valid := utc.users[ipAddr]; valid {
		return user, true
	}
	return nil, false
}
func (utc *UserTImeoutChecker) StartCleaner(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		log.Println("-Doing a Clean up right now")
		for range ticker.C {
			utc.mu.Lock()
			now := time.Now()
			var toDelete []string

			for ip, limiter := range utc.users {
				limiter.mu.Lock()

				if now.Sub(limiter.Start) > 24*time.Hour {
					toDelete = append(toDelete, ip)
					limiter.mu.Unlock()
					continue
				}

				if now.Sub(limiter.Start) > 1*time.Minute {
					limiter.Counter = 0
					limiter.IsBlocked = false
				}

				limiter.mu.Unlock()
			}

			for _, ip := range toDelete {
				delete(utc.users, ip)
			}
			utc.mu.Unlock()
		}
		log.Println("-Finished Cleaning up")
	}()
}
