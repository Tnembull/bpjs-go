package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/antrean"
	"github.com/Tnembull/bpjs-go/internal/testutil"
)

func TestAntrean(t *testing.T) {
	consID := "44444"
	secretKey := "antreansecret"
	userKey := "antreanuser"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/antrean/add":
			jsonPayload := `{"nomorkartu":"0001234567890","nama":"BUDI SANTOSO","kodebooking":"BOOK12345","nomorantrean":"A-10","angkaantrean":10}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/antrean/batal":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"cancelled"}`)
		case "/antrean/updatewaktu":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"ok"}`)
		case "/antrean/status/INT/123/2026-08-16/08:00-12:00":
			jsonPayload := `{"namapoli":"PENYAKIT DALAM","namadokter":"dr. Ahmad","totalantrean":25,"sisaantrean":5,"antreanpanggil":"A-20"}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/antrean/pendaftaran/kdkunjungan/BOOK12345":
			jsonPayload := `{"namapoli":"PENYAKIT DALAM","sisaantrean":4}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		default:
			testutil.WriteErrorResponse(w, http.StatusNotFound, "404", "Not Found")
		}
	})

	client, err := bpjs.New(bpjs.Config{
		ConsumerID: consID,
		SecretKey:  secretKey,
		UserKey:    userKey,
		BaseURL:    mockServer.URL,
	})
	if err != nil {
		t.Fatalf("failed to init antrean client: %v", err)
	}

	ctx := context.Background()

	// 1. Add booking
	bookRes, err := client.Antrean.Pendaftaran.Booking(ctx, antrean.BookingRequest{
		KodeBooking:    "BOOK12345",
		JenisPasien:    "JKN",
		NomorKartu:     "0001234567890",
		TanggalPeriksa: "2026-08-16",
	})
	if err != nil {
		t.Fatalf("Antrean Booking failed: %v", err)
	}
	if bookRes.KodeBooking != "BOOK12345" {
		t.Fatalf("expected BOOK12345, got %s", bookRes.KodeBooking)
	}

	// 2. Batal booking
	err = client.Antrean.Pendaftaran.Batal(ctx, antrean.BatalAntreanRequest{
		KodeBooking: "BOOK12345",
		Keterangan:  "Pasien berhalangan hadir",
	})
	if err != nil {
		t.Fatalf("Antrean Batal failed: %v", err)
	}

	// 3. Update Waktu Task ID 3
	err = client.Antrean.Waktu.Update(ctx, antrean.UpdateWaktuRequest{
		KodeBooking: "BOOK12345",
		TaskID:      3,
		Waktu:       1786881600000,
	})
	if err != nil {
		t.Fatalf("Antrean Update Waktu failed: %v", err)
	}

	// 4. Status Antrean
	statusRes, err := client.Antrean.Antrean.Status(ctx, "INT", "123", "2026-08-16", "08:00-12:00")
	if err != nil {
		t.Fatalf("Antrean Status failed: %v", err)
	}
	if statusRes.SisaAntrean != 5 {
		t.Fatalf("expected sisaantrean 5, got %d", statusRes.SisaAntrean)
	}

	// 5. Sisa Antrean by KodeBooking
	sisaRes, err := client.Antrean.Antrean.Sisa(ctx, "BOOK12345")
	if err != nil || sisaRes.SisaAntrean != 4 {
		t.Fatalf("Antrean Sisa failed: %v", err)
	}
}
