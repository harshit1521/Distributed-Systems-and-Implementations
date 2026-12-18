package main

import "time"

type TokenBucket struct {
    size       int
    capacity   int
    expiry     time.Duration
    createdAt  time.Time
}

func NewTokenBucket(size int, expiry time.Duration) *TokenBucket {
    return &TokenBucket{
        size:      size,
        capacity:  size,
        expiry:    expiry,
        createdAt: time.Now(),
    }
}

func (tb *TokenBucket) CheckTokens() bool {

    // Check if bucket has expired
    if time.Since(tb.createdAt) >= tb.expiry {
        tb.size = tb.capacity
        tb.createdAt = time.Now()
    }

    // Check token availability
    if tb.size > 0 {
        tb.size--
        return true
    }

    return false
}

