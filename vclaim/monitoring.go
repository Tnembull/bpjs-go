package vclaim

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// MonitoringService handles VClaim monitoring queries.
type MonitoringService struct {
	http *http.Client
}

// NewMonitoringService creates a new MonitoringService.
func NewMonitoringService(httpClient *http.Client) *MonitoringService {
	return &MonitoringService{http: httpClient}
}

// DataKunjungan retrieves visit data on a specific SEP date.
// jnsPelayanan: "1" for Rawat Inap, "2" for Rawat Jalan.
func (s *MonitoringService) DataKunjungan(ctx context.Context, tglSEP, jnsPelayanan string) ([]MonitoringKunjungan, error) {
	if strings.TrimSpace(tglSEP) == "" || strings.TrimSpace(jnsPelayanan) == "" {
		return nil, fmt.Errorf("tglSEP and jnsPelayanan are required")
	}

	path := fmt.Sprintf("monitoring/Kunjungan/Tanggal/%s/JnsPelayanan/%s", tglSEP, jnsPelayanan)
	var resp struct {
		Sep []MonitoringKunjungan `json:"sep"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Sep, nil
}

// DataKlaim retrieves claim data on a specific discharge date.
// jnsPelayanan: "1" (Inap), "2" (Jalan).
// statusKlaim: "1" (Proses Verifikasi), "2" (Pending Verifikasi), "3" (Klaim Disetujui).
func (s *MonitoringService) DataKlaim(ctx context.Context, tglPulang, jnsPelayanan, statusKlaim string) ([]MonitoringKlaim, error) {
	if strings.TrimSpace(tglPulang) == "" || strings.TrimSpace(jnsPelayanan) == "" || strings.TrimSpace(statusKlaim) == "" {
		return nil, fmt.Errorf("tglPulang, jnsPelayanan, and statusKlaim are required")
	}

	path := fmt.Sprintf("monitoring/Klaim/Tanggal/%s/JnsPelayanan/%s/Status/%s", tglPulang, jnsPelayanan, statusKlaim)
	var resp struct {
		Klaim []MonitoringKlaim `json:"klaim"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Klaim, nil
}

// HistoriPelayanan retrieves service history for a specific BPJS card number over a date range.
func (s *MonitoringService) HistoriPelayanan(ctx context.Context, noKartu, tglMulai, tglAkhir string) ([]MonitoringHistori, error) {
	if strings.TrimSpace(noKartu) == "" || strings.TrimSpace(tglMulai) == "" || strings.TrimSpace(tglAkhir) == "" {
		return nil, fmt.Errorf("noKartu, tglMulai, and tglAkhir are required")
	}

	path := fmt.Sprintf("monitoring/HistoriPelayanan/NoKartu/%s/tglMulai/%s/tglAkhir/%s", noKartu, tglMulai, tglAkhir)
	var resp struct {
		Histori []MonitoringHistori `json:"histori"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Histori, nil
}
