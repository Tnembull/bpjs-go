package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/pcare"
)

func main() {
	consID := os.Getenv("PCARE_CONS_ID")
	secretKey := os.Getenv("PCARE_SECRET_KEY")
	userKey := os.Getenv("PCARE_USER_KEY")
	baseURL := os.Getenv("PCARE_BASE_URL")

	if consID == "" {
		consID = "22222"
		secretKey = "secret222"
		userKey = "user222"
		baseURL = "https://apijkn-dev.bpjs-kesehatan.go.id/pcare-rest-dev"
	}

	client, err := bpjs.New(bpjs.Config{
		ConsumerID: consID,
		SecretKey:  secretKey,
		UserKey:    userKey,
		BaseURL:    baseURL,
	})
	if err != nil {
		log.Fatalf("failed to init PCare client: %v", err)
	}

	ctx := context.Background()

	// 1. Peserta Query
	fmt.Println("--- PCare Peserta Query ---")
	peserta, err := client.PCare.Peserta.ByNIK(ctx, "3201010101010001")
	if err != nil {
		log.Printf("PCare Peserta error: %v\n", err)
	} else {
		fmt.Printf("Nama: %s, NoKartu: %s\n", peserta.Peserta.Nama, peserta.Peserta.NoKartu)
	}

	// 2. Pendaftaran Pasien
	fmt.Println("\n--- PCare Pendaftaran Pasien ---")
	daftarRes, err := client.PCare.Pendaftaran.Add(ctx, pcare.PendaftaranRequest{
		NoKartu:      "0001234567890",
		TglDaftar:    time.Now().Format("02-01-2006"),
		KdPoli:       "001",
		Keluhan:      "Pusing dan demam",
		KunjSakit:    true,
		Sistole:      120,
		Diastole:     80,
		BeratBadan:   60,
		TinggiBadan:  170,
		RespRate:     18,
		HeartRate:    72,
		LingkarPerut: 78,
		KdTkp:        "10",
	})
	if err != nil {
		log.Printf("Pendaftaran error: %v\n", err)
	} else {
		fmt.Printf("Nomor Urut Pendaftaran: %s\n", daftarRes.NoUrut)
	}
}
