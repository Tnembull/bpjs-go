package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/internal/testutil"
	"github.com/Tnembull/bpjs-go/pcare"
)

func TestPCarePesertaAndPendaftaran(t *testing.T) {
	consID := "22222"
	secretKey := "pcaresecret"
	userKey := "pcareuser"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/peserta/nik/3201010101010001":
			jsonPayload := `{"peserta":{"nik":"3201010101010001","noKartu":"0001234567890","nama":"AHMAD SUDIRMAN"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/peserta/0001234567890":
			jsonPayload := `{"peserta":{"nik":"3201010101010001","noKartu":"0001234567890","nama":"AHMAD SUDIRMAN"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/pendaftaran":
			jsonPayload := `{"noUrut":"A-001"}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/pendaftaran/peserta/0001234567890/tglDaftar/16-08-2026/noUrut/A-001/kdPoli/001":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"deleted"}`)
		case "/pendaftaran/noUrut/A-001/tglDaftar/16-08-2026":
			jsonPayload := `{"noKartu":"0001234567890","kdPoli":"001"}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/pelayanan":
			jsonPayload := `{"noKunjungan":"12345"}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/pelayanan/12345":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"deleted"}`)
		case "/pelayanan/kunjungan/12345":
			jsonPayload := `{"noKunjungan":"12345","noKartu":"0001234567890"}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/poli/fktp/1/10":
			jsonPayload := `{"list":[{"kdPoli":"001","nmPoli":"POLI UMUM","poliSakit":true}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/diagnosa/A01/1/10":
			jsonPayload := `{"list":[{"kdDiag":"A01.0","nmDiag":"Typhoid"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/dokter/1/100":
			jsonPayload := `{"list":[{"kdDokter":"D01","nmDokter":"dr. Ahmad"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/tindakan/kdTkp/10/1/10":
			jsonPayload := `{"list":[{"kdTindakan":"T01","nmTindakan":"Konsultasi"}]}`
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
		t.Fatalf("failed to init pcare client: %v", err)
	}

	ctx := context.Background()

	// 1. Peserta by NIK & NoKartu
	resPeserta, err := client.PCare.Peserta.ByNIK(ctx, "3201010101010001")
	if err != nil {
		t.Fatalf("PCare ByNIK failed: %v", err)
	}
	if resPeserta.Peserta.Nama != "AHMAD SUDIRMAN" {
		t.Fatalf("expected nama 'AHMAD SUDIRMAN', got %s", resPeserta.Peserta.Nama)
	}

	resKartu, err := client.PCare.Peserta.ByNoKartu(ctx, "0001234567890")
	if err != nil || resKartu.Peserta.NoKartu != "0001234567890" {
		t.Fatalf("PCare ByNoKartu failed: %v", err)
	}

	// 2. Pendaftaran Add, Delete, ByNoUrut
	resDaftar, err := client.PCare.Pendaftaran.Add(ctx, pcare.PendaftaranRequest{
		NoKartu:   "0001234567890",
		TglDaftar: "16-08-2026",
		KdPoli:    "001",
		Keluhan:   "Demam dan pusing",
		KunjSakit: true,
	})
	if err != nil {
		t.Fatalf("PCare Pendaftaran Add failed: %v", err)
	}
	if resDaftar.NoUrut != "A-001" {
		t.Fatalf("expected noUrut 'A-001', got %s", resDaftar.NoUrut)
	}

	err = client.PCare.Pendaftaran.Delete(ctx, "A-001", "0001234567890", "16-08-2026", "001")
	if err != nil {
		t.Fatalf("PCare Pendaftaran Delete failed: %v", err)
	}

	resByUrut, err := client.PCare.Pendaftaran.ByNoUrut(ctx, "A-001", "16-08-2026")
	if err != nil || resByUrut.NoKartu != "0001234567890" {
		t.Fatalf("PCare Pendaftaran ByNoUrut failed: %v", err)
	}

	// 3. Pelayanan Add, Update, Delete, ByNoKunjungan
	pelAdd, err := client.PCare.Pelayanan.Add(ctx, pcare.PelayananRequest{
		NoKartu: "0001234567890",
	})
	if err != nil || pelAdd.NoKunjungan != "12345" {
		t.Fatalf("PCare Pelayanan Add failed: %v", err)
	}

	pelUp, err := client.PCare.Pelayanan.Update(ctx, pcare.PelayananRequest{
		NoKunjungan: "12345",
		NoKartu:     "0001234567890",
	})
	if err != nil || pelUp.NoKunjungan != "12345" {
		t.Fatalf("PCare Pelayanan Update failed: %v", err)
	}

	err = client.PCare.Pelayanan.Delete(ctx, "12345")
	if err != nil {
		t.Fatalf("PCare Pelayanan Delete failed: %v", err)
	}

	pelGet, err := client.PCare.Pelayanan.ByNoKunjungan(ctx, "12345")
	if err != nil || pelGet.NoKartu != "0001234567890" {
		t.Fatalf("PCare Pelayanan ByNoKunjungan failed: %v", err)
	}

	// 4. Referensi Poli, Diagnosa, Dokter, Tindakan
	listPoli, err := client.PCare.Referensi.Poli(ctx, 1, 10)
	if err != nil || len(listPoli) != 1 {
		t.Fatalf("PCare Referensi Poli failed: %v", err)
	}

	listDiag, err := client.PCare.Referensi.Diagnosa(ctx, "A01", 1, 10)
	if err != nil || len(listDiag) != 1 {
		t.Fatalf("PCare Referensi Diagnosa failed: %v", err)
	}

	listDok, err := client.PCare.Referensi.Dokter(ctx)
	if err != nil || len(listDok) != 1 {
		t.Fatalf("PCare Referensi Dokter failed: %v", err)
	}

	listTind, err := client.PCare.Referensi.Tindakan(ctx, "10", 1, 10)
	if err != nil || len(listTind) != 1 {
		t.Fatalf("PCare Referensi Tindakan failed: %v", err)
	}
}
