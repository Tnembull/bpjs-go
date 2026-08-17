package bpjs

import (
	"fmt"
	"strings"
	"time"
)

const (
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the default number of retries for transient errors.
	DefaultMaxRetries = 3
	// DefaultRetryWaitMin is the minimum retry backoff duration.
	DefaultRetryWaitMin = 500 * time.Millisecond
	// DefaultRetryWaitMax is the maximum retry backoff duration.
	DefaultRetryWaitMax = 3 * time.Second
)

// Config holds the configuration credentials and options for the BPJS SDK client.
type Config struct {
	// ConsumerID is the Cons ID provided by BPJS.
	ConsumerID string

	// SecretKey is the Secret Key provided by BPJS.
	SecretKey string

	// UserKey is the User Key / header key provided by BPJS.
	UserKey string

	// BaseURL is the root API endpoint for BPJS Web Service.
	BaseURL string

	// Timeout specifies the maximum duration for HTTP requests.
	// If 0, DefaultTimeout (30s) is used.
	Timeout time.Duration

	// MaxRetries specifies maximum retry attempts for transient failures (e.g. 5xx, 429, network).
	// If 0, default is applied. Set to -1 to disable retries.
	MaxRetries int

	// RetryWaitMin is the minimum duration to wait before retry.
	RetryWaitMin time.Duration

	// RetryWaitMax is the maximum duration to wait before retry.
	RetryWaitMax time.Duration
}

// Validate checks the configuration for required fields.
func (c Config) Validate() error {
	if strings.TrimSpace(c.ConsumerID) == "" {
		return &ConfigurationError{Field: "ConsumerID", Message: "cannot be empty"}
	}
	if strings.TrimSpace(c.SecretKey) == "" {
		return &ConfigurationError{Field: "SecretKey", Message: "cannot be empty"}
	}
	if strings.TrimSpace(c.UserKey) == "" {
		return &ConfigurationError{Field: "UserKey", Message: "cannot be empty"}
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		return &ConfigurationError{Field: "BaseURL", Message: "cannot be empty"}
	}
	return nil
}

// String implements fmt.Stringer to ensure credentials are NEVER exposed in logs or format specifiers.
func (c Config) String() string {
	maskedSecret := "******"
	if len(c.SecretKey) > 4 {
		maskedSecret = c.SecretKey[:2] + "******" + c.SecretKey[len(c.SecretKey)-2:]
	}
	maskedUserKey := "******"
	if len(c.UserKey) > 4 {
		maskedUserKey = c.UserKey[:2] + "******" + c.UserKey[len(c.UserKey)-2:]
	}
	return fmt.Sprintf("Config{ConsumerID: %s, SecretKey: %s, UserKey: %s, BaseURL: %s, Timeout: %v}",
		c.ConsumerID, maskedSecret, maskedUserKey, c.BaseURL, c.Timeout)
}
