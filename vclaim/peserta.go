package vclaim

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// PesertaService handles BPJS participant (Peserta) operations.
type PesertaService struct {
	http *http.Client
}

// NewPesertaService creates a new PesertaService.
func NewPesertaService(httpClient *http.Client) *PesertaService {
	return &PesertaService{http: httpClient}
}

// ByNIK searches participant details by Indonesian National Identification Number (NIK) and service date (YYYY-MM-DD).
func (s *PesertaService) ByNIK(ctx context.Context, nik, date string) (*PesertaResponse, error) {
	if strings.TrimSpace(nik) == "" {
		return nil, fmt.Errorf("nik cannot be empty")
	}
	if strings.TrimSpace(date) == "" {
		return nil, fmt.Errorf("date cannot be empty")
	}

	path := fmt.Sprintf("Peserta/nik/%s/tglSEP/%s", nik, date)
	var resp PesertaResponse

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// ByNoKartu searches participant details by BPJS Card Number (noKartu) and service date (YYYY-MM-DD).
func (s *PesertaService) ByNoKartu(ctx context.Context, noKartu, date string) (*PesertaResponse, error) {
	if strings.TrimSpace(noKartu) == "" {
		return nil, fmt.Errorf("noKartu cannot be empty")
	}
	if strings.TrimSpace(date) == "" {
		return nil, fmt.Errorf("date cannot be empty")
	}

	path := fmt.Sprintf("Peserta/nokartu/%s/tglSEP/%s", noKartu, date)
	var resp PesertaResponse

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
