package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/antrean"
)

func main() {
	client, err := bpjs.New(bpjs.Config{
		ConsumerID: "12345",
		SecretKey:  "secret123",
		UserKey:    "userkey123",
		BaseURL:    "https://apijkn-dev.bpjs-kesehatan.go.id/antreanrs_dev",
	})
	if err != nil {
		log.Fatalf("failed to init client: %v", err)
	}

	ctx := context.Background()

	// 1. Add Booking
	fmt.Println("--- Booking Antrean RS ---")
	booking, err := client.Antrean.Pendaftaran.Booking(ctx, antrean.BookingRequest{
		KodeBooking:      "BK-20260816-001",
		JenisPasien:      "JKN",
		NomorKartu:       "0001234567890",
		NIK:              "3201010101010001",
		NoHP:             "081234567890",
		KodePoli:         "INT",
		NamaPoli:         "Penyakit Dalam",
		TanggalPeriksa:   "2026-08-16",
		KodeDokter:       123,
		NamaDokter:       "dr. Budi, Sp.PD",
		JamPraktek:       "08:00-12:00",
		NomorAntrean:     "A-01",
		AngkaAntrean:     1,
		EstimasiDilayani: time.Now().Add(30 * time.Minute).UnixMilli(),
	})
	if err != nil {
		log.Printf("Booking failed: %v\n", err)
	} else {
		fmt.Printf("Kode Booking: %s, Nomor Antrean: %s\n", booking.KodeBooking, booking.NomorAntrean)
	}

	// 2. Update Waktu Tunggu (Task ID 1: Mulai waktu tunggu admisi)
	fmt.Println("\n--- Update Waktu Task ID 1 ---")
	err = client.Antrean.Waktu.Update(ctx, antrean.UpdateWaktuRequest{
		KodeBooking: "BK-20260816-001",
		TaskID:      1,
		Waktu:       time.Now().UnixMilli(),
	})
	if err != nil {
		log.Printf("Update waktu failed: %v\n", err)
	} else {
		fmt.Println("Task ID 1 updated successfully")
	}
}
