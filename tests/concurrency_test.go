package tests

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/internal/testutil"
)

func TestConcurrentMultiClientUsage(t *testing.T) {
	// Setup 3 distinct clinics / credentials to test multi-tenancy without global state
	clinics := []struct {
		consID    string
		secretKey string
		userKey   string
	}{
		{"10001", "secretClinicA", "userKeyA"},
		{"10002", "secretClinicB", "userKeyB"},
		{"10003", "secretClinicC", "userKeyC"},
	}

	var clients []*bpjs.Client

	for _, c := range clinics {
		consID := c.consID
		secretKey := c.secretKey
		userKey := c.userKey

		server := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
			timestamp := r.Header.Get("X-timestamp")
			jsonPayload := fmt.Sprintf(`{"peserta":{"nik":"3201010101010001","nama":"Pasien %s"}}`, consID)
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		})

		cli, err := bpjs.New(bpjs.Config{
			ConsumerID: consID,
			SecretKey:  secretKey,
			UserKey:    userKey,
			BaseURL:    server.URL,
			Timeout:    5 * time.Second,
		})
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		clients = append(clients, cli)
	}

	// Concurrently query each client from multiple goroutines
	var wg sync.WaitGroup
	workers := 10
	iterations := 20

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			cli := clients[workerID%len(clients)]
			ctx := context.Background()

			for j := 0; j < iterations; j++ {
				res, err := cli.VClaim.Peserta.ByNIK(ctx, "3201010101010001", "2026-08-16")
				if err != nil {
					t.Errorf("worker %d failed: %v", workerID, err)
					return
				}
				if res.Peserta.Nama == "" {
					t.Errorf("worker %d empty name", workerID)
					return
				}
			}
		}(i)
	}

	wg.Wait()
}
