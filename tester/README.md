# 🏥 BPJS-GO SDK Testing Playground & Web Inspector

Web dashboard interaktif untuk menguji kredensial BPJS Kesehatan (Staging / Development maupun Production) secara langsung dari browser.

---

## 🚀 Cara Menjalankan

Dari root proyek `bpjs-go`, jalankan perintah:

```bash
go run ./tester
```

Atau jika ingin mengubah port (default `8080`):

```bash
PORT=9000 go run ./tester
```

Buka browser Anda dan akses:
👉 **[http://localhost:8080](http://localhost:8080)**

---

## ✨ Fitur Playground

1. **Preset Endpoint Staging**:
   - VClaim Dev: `https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev`
   - Antrean Dev: `https://apijkn-dev.bpjs-kesehatan.go.id/antreanrs_dev`
   - Aplicares Dev: `https://apijkn-dev.bpjs-kesehatan.go.id/aplicaresws`
   - PCare Dev: `https://apijkn-dev.bpjs-kesehatan.go.id/pcare-rest-dev`

2. **Dukungan Modul Lengkap**:
   - **VClaim v2.0**: Cek Peserta NIK/NoKartu, Referensi Diagnosa ICD-10, Poli, Faskes, Dokter DPJP, Detail SEP, Detail & List Rujukan, Monitoring.
   - **Antrean RS**: Cek Status Antrean Poli & Sisa Antrean.
   - **Aplicares**: Referensi Jenis Kamar & Cek Ketersediaan Kamar.
   - **PCare**: Cek Peserta, Referensi Diagnosa, Poli, & Dokter.

3. **Pemeriksaan Real-Time**:
   - Menampilkan status HTTP & kode error BPJS.
   - Menampilkan data JSON terdekripsi secara otomatis.
   - Mengukur latensi request (ms).
   - Fitur **Simpan Kredensial** di browser (`localStorage`) agar tidak perlu mengisi ulang saat *refresh*.
