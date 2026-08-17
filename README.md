# bpjs-go

[![Go Reference](https://pkg.go.dev/badge/github.com/Tnembull/bpjs-go.svg)](https://pkg.go.dev/github.com/Tnembull/bpjs-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/Tnembull/bpjs-go)](https://goreportcard.com/report/github.com/Tnembull/bpjs-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**bpjs-go** adalah SDK Golang yang production-ready, modular, aman, dan berkinerja tinggi untuk integrasi dengan seluruh layanan Web Service BPJS Kesehatan & BPJS Ketenagakerjaan di Indonesia (VClaim v2.0, PCare / FKTP, Aplicares Ketersediaan Kamar, dan Antrean RS).

SDK ini didesain khusus sebagai Go library/package (bukan server REST API dan bukan monolith) untuk memudahkan integrasi pada Rekam Medis Elektronik (RME), Hospital Information System (HIS), Sistem Klinik, SIMRS, Puskesmas, atau aplikasi pihak ketiga.

---

## Fitur Utama

- 🔐 **Zero-Leakage Security**: Kredensial tidak pernah bocor ke dalam error messages, logs, stack trace, maupun string formatter.
- ⚡ **Auto Cryptography Pipeline**: Otomatis menangani HMAC-SHA256 signature, AES-256-CBC encryption/decryption, dan LZ-String decompressor sesuai standar BPJS Web Service v2.0.
- 🏥 **Multi-Tenancy & Multi-Credential Support**: 100% thread-safe tanpa global mutable state, memungkinkan satu aplikasi mengelola banyak klinik/faskes sekaligus secara concurrent.
- 🔄 **Resilient HTTP Engine**: Dilengkapi timeout, context cancellation, retry dengan exponential backoff dan full-jitter untuk transient failures (5xx, 429, network disconnects).
- 🧩 **Modular Architecture**: Layanan terpisah per modul (`client.VClaim`, `client.PCare`, `client.Aplicares`, `client.Antrean`).
- 📊 **Pluggable Observability**: Mendukung interface logger generik yang dapat diintegrasikan dengan `slog`, `zap`, `zerolog`, atau OpenTelemetry.
- 🛡️ **Typed Errors**: Mendukung `errors.Is()` dan `errors.As()` untuk klasifikasi error (`APIError`, `ErrAuthentication`, `ErrRateLimit`, `ErrNotFound`, `ErrTimeout`, `ErrCrypto`, dll.).

---

## Struktur Modul Layanan

| Modul | Status | Deskripsi |
|---|---|---|
| **VClaim** (`client.VClaim`) | ✅ Siap | Peserta, Rujukan (FKTP & RS), SEP (Create/Update/Delete/Detail), Monitoring, Referensi (ICD-10, Poli, DPJP, Faskes, Wilayah, dll.) |
| **PCare** (`client.PCare`) | ✅ Siap | Peserta (NIK & NoKartu), Pendaftaran Pasien, Pelayanan / Tindakan, Referensi Diagnosa / Poli / Dokter |
| **Aplicares** (`client.Aplicares`) | ✅ Siap | Ketersediaan Tempat Tidur / Kamar (List, Create, Update, Delete, Referensi Kelas) |
| **Antrean RS** (`client.Antrean`) | ✅ Siap | Booking Antrean, Update Waktu Tunggu Task ID (1-7), Status Antrean, Pembatalan |

---

## Instalasi

```bash
go get -u github.com/Tnembull/bpjs-go
```

---

## Quick Start

### 1. Inisialisasi Client

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/Tnembull/bpjs-go"
)

func main() {
    client, err := bpjs.New(
        bpjs.Config{
            ConsumerID: "12345",
            SecretKey:  "yourSecretKey",
            UserKey:    "yourUserKey",
            BaseURL:    "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev",
            Timeout:    30 * time.Second,
        },
        bpjs.WithRetry(3, 500*time.Millisecond, 3*time.Second),
    )
    if err != nil {
        log.Fatalf("Gagal inisialisasi BPJS client: %v", err)
    }

    ctx := context.Background()

    // Query Peserta berdasarkan NIK
    peserta, err := client.VClaim.Peserta.ByNIK(ctx, "3201010101010001", "2026-08-16")
    if err != nil {
        log.Fatalf("Error peserta: %v", err)
    }

    fmt.Printf("Nama: %s, No Kartu: %s, Status: %s\n",
        peserta.Peserta.Nama,
        peserta.Peserta.NoKartu,
        peserta.Peserta.StatusPeserta.Keterangan,
    )
}
```

---

## Contoh Penggunaan Per Modul

### 1. VClaim (Rumah Sakit)

#### Pencarian Peserta & Rujukan
```go
// Cari Peserta by No. Kartu BPJS
res, err := client.VClaim.Peserta.ByNoKartu(ctx, "0001234567890", "2026-08-16")

// Cari Rujukan dari Faskes 1 (FKTP)
rujukan, err := client.VClaim.Rujukan.ByNoRujukan(ctx, "0123R0010826B000001", false)

// Cari Rujukan dari Rumah Sakit (Faskes 2)
rujukanRS, err := client.VClaim.Rujukan.ByNoRujukan(ctx, "0123R0010826B000002", true)
```

#### Pembuatan SEP (Surat Eligibilitas Peserta)
```go
sepRes, err := client.VClaim.SEP.Create(ctx, vclaim.SEPRequest{
    NoKartu:      "0001234567890",
    TglSep:       "2026-08-16",
    PpkPelayanan: "0123R001",
    JnsPelayanan: "2", // 1: Rawat Inap, 2: Rawat Jalan
    KlsRawat: vclaim.KlsRawatReq{
        KlsRawatHak: "3",
    },
    NoMR: "MR-10023",
    Rujukan: vclaim.RujukanReq{
        AsalRujukan: "1",
        TglRujukan:  "2026-08-16",
        NoRujukan:   "0123R0010826B000001",
        PpkRujukan:  "0123P001",
    },
    Catatan:  "Pemeriksaan Poli Penyakit Dalam",
    DiagAwal: "A01.0",
    Poli: vclaim.PoliReq{
        Tujuan:    "INT",
        Eksekutif: "0",
    },
    User: "Petugas Admisi",
})
if err != nil {
    log.Fatalf("Gagal membuat SEP: %v", err)
}
fmt.Println("Nomor SEP terbentuk:", sepRes.Sep.NoSep)
```

#### Pencarian Referensi ICD-10 & Dokter DPJP
```go
// Cari Diagnosa ICD-10
diagnosa, err := client.VClaim.Referensi.Diagnosa(ctx, "Typhoid")

// Cari Dokter DPJP
dpjpList, err := client.VClaim.Referensi.DokterDPJP(ctx, "2", "2026-08-16", "INT")
```

---

### 2. PCare (Primary Care / FKTP)

```go
// Cari Peserta PCare
peserta, err := client.PCare.Peserta.ByNIK(ctx, "3201010101010001")

// Pendaftaran Kunjungan Pasien
daftar, err := client.PCare.Pendaftaran.Add(ctx, pcare.PendaftaranRequest{
    NoKartu:      "0001234567890",
    TglDaftar:    "16-08-2026",
    KdPoli:       "001",
    Keluhan:      "Batuk dan pilek",
    KunjSakit:    true,
    Sistole:      120,
    Diastole:     80,
    BeratBadan:   65,
    TinggiBadan:  170,
    RespRate:     20,
    HeartRate:    80,
    LingkarPerut: 82,
    KdTkp:        "10", // RJTP
})
```

---

### 3. Aplicares (Ketersediaan Tempat Tidur)

```go
// Update Ketersediaan Kamar
err := client.Aplicares.Kamar.Update(ctx, "0123R001", aplicares.KamarRequest{
    KodeKelas: "VIP",
    KodeRuang: "VIP-01",
    NamaRuang: "Kamar Mawar VIP",
    Kapasitas: 5,
    Tersedia:  2,
})

// Ambil Daftar Kamar
list, err := client.Aplicares.Kamar.List(ctx, "0123R001", 1, 50)
```

---

### 4. Antrean RS (Mobile JKN Integration)

```go
// Booking Antrean Pasien
booking, err := client.Antrean.Pendaftaran.Booking(ctx, antrean.BookingRequest{
    KodeBooking:      "BK-20260816-001",
    JenisPasien:      "JKN",
    NomorKartu:       "0001234567890",
    NIK:              "3201010101010001",
    NoHP:             "081234567890",
    KodePoli:         "INT",
    NamaPoli:         "Poli Penyakit Dalam",
    TanggalPeriksa:   "2026-08-16",
    KodeDokter:       101,
    NamaDokter:       "dr. Hendra, Sp.PD",
    JamPraktek:       "08:00-12:00",
    NomorAntrean:     "A-05",
    AngkaAntrean:     5,
    EstimasiDilayani: time.Now().Add(45 * time.Minute).UnixMilli(),
})

// Update Waktu Tunggu Pelayanan (Task ID 1 s/d 7)
// Task 1: Mulai waktu tunggu admisi
// Task 2: Akhir waktu tunggu admisi / mulai pelayanan admisi
// Task 3: Akhir pelayanan admisi / mulai tunggu poli
// Task 4: Mulai pelayanan poli
// Task 5: Selesai poli / mulai tunggu farmasi
// Task 6: Mulai pelayanan farmasi
// Task 7: Selesai pelayanan farmasi / obat diserahkan
err = client.Antrean.Waktu.Update(ctx, antrean.UpdateWaktuRequest{
    KodeBooking: "BK-20260816-001",
    TaskID:      3,
    Waktu:       time.Now().UnixMilli(),
})
```

---

## Multi-Credential / Multi-Clinic Support

SDK ini dirancang tanpa mutable package global variable, sehingga aman digunakan dalam arsitektur multi-tenant (SaaS):

```go
clinicA, _ := bpjs.New(bpjs.Config{
    ConsumerID: "10001",
    SecretKey:  "secretA",
    UserKey:    "userKeyA",
    BaseURL:    "https://apijkn.bpjs-kesehatan.go.id/vclaim-rest",
})

clinicB, _ := bpjs.New(bpjs.Config{
    ConsumerID: "10002",
    SecretKey:  "secretB",
    UserKey:    "userKeyB",
    BaseURL:    "https://apijkn.bpjs-kesehatan.go.id/vclaim-rest",
})
```

---

## Error Handling

SDK mengembalikan typed errors yang mendukung `errors.Is()` dan `errors.As()`:

```go
var apiErr *bpjs.APIError
if errors.As(err, &apiErr) {
    fmt.Printf("HTTP Status: %d, BPJS Code: %s, Message: %s\n", 
        apiErr.StatusCode, apiErr.Code, apiErr.Message)
}

if errors.Is(err, bpjs.ErrRateLimit) {
    // Tangani 429 Too Many Requests
} else if errors.Is(err, bpjs.ErrAuthentication) {
    // Tangani 401 Unauthorized / Signature mismatch
} else if errors.Is(err, bpjs.ErrNotFound) {
    // Tangani 404 Data Tidak Ditemukan
}
```

---

## Functional Options

| Option | Deskripsi |
|---|---|
| `WithHTTPClient(*http.Client)` | Menggunakan instance custom `http.Client` |
| `WithLogger(Logger)` | Mengintegrasikan logger kustom (slog, zap, zerolog) |
| `WithTimeout(time.Duration)` | Mengatur batas waktu timeout HTTP |
| `WithRetry(maxRetries, waitMin, waitMax)` | Mengatur retry policy transient failures |
| `WithClock(crypto.Clock)` | Inject mock clock untuk unit testing timestamp |
| `WithSigner(crypto.Signer)` | Inject custom signer |
| `WithVClaimBaseURL(url)` | Override Base URL khusus modul VClaim |
| `WithPCareBaseURL(url)` | Override Base URL khusus modul PCare |
| `WithAplicaresBaseURL(url)` | Override Base URL khusus modul Aplicares |
| `WithAntreanBaseURL(url)` | Override Base URL khusus modul Antrean |

---

## Testing & Quality Assurance

Jalankan seluruh test suite dengan race detector:

```bash
make test-race
```

Jalankan pemeriksaan lint dan coverage:

```bash
make vet
make coverage
```

---

## Lisensi

Didistribusikan di bawah lisensi MIT. Lihat [LICENSE](file:///home/bulindev/Desktop/Portfolio/Kesehatan/bpjs-go/LICENSE) untuk informasi lebih lanjut.
