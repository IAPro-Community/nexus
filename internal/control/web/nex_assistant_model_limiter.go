package web

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

const (
	nexModelCallWindow         = 10 * time.Minute
	nexModelCallsPerWindow     = 60
	nexModelSessionConcurrency = 2
	nexModelGlobalConcurrency  = 8
	nexModelTrackedSessions    = 4096
)

type nexAssistantModelBucket struct {
	calls    []time.Time
	inFlight int
	lastSeen time.Time
}

// nexAssistantModelLimiter bounds only provider calls. Local snapshot answers,
// validated references, and action proposals remain available when the model
// budget is exhausted.
type nexAssistantModelLimiter struct {
	mu             sync.Mutex
	bySession      map[string]*nexAssistantModelBucket
	globalInFlight int
}

// acquire limits model usage per authenticated session while leaving the
// deterministic Core query path untouched. The key stored in memory is a hash
// so the raw bearer session ID is never retained in limiter state.
func (l *nexAssistantModelLimiter) acquire(sessionID string) (func(), time.Duration, bool) {
	key := "anonymous"
	if sessionID != "" {
		digest := sha256.Sum256([]byte(sessionID))
		key = hex.EncodeToString(digest[:])
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.bySession == nil {
		l.bySession = make(map[string]*nexAssistantModelBucket)
	}

	// Prune expired history and idle buckets before admitting new identities.
	for candidate, bucket := range l.bySession {
		cutoff := now.Add(-nexModelCallWindow)
		firstRecent := 0
		for firstRecent < len(bucket.calls) && !bucket.calls[firstRecent].After(cutoff) {
			firstRecent++
		}
		if firstRecent > 0 {
			bucket.calls = append([]time.Time(nil), bucket.calls[firstRecent:]...)
		}
		if len(bucket.calls) == 0 && bucket.inFlight == 0 && now.Sub(bucket.lastSeen) >= nexModelCallWindow {
			delete(l.bySession, candidate)
		}
	}

	bucket := l.bySession[key]
	if bucket == nil {
		if len(l.bySession) >= nexModelTrackedSessions {
			// Evict the least recently used idle bucket; never evict active work.
			oldestKey := ""
			var oldest time.Time
			for candidate, existing := range l.bySession {
				if existing.inFlight > 0 {
					continue
				}
				if oldestKey == "" || existing.lastSeen.Before(oldest) {
					oldestKey, oldest = candidate, existing.lastSeen
				}
			}
			if oldestKey == "" {
				return nil, 2 * time.Second, false
			}
			delete(l.bySession, oldestKey)
		}
		bucket = &nexAssistantModelBucket{}
		l.bySession[key] = bucket
	}

	if len(bucket.calls) >= nexModelCallsPerWindow {
		retryAfter := bucket.calls[0].Add(nexModelCallWindow).Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		bucket.lastSeen = now
		return nil, retryAfter, false
	}
	if bucket.inFlight >= nexModelSessionConcurrency || l.globalInFlight >= nexModelGlobalConcurrency {
		bucket.lastSeen = now
		return nil, 2 * time.Second, false
	}

	bucket.calls = append(bucket.calls, now)
	bucket.inFlight++
	bucket.lastSeen = now
	l.globalInFlight++

	var once sync.Once
	release := func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			if current := l.bySession[key]; current != nil && current.inFlight > 0 {
				current.inFlight--
				current.lastSeen = time.Now()
			}
			if l.globalInFlight > 0 {
				l.globalInFlight--
			}
		})
	}
	return release, 0, true
}
