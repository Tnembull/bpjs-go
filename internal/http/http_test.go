package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go/internal/crypto"
	internalhttp "github.com/Tnembull/bpjs-go/internal/http"
)

func TestTransportAndClient(t *testing.T) {
	tr := internalhttp.DefaultTransport()
	if tr == nil {
		t.Fatal("expected non-nil default transport")
	}

	cli := internalhttp.NewHTTPClient(10 * time.Second)
	if cli == nil || cli.Timeout != 10*time.Second {
		t.Fatalf("expected 10s timeout client, got %v", cli)
	}

	cliZero := internalhttp.NewHTTPClient(0)
	if cliZero.Timeout != 30*time.Second {
		t.Fatalf("expected 30s default timeout, got %v", cliZero.Timeout)
	}
}

func TestRetryPolicy(t *testing.T) {
	policy := internalhttp.DefaultRetryPolicy()
	if policy.MaxRetries != 3 {
		t.Fatalf("expected 3 max retries, got %d", policy.MaxRetries)
	}

	ctx := context.Background()
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()

	// Cancelled context should never retry
	if policy.IsRetryable(cancelledCtx, nil, nil) {
		t.Fatal("cancelled context should not be retryable")
	}

	// 500 status code should be retryable
	resp500 := &http.Response{StatusCode: http.StatusInternalServerError}
	if !policy.IsRetryable(ctx, resp500, nil) {
		t.Fatal("500 status should be retryable")
	}

	// 429 status code should be retryable
	resp429 := &http.Response{StatusCode: http.StatusTooManyRequests}
	if !policy.IsRetryable(ctx, resp429, nil) {
		t.Fatal("429 status should be retryable")
	}

	// 404 status code should NOT be retryable
	resp404 := &http.Response{StatusCode: http.StatusNotFound}
	if policy.IsRetryable(ctx, resp404, nil) {
		t.Fatal("404 status should not be retryable")
	}

	// Backoff calculation with jitter
	b0 := policy.BackoffDuration(0)
	if b0 < policy.WaitMin {
		t.Fatalf("expected backoff >= waitMin, got %v", b0)
	}
	b3 := policy.BackoffDuration(3)
	if b3 < policy.WaitMin || b3 > policy.WaitMax {
		t.Fatalf("backoff duration out of bounds: %v", b3)
	}
}

func TestBuildRequest(t *testing.T) {
	ctx := context.Background()
	req, timestamp, err := internalhttp.BuildRequest(ctx, internalhttp.RequestConfig{
		BaseURL:     "https://api.bpjs.go.id",
		Path:        "test/endpoint",
		Method:      http.MethodPost,
		Body:        map[string]string{"foo": "bar"},
		ConsumerID:  "12345",
		SecretKey:   "secret",
		UserKey:     "userkey",
		Clock:       crypto.NewRealClock(),
		Signer:      crypto.NewHMACSigner(),
		UserAgent:   "bpjs-go/1.0",
		ContentType: "application/json",
	})
	if err != nil {
		t.Fatalf("BuildRequest failed: %v", err)
	}
	if timestamp == "" {
		t.Fatal("expected timestamp")
	}
	if req.Header.Get("X-cons-id") != "12345" {
		t.Fatalf("expected X-cons-id header, got %s", req.Header.Get("X-cons-id"))
	}
	if req.Header.Get("User-Agent") != "bpjs-go/1.0" {
		t.Fatalf("expected User-Agent header, got %s", req.Header.Get("User-Agent"))
	}
}

func TestHTTPClientPut(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "invalid method", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"metaData":{"code":"200","message":"Updated"},"response":null}`))
	}))
	defer ts.Close()

	cli := internalhttp.NewClient(internalhttp.ClientParams{
		BaseURL:    ts.URL,
		ConsumerID: "12345",
		SecretKey:  "secret",
		UserKey:    "userkey",
	})

	meta, err := cli.Put(context.Background(), "test/update", map[string]string{"key": "val"}, nil)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if meta.Code != "200" {
		t.Fatalf("expected code 200, got %s", meta.Code)
	}
}
