package dataplane

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

type Candidate struct {
	ID       string
	Priority int
	Dialer   Dialer
}

type Attempt struct {
	PathID   string
	Duration time.Duration
	Err      error
}

type FallbackDialer struct {
	mu         sync.RWMutex
	candidates []Candidate
	onAttempts func([]Attempt)
}

func NewFallbackDialer(candidates []Candidate, onAttempts func([]Attempt)) *FallbackDialer {
	ordered := append([]Candidate(nil), candidates...)
	for left := 0; left < len(ordered); left++ {
		for right := left + 1; right < len(ordered); right++ {
			if ordered[right].Priority < ordered[left].Priority {
				ordered[left], ordered[right] = ordered[right], ordered[left]
			}
		}
	}
	return &FallbackDialer{candidates: ordered, onAttempts: onAttempts}
}

func (f *FallbackDialer) Replace(candidates []Candidate) {
	replacement := NewFallbackDialer(candidates, f.onAttempts)
	f.mu.Lock()
	f.candidates = replacement.candidates
	f.mu.Unlock()
}

func (f *FallbackDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	f.mu.RLock()
	candidates := append([]Candidate(nil), f.candidates...)
	f.mu.RUnlock()
	attempts := make([]Attempt, 0, len(candidates))
	var failures []error
	for _, candidate := range candidates {
		if candidate.Dialer == nil {
			continue
		}
		started := time.Now()
		connection, err := candidate.Dialer.DialContext(ctx, network, address)
		attempts = append(attempts, Attempt{PathID: candidate.ID, Duration: time.Since(started), Err: err})
		if err == nil {
			f.report(attempts)
			return connection, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", candidate.ID, err))
		if ctx.Err() != nil {
			break
		}
	}
	f.report(attempts)
	return nil, errors.Join(failures...)
}

func (f *FallbackDialer) report(attempts []Attempt) {
	if f.onAttempts != nil {
		f.onAttempts(attempts)
	}
}
