package antrean

// BookingRequest represents appointment booking payload for Antrean RS.
type BookingRequest struct {
	KodeBooking      string `json:"kodebooking"`
	JenisPasien      string `json:"jenispasien"` // JKN / NON JKN
	NomorKartu       string `json:"nomorkartu"`  // BPJS card number
	NIK              string `json:"nik"`
	NoHP             string `json:"nohp"`
	KodePoli         string `json:"kodepoli"`
	NamaPoli         string `json:"namapoli"`
	PasienBaru       int    `json:"pasienbaru"` // 1: Baru, 0: Lama
	NomorRM          string `json:"norm"`
	TanggalPeriksa   string `json:"tanggalperiksa"` // YYYY-MM-DD
	KodeDokter       int    `json:"kodedokter"`
	NamaDokter       string `json:"namadokter"`
	JamPraktek       string `json:"jampraktek"`     // e.g. "08:00-12:00"
	JenisKunjungan   int    `json:"jeniskunjungan"` // 1: Rujukan FKTP, 2: Rujukan Internal, 3: Kontrol, 4: Rujukan Antar RS
	NomorReferensi   string `json:"nomorreferensi"`
	NomorAntrean     string `json:"nomorantrean"`
	AngkaAntrean     int    `json:"angkaantrean"`
	EstimasiDilayani int64  `json:"estimasidilayani"` // Epoch in milliseconds
	SisaAntrean      int    `json:"sisadirektori"`
	KuotaPeserta     int    `json:"kuotapeserta"`
	KuotaNonPeserta  int    `json:"kuotanonpeserta"`
	Keterangan       string `json:"keterangan"`
}

// BookingResponse represents response from queue booking.
type BookingResponse struct {
	NomorKartu   string `json:"nomorkartu"`
	Nama         string `json:"nama"`
	KodeBooking  string `json:"kodebooking"`
	NomorAntrean string `json:"nomorantrean"`
	AngkaAntrean int    `json:"angkaantrean"`
}

// UpdateWaktuRequest represents task timestamp reporting (Task ID 1 to 7).
// TaskID mapping:
// 1: Mulai waktu tunggu admisi
// 2: Akhir waktu tunggu admisi / mulai pelayanan admisi
// 3: Akhir waktu pelayanan admisi / mulai waktu tunggu poli
// 4: Akhir waktu tunggu poli / mulai waktu pelayanan poli
// 5: Akhir waktu pelayanan poli / mulai waktu tunggu farmasi
// 6: Akhir waktu tunggu farmasi / mulai waktu pelayanan farmasi
// 7: Akhir waktu pelayanan farmasi / selesai pelayanan
type UpdateWaktuRequest struct {
	KodeBooking string `json:"kodebooking"`
	TaskID      int    `json:"taskid"`
	Waktu       int64  `json:"waktu"` // Epoch in milliseconds
	JenisRevisi int    `json:"jenisrevisi,omitempty"`
}

// StatusAntrean represents real-time queue status for a polyclinic & doctor.
type StatusAntrean struct {
	NamaPoli        string `json:"namapoli"`
	NamaDokter      string `json:"namadokter"`
	TotalAntrean    int    `json:"totalantrean"`
	SisaAntrean     int    `json:"sisaantrean"`
	AntreanPanggil  string `json:"antreanpanggil"`
	SisaKuotaJKN    int    `json:"sisakuotajkn"`
	KuotaJKN        int    `json:"kuotajkn"`
	SisaKuotaNonJKN int    `json:"sisakuotanonjkn"`
	KuotaNonJKN     int    `json:"kuotanonjkn"`
	Keterangan      string `json:"keterangan"`
}

// BatalAntreanRequest represents payload to cancel an appointment.
type BatalAntreanRequest struct {
	KodeBooking string `json:"kodebooking"`
	Keterangan  string `json:"keterangan"`
}
