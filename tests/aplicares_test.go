package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/aplicares"
	"github.com/Tnembull/bpjs-go/internal/testutil"
)

func TestAplicaresKamar(t *testing.T) {
	consID := "33333"
	secretKey := "aplicaressecret"
	userKey := "aplicaresuser"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/rest/kamar/read/0123R001/1/10":
			jsonPayload := `{"list":[{"kodekelas":"VIP","koderuang":"VIP-01","namaruang":"Anggrek VIP","kapasitas":5,"tersedia":2}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/rest/kamar/create/0123R001":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"created"}`)
		case "/rest/kamar/update/0123R001":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"updated"}`)
		case "/rest/kamar/delete/0123R001":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"deleted"}`)
		case "/rest/ref/kelas":
			jsonPayload := `{"list":[{"kodekelas":"VIP","namakelas":"VIP"}]}`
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
		t.Fatalf("failed to init aplicares client: %v", err)
	}

	ctx := context.Background()

	// 1. List Kamar
	kamarList, err := client.Aplicares.Kamar.List(ctx, "0123R001", 1, 10)
	if err != nil {
		t.Fatalf("Aplicares List Kamar failed: %v", err)
	}
	if len(kamarList) != 1 || kamarList[0].KodeKelas != "VIP" {
		t.Fatalf("expected VIP room, got %+v", kamarList)
	}

	// 2. Create Kamar
	err = client.Aplicares.Kamar.Create(ctx, "0123R001", aplicares.KamarRequest{
		KodeKelas: "VIP",
		KodeRuang: "VIP-02",
		NamaRuang: "Melati VIP",
		Kapasitas: 4,
		Tersedia:  3,
	})
	if err != nil {
		t.Fatalf("Aplicares Create Kamar failed: %v", err)
	}

	// 3. Update Kamar
	err = client.Aplicares.Kamar.Update(ctx, "0123R001", aplicares.KamarRequest{
		KodeKelas: "VIP",
		KodeRuang: "VIP-02",
		NamaRuang: "Melati VIP",
		Kapasitas: 4,
		Tersedia:  2,
	})
	if err != nil {
		t.Fatalf("Aplicares Update Kamar failed: %v", err)
	}

	// 4. Delete Kamar
	err = client.Aplicares.Kamar.Delete(ctx, "0123R001", aplicares.KamarDeleteRequest{
		KodeKelas: "VIP",
		KodeRuang: "VIP-02",
	})
	if err != nil {
		t.Fatalf("Aplicares Delete Kamar failed: %v", err)
	}

	// 5. Referensi Kamar
	refKamar, err := client.Aplicares.Kamar.Referensi(ctx)
	if err != nil || len(refKamar) != 1 {
		t.Fatalf("Aplicares Referensi failed: %v", err)
	}
}
