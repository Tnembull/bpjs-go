package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/internal/testutil"
	"github.com/Tnembull/bpjs-go/vclaim"
)

func TestVClaimPeserta(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	userKey := "userkey123"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/Peserta/nik/3201010101010001/tglSEP/2026-08-16":
			jsonPayload := `{"peserta":{"nik":"3201010101010001","noKartu":"0001234567890","nama":"BUDI SANTOSO","sex":"L","tglLahir":"1990-01-01","statusPeserta":{"kode":"0","keterangan":"AKTIF"}}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/Peserta/nokartu/0001234567890/tglSEP/2026-08-16":
			jsonPayload := `{"peserta":{"nik":"3201010101010001","noKartu":"0001234567890","nama":"BUDI SANTOSO","sex":"L"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		default:
			testutil.WriteErrorResponse(w, http.StatusNotFound, "404", "Data tidak ditemukan")
		}
	})

	client, err := bpjs.New(bpjs.Config{
		ConsumerID: consID,
		SecretKey:  secretKey,
		UserKey:    userKey,
		BaseURL:    mockServer.URL,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	ctx := context.Background()

	// 1. By NIK
	resNIK, err := client.VClaim.Peserta.ByNIK(ctx, "3201010101010001", "2026-08-16")
	if err != nil {
		t.Fatalf("ByNIK failed: %v", err)
	}
	if resNIK.Peserta.Nama != "BUDI SANTOSO" {
		t.Fatalf("expected nama 'BUDI SANTOSO', got %s", resNIK.Peserta.Nama)
	}
	if resNIK.Peserta.StatusPeserta.Keterangan != "AKTIF" {
		t.Fatalf("expected status 'AKTIF', got %s", resNIK.Peserta.StatusPeserta.Keterangan)
	}

	// 2. By NoKartu
	resKartu, err := client.VClaim.Peserta.ByNoKartu(ctx, "0001234567890", "2026-08-16")
	if err != nil {
		t.Fatalf("ByNoKartu failed: %v", err)
	}
	if resKartu.Peserta.NoKartu != "0001234567890" {
		t.Fatalf("expected noKartu '0001234567890', got %s", resKartu.Peserta.NoKartu)
	}

	// 3. Not Found
	_, err = client.VClaim.Peserta.ByNIK(ctx, "0000000000000000", "2026-08-16")
	if err == nil {
		t.Fatal("expected error for not found NIK")
	}

	// 4. Validation errors
	if _, err := client.VClaim.Peserta.ByNIK(ctx, "", "2026-08-16"); err == nil {
		t.Fatal("expected error on empty NIK")
	}
	if _, err := client.VClaim.Peserta.ByNoKartu(ctx, "", "2026-08-16"); err == nil {
		t.Fatal("expected error on empty NoKartu")
	}
}

func TestVClaimSEP(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	userKey := "userkey123"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/SEP/2.0/insert":
			jsonPayload := `{"sep":{"noSep":"0123R0010826V000001","tglSep":"2026-08-16","jnsPelayanan":"Rawat Jalan","poli":"PENYAKIT DALAM","diagnosa":"Typhoid fever","catatan":"Test SEP"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/SEP/2.0/update":
			jsonPayload := `{"sep":{"noSep":"0123R0010826V000001","catatan":"Updated SEP"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/SEP/0123R0010826V000001":
			jsonPayload := `{"sep":{"noSep":"0123R0010826V000001","tglSep":"2026-08-16","poli":"PENYAKIT DALAM"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/SEP/2.0/delete":
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, `{"status":"Sukses Hapus"}`)
		case "/sep/JasaRaharja/Suplesi/0001234567890/tglPelayanan/2026-08-16":
			jsonPayload := `{"jaminan":[{"noSep":"0123R0010826V000001"}]}`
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
		t.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()

	// 1. Create SEP
	sepRes, err := client.VClaim.SEP.Create(ctx, vclaim.SEPRequest{
		NoKartu:      "0001234567890",
		TglSep:       "2026-08-16",
		PpkPelayanan: "0123R001",
		JnsPelayanan: "2",
		NoMR:         "MR12345",
		User:         "Petugas RS",
	})
	if err != nil {
		t.Fatalf("SEP Create failed: %v", err)
	}
	if sepRes.Sep.NoSep != "0123R0010826V000001" {
		t.Fatalf("expected noSep '0123R0010826V000001', got %s", sepRes.Sep.NoSep)
	}

	// 2. Update SEP
	updateRes, err := client.VClaim.SEP.Update(ctx, vclaim.SEPUpdateRequest{
		NoSep:   "0123R0010826V000001",
		Catatan: "Updated SEP",
		User:    "Petugas RS",
	})
	if err != nil {
		t.Fatalf("SEP Update failed: %v", err)
	}
	if updateRes.Sep.Catatan != "Updated SEP" {
		t.Fatalf("expected 'Updated SEP', got %s", updateRes.Sep.Catatan)
	}

	// 3. Detail SEP
	detailRes, err := client.VClaim.SEP.Detail(ctx, "0123R0010826V000001")
	if err != nil {
		t.Fatalf("SEP Detail failed: %v", err)
	}
	if detailRes.Sep.Poli != "PENYAKIT DALAM" {
		t.Fatalf("expected poli 'PENYAKIT DALAM', got %s", detailRes.Sep.Poli)
	}

	// 4. Delete SEP
	err = client.VClaim.SEP.Delete(ctx, vclaim.SEPDeleteRequest{
		NoSep: "0123R0010826V000001",
		User:  "Petugas RS",
	})
	if err != nil {
		t.Fatalf("SEP Delete failed: %v", err)
	}

	// 5. Suplesi Jasa Raharja
	suplesiList, err := client.VClaim.SEP.SuplesiJasaRaharja(ctx, "0001234567890", "2026-08-16")
	if err != nil {
		t.Fatalf("Suplesi failed: %v", err)
	}
	if len(suplesiList) != 1 {
		t.Fatalf("expected 1 suplesi, got %d", len(suplesiList))
	}
}

func TestVClaimRujukan(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	userKey := "userkey123"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/Rujukan/0123R0010826B000001":
			jsonPayload := `{"rujukan":{"noKunjungan":"0123R0010826B000001","tglKunjungan":"2026-08-16","provPerujuk":{"kode":"0123P001","nama":"Klinik Sehat"}}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/Rujukan/RS/0123R0010826B000002":
			jsonPayload := `{"rujukan":{"noKunjungan":"0123R0010826B000002","tglKunjungan":"2026-08-16","provPerujuk":{"kode":"0123R001","nama":"RSUD Sehat"}}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/Rujukan/Peserta/0001234567890":
			jsonPayload := `{"rujukan":{"noKunjungan":"0123R0010826B000001"}}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/Rujukan/List/Peserta/0001234567890":
			jsonPayload := `{"rujukan":[{"noKunjungan":"0123R0010826B000001"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/Rujukan/JumlahSEP/1/0123R0010826B000001":
			jsonPayload := `{"jumlahSEP":"1"}`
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
		t.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()

	// 1. By No Rujukan FKTP
	rujukRes, err := client.VClaim.Rujukan.ByNoRujukan(ctx, "0123R0010826B000001", false)
	if err != nil {
		t.Fatalf("Rujukan FKTP failed: %v", err)
	}
	if rujukRes.Rujukan.NoKunjungan != "0123R0010826B000001" {
		t.Fatalf("expected 0123R0010826B000001, got %s", rujukRes.Rujukan.NoKunjungan)
	}

	// 2. By No Rujukan RS
	rujukRS, err := client.VClaim.Rujukan.ByNoRujukan(ctx, "0123R0010826B000002", true)
	if err != nil {
		t.Fatalf("Rujukan RS failed: %v", err)
	}
	if rujukRS.Rujukan.ProvPerujuk.Nama != "RSUD Sehat" {
		t.Fatalf("expected RSUD Sehat, got %s", rujukRS.Rujukan.ProvPerujuk.Nama)
	}

	// 3. By No Kartu
	resKartu, err := client.VClaim.Rujukan.ByNoKartu(ctx, "0001234567890", false)
	if err != nil {
		t.Fatalf("Rujukan ByNoKartu failed: %v", err)
	}
	if resKartu.Rujukan.NoKunjungan != "0123R0010826B000001" {
		t.Fatalf("expected 0123R0010826B000001, got %s", resKartu.Rujukan.NoKunjungan)
	}

	// 4. List By No Kartu
	listKartu, err := client.VClaim.Rujukan.ListByNoKartu(ctx, "0001234567890", false)
	if err != nil {
		t.Fatalf("Rujukan ListByNoKartu failed: %v", err)
	}
	if len(listKartu.Rujukan) != 1 {
		t.Fatalf("expected 1 rujukan in list, got %d", len(listKartu.Rujukan))
	}

	// 5. Jumlah SEP
	jml, err := client.VClaim.Rujukan.JumlahSEP(ctx, 1, "0123R0010826B000001")
	if err != nil {
		t.Fatalf("JumlahSEP failed: %v", err)
	}
	if jml.JumlahSEP != "1" {
		t.Fatalf("expected '1', got %s", jml.JumlahSEP)
	}
}

func TestVClaimMonitoring(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	userKey := "userkey123"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/monitoring/Kunjungan/Tanggal/2026-08-16/JnsPelayanan/2":
			jsonPayload := `{"sep":[{"noSep":"0123R0010826V000001","nama":"BUDI"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/monitoring/Klaim/Tanggal/2026-08-16/JnsPelayanan/2/Status/3":
			jsonPayload := `{"klaim":[{"noSEP":"0123R0010826V000001","status":"3"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/monitoring/HistoriPelayanan/NoKartu/0001234567890/tglMulai/2026-08-01/tglAkhir/2026-08-16":
			jsonPayload := `{"histori":[{"noSep":"0123R0010826V000001"}]}`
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
		t.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()

	kunj, err := client.VClaim.Monitoring.DataKunjungan(ctx, "2026-08-16", "2")
	if err != nil || len(kunj) != 1 {
		t.Fatalf("DataKunjungan failed: %v", err)
	}

	klaim, err := client.VClaim.Monitoring.DataKlaim(ctx, "2026-08-16", "2", "3")
	if err != nil || len(klaim) != 1 {
		t.Fatalf("DataKlaim failed: %v", err)
	}

	hist, err := client.VClaim.Monitoring.HistoriPelayanan(ctx, "0001234567890", "2026-08-01", "2026-08-16")
	if err != nil || len(hist) != 1 {
		t.Fatalf("HistoriPelayanan failed: %v", err)
	}
}

func TestVClaimReferensi(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	userKey := "userkey123"

	mockServer := testutil.NewMockServer(t, consID, secretKey, userKey, func(w http.ResponseWriter, r *http.Request) {
		timestamp := r.Header.Get("X-timestamp")
		switch r.URL.Path {
		case "/referensi/diagnosa/A01":
			jsonPayload := `{"diagnosa":[{"kode":"A01.0","nama":"Typhoid fever"},{"kode":"A01.1","nama":"Paratyphoid fever A"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/poli/INT":
			jsonPayload := `{"poli":[{"kode":"INT","nama":"PENYAKIT DALAM"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/faskes/Klinik/1":
			jsonPayload := `{"faskes":[{"kode":"0123P001","nama":"Klinik Sehat"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/dokter/pelayanan/2/tglPelayanan/2026-08-16/Spesialis/INT":
			jsonPayload := `{"list":[{"kode":"123","nama":"dr. Budi, Sp.PD"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/propinsi":
			jsonPayload := `{"list":[{"kode":"32","nama":"JAWA BARAT"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/dati2/propinsi/32":
			jsonPayload := `{"list":[{"kode":"3201","nama":"KAB. BOGOR"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/kecamatan/kabupaten/3201":
			jsonPayload := `{"list":[{"kode":"320101","nama":"CIBINONG"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/ruangrawat":
			jsonPayload := `{"ruangrawat":[{"kode":"01","nama":"ICU"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/kelasrawat":
			jsonPayload := `{"kelasrawat":[{"kode":"1","nama":"Kelas 1"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/carakeluar":
			jsonPayload := `{"caraKeluar":[{"kode":"1","nama":"Persetujuan Dokter"}]}`
			testutil.WriteEncryptedResponse(w, consID, secretKey, timestamp, jsonPayload)
		case "/referensi/pascapulang":
			jsonPayload := `{"caraKeluar":[{"kode":"1","nama":"Kontrol Kembali"}]}`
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
		t.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()

	// Diagnosa
	diagnosaList, err := client.VClaim.Referensi.Diagnosa(ctx, "A01")
	if err != nil {
		t.Fatalf("Referensi Diagnosa failed: %v", err)
	}
	if len(diagnosaList) != 2 || diagnosaList[0].Kode != "A01.0" {
		t.Fatalf("expected A01.0, got %+v", diagnosaList)
	}

	// Poli
	poliList, err := client.VClaim.Referensi.Poli(ctx, "INT")
	if err != nil || len(poliList) != 1 {
		t.Fatalf("Referensi Poli failed: %v", err)
	}

	// Faskes
	faskesList, err := client.VClaim.Referensi.Faskes(ctx, "Klinik", "1")
	if err != nil || len(faskesList) != 1 {
		t.Fatalf("Referensi Faskes failed: %v", err)
	}

	// Dokter DPJP
	dokterList, err := client.VClaim.Referensi.DokterDPJP(ctx, "2", "2026-08-16", "INT")
	if err != nil || len(dokterList) != 1 {
		t.Fatalf("Referensi DokterDPJP failed: %v", err)
	}

	// Wilayah: Propinsi, Dati2, Kecamatan
	prov, err := client.VClaim.Referensi.Propinsi(ctx)
	if err != nil || len(prov) != 1 {
		t.Fatalf("Referensi Propinsi failed: %v", err)
	}

	dati, err := client.VClaim.Referensi.Dati2(ctx, "32")
	if err != nil || len(dati) != 1 {
		t.Fatalf("Referensi Dati2 failed: %v", err)
	}

	kec, err := client.VClaim.Referensi.Kecamatan(ctx, "3201")
	if err != nil || len(kec) != 1 {
		t.Fatalf("Referensi Kecamatan failed: %v", err)
	}

	// RuangRawat, KelasRawat, CaraKeluar, PascaPulang
	ruang, err := client.VClaim.Referensi.RuangRawat(ctx)
	if err != nil || len(ruang) != 1 {
		t.Fatalf("Referensi RuangRawat failed: %v", err)
	}

	kelas, err := client.VClaim.Referensi.KelasRawat(ctx)
	if err != nil || len(kelas) != 1 {
		t.Fatalf("Referensi KelasRawat failed: %v", err)
	}

	keluar, err := client.VClaim.Referensi.CaraKeluar(ctx)
	if err != nil || len(keluar) != 1 {
		t.Fatalf("Referensi CaraKeluar failed: %v", err)
	}

	pulang, err := client.VClaim.Referensi.PascaPulang(ctx)
	if err != nil || len(pulang) != 1 {
		t.Fatalf("Referensi PascaPulang failed: %v", err)
	}
}
