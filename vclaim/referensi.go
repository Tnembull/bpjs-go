package vclaim

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// ReferensiService handles VClaim reference queries (ICD-10, Poli, DPJP, Faskes, etc.).
type ReferensiService struct {
	http *http.Client
}

// NewReferensiService creates a new ReferensiService.
func NewReferensiService(httpClient *http.Client) *ReferensiService {
	return &ReferensiService{http: httpClient}
}

// Diagnosa searches ICD-10 diagnosis codes or names.
func (s *ReferensiService) Diagnosa(ctx context.Context, query string) ([]ReferensiDiagnosa, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	path := fmt.Sprintf("referensi/diagnosa/%s", query)
	var resp struct {
		Diagnosa []ReferensiDiagnosa `json:"diagnosa"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Diagnosa, nil
}

// Poli searches polyclinic codes or names.
func (s *ReferensiService) Poli(ctx context.Context, query string) ([]ReferensiPoli, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	path := fmt.Sprintf("referensi/poli/%s", query)
	var resp struct {
		Poli []ReferensiPoli `json:"poli"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Poli, nil
}

// Faskes searches health facilities. jenis: "1" (FKTP/Puskesmas/Klinik), "2" (RS/Faskes Rujukan).
func (s *ReferensiService) Faskes(ctx context.Context, query, jenis string) ([]ReferensiFaskes, error) {
	if strings.TrimSpace(query) == "" || strings.TrimSpace(jenis) == "" {
		return nil, fmt.Errorf("query and jenis are required")
	}

	path := fmt.Sprintf("referensi/faskes/%s/%s", query, jenis)
	var resp struct {
		Faskes []ReferensiFaskes `json:"faskes"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Faskes, nil
}

// DokterDPJP searches DPJP / specialist doctors by service type (1: Inap, 2: Jalan), date, and specialist code.
func (s *ReferensiService) DokterDPJP(ctx context.Context, jnsPelayanan, tglPelayanan, kodeSpesialis string) ([]ReferensiDokter, error) {
	if strings.TrimSpace(jnsPelayanan) == "" || strings.TrimSpace(tglPelayanan) == "" || strings.TrimSpace(kodeSpesialis) == "" {
		return nil, fmt.Errorf("jnsPelayanan, tglPelayanan, and kodeSpesialis are required")
	}

	path := fmt.Sprintf("referensi/dokter/pelayanan/%s/tglPelayanan/%s/Spesialis/%s", jnsPelayanan, tglPelayanan, kodeSpesialis)
	var resp struct {
		List []ReferensiDokter `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Propinsi lists all provinces.
func (s *ReferensiService) Propinsi(ctx context.Context) ([]ReferensiWilayah, error) {
	var resp struct {
		List []ReferensiWilayah `json:"list"`
	}

	_, err := s.http.Get(ctx, "referensi/propinsi", &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Dati2 lists all regencies/cities in a province.
func (s *ReferensiService) Dati2(ctx context.Context, kodePropinsi string) ([]ReferensiWilayah, error) {
	if strings.TrimSpace(kodePropinsi) == "" {
		return nil, fmt.Errorf("kodePropinsi cannot be empty")
	}

	path := fmt.Sprintf("referensi/dati2/propinsi/%s", kodePropinsi)
	var resp struct {
		List []ReferensiWilayah `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Kecamatan lists all subdistricts in a regency/city.
func (s *ReferensiService) Kecamatan(ctx context.Context, kodeDati2 string) ([]ReferensiWilayah, error) {
	if strings.TrimSpace(kodeDati2) == "" {
		return nil, fmt.Errorf("kodeDati2 cannot be empty")
	}

	path := fmt.Sprintf("referensi/kecamatan/kabupaten/%s", kodeDati2)
	var resp struct {
		List []ReferensiWilayah `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// RuangRawat lists inpatient wards.
func (s *ReferensiService) RuangRawat(ctx context.Context) ([]ReferensiRuangRawat, error) {
	var resp struct {
		RuangRawat []ReferensiRuangRawat `json:"ruangrawat"`
	}

	_, err := s.http.Get(ctx, "referensi/ruangrawat", &resp)
	if err != nil {
		return nil, err
	}

	return resp.RuangRawat, nil
}

// KelasRawat lists room class categories.
func (s *ReferensiService) KelasRawat(ctx context.Context) ([]ReferensiKelasRawat, error) {
	var resp struct {
		KelasRawat []ReferensiKelasRawat `json:"kelasrawat"`
	}

	_, err := s.http.Get(ctx, "referensi/kelasrawat", &resp)
	if err != nil {
		return nil, err
	}

	return resp.KelasRawat, nil
}

// CaraKeluar lists patient discharge categories.
func (s *ReferensiService) CaraKeluar(ctx context.Context) ([]ReferensiCaraKeluar, error) {
	var resp struct {
		CaraKeluar []ReferensiCaraKeluar `json:"caraKeluar"`
	}

	_, err := s.http.Get(ctx, "referensi/carakeluar", &resp)
	if err != nil {
		return nil, err
	}

	return resp.CaraKeluar, nil
}

// PascaPulang lists post-discharge follow-up categories.
func (s *ReferensiService) PascaPulang(ctx context.Context) ([]ReferensiPascaPulang, error) {
	var resp struct {
		CaraKeluar []ReferensiPascaPulang `json:"caraKeluar"`
	}

	_, err := s.http.Get(ctx, "referensi/pascapulang", &resp)
	if err != nil {
		return nil, err
	}

	return resp.CaraKeluar, nil
}
