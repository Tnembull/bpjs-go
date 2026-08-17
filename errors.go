package bpjs

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidConfig is returned when configuration validation fails.
	ErrInvalidConfig = errors.New("bpjs: invalid configuration")
	// ErrAuthentication is returned when BPJS rejects authentication (401 or invalid signature).
	ErrAuthentication = errors.New("bpjs: authentication failed")
	// ErrAuthorization is returned when BPJS rejects authorization (403 forbidden).
	ErrAuthorization = errors.New("bpjs: authorization failed")
	// ErrValidation is returned when request parameters are invalid.
	ErrValidation = errors.New("bpjs: validation error")
	// ErrRateLimit is returned when request is rate limited (429).
	ErrRateLimit = errors.New("bpjs: rate limit exceeded")
	// ErrTimeout is returned when request times out.
	ErrTimeout = errors.New("bpjs: request timed out")
	// ErrNetwork is returned for network-level failures.
	ErrNetwork = errors.New("bpjs: network error")
	// ErrCrypto is returned when encryption, decryption, or decompression fails.
	ErrCrypto = errors.New("bpjs: cryptographic error")
	// ErrDecode is returned when response unmarshaling fails.
	ErrDecode = errors.New("bpjs: response decode error")
	// ErrNotFound is returned when requested resource is not found (404 or BPJS code 404/not found).
	ErrNotFound = errors.New("bpjs: resource not found")
)

// APIError represents an error returned by the BPJS Web Service or HTTP transport.
type APIError struct {
	StatusCode int    `json:"status_code,omitempty"`
	Code       string `json:"code,omitempty"`
	Message    string `json:"message,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
	Err        error  `json:"-"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" && e.Err != nil {
		msg = e.Err.Error()
	}
	if e.Code != "" && e.RequestID != "" {
		return fmt.Sprintf("bpjs: API error (status=%d, code=%s, request_id=%s): %s", e.StatusCode, e.Code, e.RequestID, msg)
	}
	if e.Code != "" {
		return fmt.Sprintf("bpjs: API error (status=%d, code=%s): %s", e.StatusCode, e.Code, msg)
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("bpjs: HTTP error (status=%d): %s", e.StatusCode, msg)
	}
	return fmt.Sprintf("bpjs: %s", msg)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

// Is enables errors.Is matching for APIError.
func (e *APIError) Is(target error) bool {
	if target == nil {
		return false
	}
	if target == ErrRateLimit && (e.StatusCode == 429 || e.Code == "429") {
		return true
	}
	if target == ErrAuthentication && (e.StatusCode == 401 || e.Code == "401") {
		return true
	}
	if target == ErrAuthorization && (e.StatusCode == 403 || e.Code == "403") {
		return true
	}
	if target == ErrNotFound && (e.StatusCode == 404 || e.Code == "404") {
		return true
	}
	if target == ErrTimeout && (e.StatusCode == 408 || e.StatusCode == 504) {
		return true
	}
	return false
}

// ConfigurationError represents invalid or missing configuration parameters.
type ConfigurationError struct {
	Field   string
	Message string
}

func (e *ConfigurationError) Error() string {
	return fmt.Sprintf("bpjs: invalid configuration for '%s': %s", e.Field, e.Message)
}

func (e *ConfigurationError) Unwrap() error {
	return ErrInvalidConfig
}

func (e *ConfigurationError) Is(target error) bool {
	return target == ErrInvalidConfig
}

// CryptoError represents an encryption, decryption, or decompression error.
type CryptoError struct {
	Op  string
	Err error
}

func (e *CryptoError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("bpjs crypto [%s]: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("bpjs crypto [%s] failed", e.Op)
}

func (e *CryptoError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrCrypto
}

func (e *CryptoError) Is(target error) bool {
	return target == ErrCrypto
}

// ValidationError represents an input parameter validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("bpjs validation failed for field '%s': %s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}
