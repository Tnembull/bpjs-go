package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/vclaim"
)

func main() {
	consID := os.Getenv("BPJS_CONS_ID")
	secretKey := os.Getenv("BPJS_SECRET_KEY")
	userKey := os.Getenv("BPJS_USER_KEY")
	baseURL := os.Getenv("BPJS_BASE_URL")

	if consID == "" || secretKey == "" || userKey == "" || baseURL == "" {
		log.Println("Note: Using mock credentials for demonstration")
		consID = "12345"
		secretKey = "secret123"
		userKey = "userkey123"
		baseURL = "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev"
	}

	// 1. Initialize Client
	client, err := bpjs.New(
		bpjs.Config{
			ConsumerID: consID,
			SecretKey:  secretKey,
			UserKey:    userKey,
			BaseURL:    baseURL,
			Timeout:    30 * time.Second,
		},
		bpjs.WithRetry(3, 500*time.Millisecond, 2*time.Second),
	)
	if err != nil {
		log.Fatalf("failed to create BPJS client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	today := time.Now().Format("2006-01-02")

	// 2. Query Peserta by NIK
	fmt.Println("--- Query Peserta by NIK ---")
	pesertaByNIK, err := client.VClaim.Peserta.ByNIK(ctx, "3201010101010001", today)
	if err != nil {
		log.Printf("Query ByNIK error: %v\n", err)
	} else {
		fmt.Printf("Nama: %s, NoKartu: %s, Status: %s\n",
			pesertaByNIK.Peserta.Nama,
			pesertaByNIK.Peserta.NoKartu,
			pesertaByNIK.Peserta.StatusPeserta.Keterangan)
	}

	// 3. Query Referensi Diagnosa ICD-10
	fmt.Println("\n--- Query Referensi Diagnosa ---")
	diagnosaList, err := client.VClaim.Referensi.Diagnosa(ctx, "A01")
	if err != nil {
		log.Printf("Diagnosa error: %v\n", err)
	} else {
		for _, diag := range diagnosaList {
			fmt.Printf("- [%s] %s\n", diag.Kode, diag.Nama)
		}
	}

	// 4. Create SEP (Rawat Jalan)
	fmt.Println("\n--- Create SEP Example ---")
	sepReq := vclaim.SEPRequest{
		NoKartu:      "0001234567890",
		TglSep:       today,
		PpkPelayanan: "0123R001",
		JnsPelayanan: "2", // Rawat Jalan
		KlsRawat: vclaim.KlsRawatReq{
			KlsRawatHak: "3",
		},
		NoMR: "MR-0099",
		Rujukan: vclaim.RujukanReq{
			AsalRujukan: "1",
			TglRujukan:  today,
			NoRujukan:   "12345678R001",
			PpkRujukan:  "0123P001",
		},
		Catatan:  "Pemeriksaan Poli Penyakit Dalam",
		DiagAwal: "A01.0",
		Poli: vclaim.PoliReq{
			Tujuan:    "INT",
			Eksekutif: "0",
		},
		User: "Petugas RME",
	}

	sepRes, err := client.VClaim.SEP.Create(ctx, sepReq)
	if err != nil {
		log.Printf("SEP creation error: %v\n", err)
	} else {
		fmt.Printf("SEP Created successfully: %s\n", sepRes.Sep.NoSep)
	}
}
