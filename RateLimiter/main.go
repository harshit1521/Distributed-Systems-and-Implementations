package main

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
    tokens      float64
    capacity    float64
    lastRefill  time.Time
    refillRate  float64
    mu          sync.Mutex
}

func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
    if capacity <= 0 || refillRate <= 0 {
        panic("capacity and refillRate must be greater than 0")
    }
    return &TokenBucket{
        tokens:     capacity,
        capacity:   capacity,
        lastRefill: time.Now(),
        refillRate: refillRate,
    }
}

func (tb *TokenBucket) refill(now time.Time) {

    elapsed := now.Sub(tb.lastRefill).Seconds()

    if elapsed > 0 {
        tb.tokens = min(tb.capacity, tb.tokens+(elapsed*tb.refillRate))
        tb.lastRefill = now
    }
}

func (tb *TokenBucket) Allow(tokensNeeded float64) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill(time.Now())
	if tb.tokens >= tokensNeeded {
		tb.tokens -= tokensNeeded
		return true
	}
	return false
}

func main() {
	tb := NewTokenBucket(5, 1) // burst of 5, +1 token/sec
	for i := 1; i <= 7; i++ {
		fmt.Printf("req %d: %v\n", i, tb.Allow(1))
	}
}
