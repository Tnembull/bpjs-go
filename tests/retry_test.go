package tests

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/internal/testutil"
)

func TestRetryMechanism(t *testing.T) {
	consID := "55555"
	secretKey := "retrysecret"
	userKey := "retryuser"

	var attempts int32

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt32(&attempts, 1)
		timestamp := r.Header.Get("X-timestamp")

		// Fail first 2 attempts with HTTP 503, succeed on 3rd attempt
		if current < 3 {
			http.Error(w, `{"metaData":{"code":"503","message":"Service Unavailable"}}`, http.StatusServiceUnavailable)
			return
		}

		jsonPayload := `{"peserta":{"nik":"3201010101010001","nama":"RETRY SUCCESS"}}`
		testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
	})

	client, err := bpjs.New(
		bpjs.Config{
			ConsumerID: consID,
			SecretKey:  secretKey,
			UserKey:    userKey,
			BaseURL:    mockServer.URL,
		},
		bpjs.WithRetry(3, 50*time.Millisecond, 200*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()
	res, err := client.VClaim.Peserta.ByNIK(ctx, "3201010101010001", "2026-08-16")
	if err != nil {
		t.Fatalf("expected success after retries, got err: %v", err)
	}
	if res.Peserta.Nama != "RETRY SUCCESS" {
		t.Fatalf("expected 'RETRY SUCCESS', got %s", res.Peserta.Nama)
	}
	if atomic.LoadInt32(&attempts) != 3 {
		t.Fatalf("expected 3 attempts, got %d", atomic.LoadInt32(&attempts))
	}
}

func TestContextCancellation(t *testing.T) {
	consID := "66666"
	secretKey := "timeoutsecret"
	userKey := "timeoutuser"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	client, err := bpjs.New(bpjs.Config{
		ConsumerID: consID,
		SecretKey:  secretKey,
		UserKey:    userKey,
		BaseURL:    mockServer.URL,
	})
	if err != nil {
		t.Fatalf("failed to init client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err = client.VClaim.Peserta.ByNIK(ctx, "3201010101010001", "2026-08-16")
	if err == nil {
		t.Fatal("expected context deadline exceeded error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Logf("got error: %v (expected context.DeadlineExceeded)", err)
	}
}
