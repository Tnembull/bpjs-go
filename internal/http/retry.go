package http

import (
	"context"
	"errors"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"syscall"
	"time"
)

// RetryPolicy defines the rules for retrying transient HTTP failures.
type RetryPolicy struct {
	MaxRetries int
	WaitMin    time.Duration
	WaitMax    time.Duration
}

// DefaultRetryPolicy returns standard retry settings.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries: 3,
		WaitMin:    500 * time.Millisecond,
		WaitMax:    3 * time.Second,
	}
}

// IsRetryable determines if an HTTP failure is safe and transient to retry.
func (p RetryPolicy) IsRetryable(ctx context.Context, resp *http.Response, err error) bool {
	if ctx.Err() != nil {
		return false
	}

	if resp != nil {
		switch resp.StatusCode {
		case http.StatusTooManyRequests, // 429
			http.StatusInternalServerError, // 500
			http.StatusBadGateway,          // 502
			http.StatusServiceUnavailable,  // 503
			http.StatusGatewayTimeout:      // 504
			return true
		}
		// If HTTP status is 2xx, 4xx (e.g. 400, 401, 403, 404), do not retry
		if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			return false
		}
	}

	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) {
			return true
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return true
		}
		if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET) {
			return true
		}
	}

	return false
}

// BackoffDuration calculates exponential backoff with full jitter.
func (p RetryPolicy) BackoffDuration(attempt int) time.Duration {
	if attempt <= 0 {
		return p.WaitMin
	}

	// Exponential factor: 2^(attempt-1)
	factor := math.Pow(2, float64(attempt-1))
	backoff := float64(p.WaitMin) * factor

	if backoff > float64(p.WaitMax) {
		backoff = float64(p.WaitMax)
	}

	// Add full jitter [0, backoff]
	jitter := rand.Float64() * backoff
	duration := time.Duration(jitter)
	if duration < p.WaitMin {
		duration = p.WaitMin
	}
	return duration
}
