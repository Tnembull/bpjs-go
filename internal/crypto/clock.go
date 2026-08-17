package crypto

import (
	"fmt"
	"sync"
	"time"
)

// Clock provides time abstraction for deterministic testing.
type Clock interface {
	Now() time.Time
	Timestamp() string
}

// RealClock uses the system's actual time in UTC.
type RealClock struct{}

// NewRealClock returns a new Clock backed by system time.
func NewRealClock() *RealClock {
	return &RealClock{}
}

// Now returns the current UTC time.
func (r *RealClock) Now() time.Time {
	return time.Now().UTC()
}

// Timestamp returns current UTC time as Unix epoch seconds string.
func (r *RealClock) Timestamp() string {
	return fmt.Sprintf("%d", r.Now().Unix())
}

// MockClock provides a controllable clock for testing.
type MockClock struct {
	mu  sync.RWMutex
	now time.Time
}

// NewMockClock creates a mock clock initialized to a specific time.
func NewMockClock(t time.Time) *MockClock {
	return &MockClock{now: t.UTC()}
}

// Now returns the stored mock time.
func (m *MockClock) Now() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.now
}

// Timestamp returns the stored mock time as Unix epoch seconds string.
func (m *MockClock) Timestamp() string {
	return fmt.Sprintf("%d", m.Now().Unix())
}

// Set updates the mock time.
func (m *MockClock) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = t.UTC()
}

// Advance moves mock time forward by duration d.
func (m *MockClock) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(d)
}
