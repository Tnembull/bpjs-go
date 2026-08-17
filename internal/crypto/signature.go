package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

var (
	// ErrEmptyCredentials is returned when signature generation is attempted with empty parameters.
	ErrEmptyCredentials = errors.New("crypto: consumerID, timestamp, and secretKey must not be empty")
)

// Signer generates BPJS-compliant HMAC-SHA256 signatures.
type Signer interface {
	Sign(consumerID, timestamp, secretKey string) (string, error)
}

// HMACSigner is the default HMAC-SHA256 implementation of Signer.
type HMACSigner struct{}

// NewHMACSigner returns a new default HMAC-SHA256 signer.
func NewHMACSigner() *HMACSigner {
	return &HMACSigner{}
}

// Sign calculates the BPJS HMAC-SHA256 signature for the given credentials and timestamp.
// Signature = Base64(HMAC-SHA256(ConsumerID + "&" + Timestamp, SecretKey))
func (s *HMACSigner) Sign(consumerID, timestamp, secretKey string) (string, error) {
	if strings.TrimSpace(consumerID) == "" || strings.TrimSpace(timestamp) == "" || strings.TrimSpace(secretKey) == "" {
		return "", ErrEmptyCredentials
	}

	data := consumerID + "&" + timestamp
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(data))
	signatureBytes := mac.Sum(nil)

	return base64.StdEncoding.EncodeToString(signatureBytes), nil
}
