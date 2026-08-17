package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Tnembull/bpjs-go"
)

func main() {
	cfgA := bpjs.Config{
		ConsumerID: "11111",
		SecretKey:  "secretClinicA",
		UserKey:    "userKeyClinicA",
		BaseURL:    "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev",
	}

	cfgB := bpjs.Config{
		ConsumerID: "22222",
		SecretKey:  "secretClinicB",
		UserKey:    "userKeyClinicB",
		BaseURL:    "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev",
	}

	// Clinic A Client
	clinicA, err := bpjs.New(cfgA)
	if err != nil {
		log.Fatalf("failed to init clinic A: %v", err)
	}

	// Clinic B Client
	clinicB, err := bpjs.New(cfgB)
	if err != nil {
		log.Fatalf("failed to init clinic B: %v", err)
	}

	ctx := context.Background()
	today := time.Now().Format("2006-01-02")

	fmt.Println("--- Multi Credential Isolation Demo ---")
	fmt.Printf("Clinic A Config: %s\n", cfgA)
	fmt.Printf("Clinic B Config: %s\n", cfgB)

	// Safely query clinic A and clinic B concurrently without race conditions
	go func() {
		_, _ = clinicA.VClaim.Peserta.ByNIK(ctx, "3201010101010001", today)
	}()

	go func() {
		_, _ = clinicB.VClaim.Peserta.ByNIK(ctx, "3201010101010002", today)
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("Concurrently dispatched requests with complete state isolation.")
}
