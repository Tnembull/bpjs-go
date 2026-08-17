package bpjs_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/internal/crypto"
)

type customLogger struct {
	logs []string
}

func (l *customLogger) Debug(msg string, args ...any) { l.logs = append(l.logs, msg) }
func (l *customLogger) Info(msg string, args ...any)  { l.logs = append(l.logs, msg) }
func (l *customLogger) Warn(msg string, args ...any)  { l.logs = append(l.logs, msg) }
func (l *customLogger) Error(msg string, args ...any) { l.logs = append(l.logs, msg) }

func TestConfigValidation(t *testing.T) {
	// Missing ConsumerID
	cfg := bpjs.Config{
		SecretKey: "secret",
		UserKey:   "user",
		BaseURL:   "https://api.bpjs.go.id",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error on empty ConsumerID")
	}
	if !errors.Is(err, bpjs.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}

	// Missing SecretKey
	cfg = bpjs.Config{
		ConsumerID: "12345",
		UserKey:    "user",
		BaseURL:    "https://api.bpjs.go.id",
	}
	err = cfg.Validate()
	if err == nil {
		t.Fatal("expected error on empty SecretKey")
	}

	// Missing UserKey
	cfg = bpjs.Config{
		ConsumerID: "12345",
		SecretKey:  "secret",
		BaseURL:    "https://api.bpjs.go.id",
	}
	err = cfg.Validate()
	if err == nil {
		t.Fatal("expected error on empty UserKey")
	}

	// Missing BaseURL
	cfg = bpjs.Config{
		ConsumerID: "12345",
		SecretKey:  "secret",
		UserKey:    "user",
	}
	err = cfg.Validate()
	if err == nil {
		t.Fatal("expected error on empty BaseURL")
	}

	// Valid config
	cfg.BaseURL = "https://api.bpjs.go.id"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestConfigStringMasking(t *testing.T) {
	cfg := bpjs.Config{
		ConsumerID: "12345",
		SecretKey:  "SUPER_SECRET_KEY_12345",
		UserKey:    "USER_KEY_SECRET_67890",
		BaseURL:    "https://api.bpjs.go.id",
	}

	str := cfg.String()

	// Ensure raw secret is not in string output
	if strings.Contains(str, "SUPER_SECRET_KEY_12345") {
		t.Fatal("SecretKey leaked in String()!")
	}
	if strings.Contains(str, "USER_KEY_SECRET_67890") {
		t.Fatal("UserKey leaked in String()!")
	}
	if !strings.Contains(str, "******") {
		t.Fatal("Masked placeholder not present")
	}
}

func TestClientInitialization(t *testing.T) {
	cfg := bpjs.Config{
		ConsumerID: "12345",
		SecretKey:  "secret",
		UserKey:    "user",
		BaseURL:    "https://api.bpjs.go.id",
	}

	mockClock := crypto.NewMockClock(time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC))
	mockSigner := crypto.NewHMACSigner()
	logger := &customLogger{}
	httpClient := &http.Client{Timeout: 10 * time.Second}

	client, err := bpjs.New(
		cfg,
		bpjs.WithHTTPClient(httpClient),
		bpjs.WithLogger(logger),
		bpjs.WithTimeout(15*time.Second),
		bpjs.WithRetry(5, 100*time.Millisecond, 1*time.Second),
		bpjs.WithClock(mockClock),
		bpjs.WithSigner(mockSigner),
		bpjs.WithVClaimBaseURL("https://vclaim.api.bpjs.go.id"),
		bpjs.WithPCareBaseURL("https://pcare.api.bpjs.go.id"),
		bpjs.WithAplicaresBaseURL("https://aplicares.api.bpjs.go.id"),
		bpjs.WithAntreanBaseURL("https://antrean.api.bpjs.go.id"),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	if client.VClaim == nil {
		t.Fatal("VClaim service should not be nil")
	}
	if client.PCare == nil {
		t.Fatal("PCare service should not be nil")
	}
	if client.Aplicares == nil {
		t.Fatal("Aplicares service should not be nil")
	}
	if client.Antrean == nil {
		t.Fatal("Antrean service should not be nil")
	}

	// Test NopLogger
	nop := bpjs.NopLogger{}
	nop.Debug("test")
	nop.Info("test")
	nop.Warn("test")
	nop.Error("test")

	// Test Do method error guidance
	if err := client.Do(nil, "GET", "/", nil, nil); err == nil {
		t.Fatal("expected error on raw Do")
	}
}

func TestAPIErrorIs(t *testing.T) {
	errRateLimit := &bpjs.APIError{StatusCode: 429, Code: "429", Message: "Limit reached"}
	if !errors.Is(errRateLimit, bpjs.ErrRateLimit) {
		t.Fatal("expected errors.Is(errRateLimit, ErrRateLimit) to be true")
	}

	errAuth := &bpjs.APIError{StatusCode: 401, Code: "401", Message: "Invalid signature"}
	if !errors.Is(errAuth, bpjs.ErrAuthentication) {
		t.Fatal("expected errors.Is(errAuth, ErrAuthentication) to be true")
	}

	errForbidden := &bpjs.APIError{StatusCode: 403, Code: "403", Message: "Forbidden"}
	if !errors.Is(errForbidden, bpjs.ErrAuthorization) {
		t.Fatal("expected errors.Is(errForbidden, ErrAuthorization) to be true")
	}

	errNotFound := &bpjs.APIError{StatusCode: 404, Code: "404", Message: "Not found"}
	if !errors.Is(errNotFound, bpjs.ErrNotFound) {
		t.Fatal("expected errors.Is(errNotFound, ErrNotFound) to be true")
	}

	errTimeout := &bpjs.APIError{StatusCode: 504, Message: "Gateway timeout"}
	if !errors.Is(errTimeout, bpjs.ErrTimeout) {
		t.Fatal("expected errors.Is(errTimeout, ErrTimeout) to be true")
	}

	apiErrFormatted := &bpjs.APIError{StatusCode: 500, Code: "500", Message: "Internal Server Error", RequestID: "req-1"}
	if !strings.Contains(apiErrFormatted.Error(), "req-1") {
		t.Fatalf("expected request ID in error string, got %s", apiErrFormatted.Error())
	}

	// ConfigurationError
	cfgErr := &bpjs.ConfigurationError{Field: "BaseURL", Message: "cannot be empty"}
	if !errors.Is(cfgErr, bpjs.ErrInvalidConfig) {
		t.Fatal("expected errors.Is(cfgErr, ErrInvalidConfig) to be true")
	}

	// CryptoError
	cryptoErr := &bpjs.CryptoError{Op: "decrypt", Err: errors.New("invalid key")}
	if !errors.Is(cryptoErr, bpjs.ErrCrypto) {
		t.Fatal("expected errors.Is(cryptoErr, ErrCrypto) to be true")
	}

	// ValidationError
	valErr := &bpjs.ValidationError{Field: "NIK", Message: "must be 16 digits"}
	if !errors.Is(valErr, bpjs.ErrValidation) {
		t.Fatal("expected errors.Is(valErr, ErrValidation) to be true")
	}
}
