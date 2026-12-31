package Limiter

import (
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	now := time.Now()
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }

	for i := range 3 {
		if ok, _ := l.Allow("a"); ok != (i < 2) {
			t.Errorf("request %d: allowed = %v", i+1, ok)
		}
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Error("keys should not share a limit")
	}

	now = now.Add(45 * time.Second)
	if ok, wait := l.Allow("a"); ok || wait != 15*time.Second {
		t.Errorf("got %v, wait %v", ok, wait)
	}
	now = now.Add(15 * time.Second)
	l.clean()
	if len(l.users) != 0 {
		t.Error("expired windows should be removed")
	}
	if ok, _ := l.Allow("a"); !ok {
		t.Error("limit should reset after the window")
	}
}
