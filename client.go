package bpjs

import (
	"fmt"

	"github.com/Tnembull/bpjs-go/antrean"
	"github.com/Tnembull/bpjs-go/aplicares"
	internalhttp "github.com/Tnembull/bpjs-go/internal/http"
	"github.com/Tnembull/bpjs-go/pcare"
	"github.com/Tnembull/bpjs-go/vclaim"
)

// Client is the primary entry point for all BPJS Web Services.
// It is completely thread-safe and supports multi-credential concurrent usage.
type Client struct {
	// VClaim provides access to BPJS VClaim (RS) services.
	VClaim *vclaim.Client

	// PCare provides access to BPJS PCare (FKTP / Puskesmas / Klinik) services.
	PCare *pcare.Client

	// Aplicares provides access to BPJS Aplicares (Ketersediaan Kamar) services.
	Aplicares *aplicares.Client

	// Antrean provides access to BPJS Antrean RS services.
	Antrean *antrean.Client

	// internal HTTP client
	http *internalhttp.Client
}

// New creates and initializes a new BPJS Client instance with validation and functional options.
func New(cfg Config, options ...Option) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	opts := defaultClientOptions()
	for _, opt := range options {
		if opt != nil {
			opt(opts)
		}
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = opts.timeout
	}

	retryPolicy := internalhttp.RetryPolicy{
		MaxRetries: opts.maxRetries,
		WaitMin:    opts.retryWaitMin,
		WaitMax:    opts.retryWaitMax,
	}
	if cfg.MaxRetries != 0 {
		retryPolicy.MaxRetries = cfg.MaxRetries
	}
	if cfg.RetryWaitMin > 0 {
		retryPolicy.WaitMin = cfg.RetryWaitMin
	}
	if cfg.RetryWaitMax > 0 {
		retryPolicy.WaitMax = cfg.RetryWaitMax
	}

	createServiceClient := func(baseURL string) *internalhttp.Client {
		if baseURL == "" {
			baseURL = cfg.BaseURL
		}
		return internalhttp.NewClient(internalhttp.ClientParams{
			HTTPClient:  opts.httpClient,
			BaseURL:     baseURL,
			ConsumerID:  cfg.ConsumerID,
			SecretKey:   cfg.SecretKey,
			UserKey:     cfg.UserKey,
			Signer:      opts.signer,
			Clock:       opts.clock,
			Logger:      opts.logger,
			RetryPolicy: retryPolicy,
			UserAgent:   UserAgent(),
		})
	}

	vclaimHTTP := createServiceClient(opts.vclaimBaseURL)
	pcareHTTP := createServiceClient(opts.pcareBaseURL)
	aplicaresHTTP := createServiceClient(opts.aplicaresBaseURL)
	antreanHTTP := createServiceClient(opts.antreanBaseURL)
	defaultHTTP := createServiceClient(cfg.BaseURL)

	return &Client{
		VClaim:    vclaim.New(vclaimHTTP),
		PCare:     pcare.New(pcareHTTP),
		Aplicares: aplicares.New(aplicaresHTTP),
		Antrean:   antrean.New(antreanHTTP),
		http:      defaultHTTP,
	}, nil
}

// Do executes a raw authenticated request against the BPJS Web Service.
func (c *Client) Do(ctx any, method, path string, body any, target any) error {
	return fmt.Errorf("use modular services (e.g. client.VClaim, client.PCare)")
}
