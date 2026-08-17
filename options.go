package bpjs

import (
	"net/http"
	"time"

	"github.com/Tnembull/bpjs-go/internal/crypto"
)

// Logger represents a generic logging interface for the SDK.
// Adapters can easily wrap standard slog, zap, zerolog, logrus, or custom loggers.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// NopLogger is a no-operation logger that discards all log messages.
type NopLogger struct{}

func (NopLogger) Debug(string, ...any) {}
func (NopLogger) Info(string, ...any)  {}
func (NopLogger) Warn(string, ...any)  {}
func (NopLogger) Error(string, ...any) {}

// clientOptions holds internal configuration passed through functional options.
type clientOptions struct {
	httpClient       *http.Client
	logger           Logger
	timeout          time.Duration
	maxRetries       int
	retryWaitMin     time.Duration
	retryWaitMax     time.Duration
	clock            crypto.Clock
	signer           crypto.Signer
	vclaimBaseURL    string
	pcareBaseURL     string
	aplicaresBaseURL string
	antreanBaseURL   string
}

func defaultClientOptions() *clientOptions {
	return &clientOptions{
		logger:       NopLogger{},
		timeout:      DefaultTimeout,
		maxRetries:   DefaultMaxRetries,
		retryWaitMin: DefaultRetryWaitMin,
		retryWaitMax: DefaultRetryWaitMax,
		clock:        crypto.NewRealClock(),
		signer:       crypto.NewHMACSigner(),
	}
}

// Option defines a functional configuration option for Client.
type Option func(*clientOptions)

// WithHTTPClient configures a custom *http.Client.
func WithHTTPClient(client *http.Client) Option {
	return func(o *clientOptions) {
		if client != nil {
			o.httpClient = client
		}
	}
}

// WithLogger configures a custom Logger implementation.
func WithLogger(logger Logger) Option {
	return func(o *clientOptions) {
		if logger != nil {
			o.logger = logger
		}
	}
}

// WithTimeout configures the overall HTTP request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(o *clientOptions) {
		if timeout > 0 {
			o.timeout = timeout
		}
	}
}

// WithRetry configures custom retry parameters.
func WithRetry(maxRetries int, waitMin, waitMax time.Duration) Option {
	return func(o *clientOptions) {
		o.maxRetries = maxRetries
		if waitMin > 0 {
			o.retryWaitMin = waitMin
		}
		if waitMax > 0 {
			o.retryWaitMax = waitMax
		}
	}
}

// WithClock injects a custom Clock (useful for deterministic testing of timestamps).
func WithClock(clock crypto.Clock) Option {
	return func(o *clientOptions) {
		if clock != nil {
			o.clock = clock
		}
	}
}

// WithSigner injects a custom Signer (useful for testing or customized signature algorithms).
func WithSigner(signer crypto.Signer) Option {
	return func(o *clientOptions) {
		if signer != nil {
			o.signer = signer
		}
	}
}

// WithVClaimBaseURL overrides the base URL specifically for the VClaim module.
func WithVClaimBaseURL(url string) Option {
	return func(o *clientOptions) {
		o.vclaimBaseURL = url
	}
}

// WithPCareBaseURL overrides the base URL specifically for the PCare module.
func WithPCareBaseURL(url string) Option {
	return func(o *clientOptions) {
		o.pcareBaseURL = url
	}
}

// WithAplicaresBaseURL overrides the base URL specifically for the Aplicares module.
func WithAplicaresBaseURL(url string) Option {
	return func(o *clientOptions) {
		o.aplicaresBaseURL = url
	}
}

// WithAntreanBaseURL overrides the base URL specifically for the Antrean module.
func WithAntreanBaseURL(url string) Option {
	return func(o *clientOptions) {
		o.antreanBaseURL = url
	}
}
