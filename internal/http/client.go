package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Tnembull/bpjs-go/common"
	"github.com/Tnembull/bpjs-go/internal/crypto"
	"github.com/Tnembull/bpjs-go/internal/middleware"
)

// Client executes HTTP requests against BPJS Web Services.
type Client struct {
	httpClient  *http.Client
	baseURL     string
	consumerID  string
	secretKey   string
	userKey     string
	signer      crypto.Signer
	clock       crypto.Clock
	logger      middleware.Loggable
	retryPolicy RetryPolicy
	userAgent   string
}

// ClientParams contains parameters required to initialize Client.
type ClientParams struct {
	HTTPClient  *http.Client
	BaseURL     string
	ConsumerID  string
	SecretKey   string
	UserKey     string
	Signer      crypto.Signer
	Clock       crypto.Clock
	Logger      middleware.Loggable
	RetryPolicy RetryPolicy
	UserAgent   string
}

// NewClient creates a new thread-safe HTTP Client instance.
func NewClient(params ClientParams) *Client {
	httpClient := params.HTTPClient
	if httpClient == nil {
		httpClient = NewHTTPClient(30 * time.Second)
	}
	signer := params.Signer
	if signer == nil {
		signer = crypto.NewHMACSigner()
	}
	clock := params.Clock
	if clock == nil {
		clock = crypto.NewRealClock()
	}

	return &Client{
		httpClient:  httpClient,
		baseURL:     params.BaseURL,
		consumerID:  params.ConsumerID,
		secretKey:   params.SecretKey,
		userKey:     params.UserKey,
		signer:      signer,
		clock:       clock,
		logger:      params.Logger,
		retryPolicy: params.RetryPolicy,
		userAgent:   params.UserAgent,
	}
}

// Do executes a request, runs retry policy for transient failures, and decrypts response into target.
func (c *Client) Do(
	ctx context.Context,
	method, path string,
	body any,
	target any,
) (*common.MetaData, error) {
	reqID := middleware.RequestIDFromContext(ctx)

	var lastErr error
	var lastMeta *common.MetaData
	maxAttempts := c.retryPolicy.MaxRetries + 1
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		req, timestamp, err := BuildRequest(ctx, RequestConfig{
			BaseURL:    c.baseURL,
			Path:       path,
			Method:     method,
			Body:       body,
			ConsumerID: c.consumerID,
			SecretKey:  c.secretKey,
			UserKey:    c.userKey,
			Signer:     c.signer,
			Clock:      c.clock,
			UserAgent:  c.userAgent,
		})
		if err != nil {
			return nil, fmt.Errorf("build request: %w", err)
		}

		start := time.Now()
		middleware.LogRequest(c.logger, req, reqID)

		resp, err := c.httpClient.Do(req)
		duration := time.Since(start)

		if err != nil {
			middleware.LogResponse(c.logger, reqID, 0, duration, err)
			lastErr = err

			if attempt < maxAttempts && c.retryPolicy.IsRetryable(ctx, nil, err) {
				backoff := c.retryPolicy.BackoffDuration(attempt)
				select {
				case <-time.After(backoff):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return nil, err
		}

		middleware.LogResponse(c.logger, reqID, resp.StatusCode, duration, nil)

		meta, parseErr := ParseResponse(resp, c.consumerID, c.secretKey, timestamp, reqID, target)
		lastMeta = meta

		if parseErr != nil {
			lastErr = parseErr
			// If transient server error and retries remaining
			if attempt < maxAttempts && c.retryPolicy.IsRetryable(ctx, resp, parseErr) {
				backoff := c.retryPolicy.BackoffDuration(attempt)
				select {
				case <-time.After(backoff):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return meta, parseErr
		}

		return meta, nil
	}

	if lastErr != nil {
		return lastMeta, lastErr
	}
	return lastMeta, errors.New("request failed after retries")
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, path string, target any) (*common.MetaData, error) {
	return c.Do(ctx, http.MethodGet, path, nil, target)
}

// Post performs a POST request.
func (c *Client) Post(ctx context.Context, path string, body any, target any) (*common.MetaData, error) {
	return c.Do(ctx, http.MethodPost, path, body, target)
}

// Put performs a PUT request.
func (c *Client) Put(ctx context.Context, path string, body any, target any) (*common.MetaData, error) {
	return c.Do(ctx, http.MethodPut, path, body, target)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string, body any, target any) (*common.MetaData, error) {
	return c.Do(ctx, http.MethodDelete, path, body, target)
}
