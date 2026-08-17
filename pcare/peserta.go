package pcare

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// PesertaService handles PCare participant operations.
type PesertaService struct {
	http *http.Client
}

// NewPesertaService creates a new PesertaService.
func NewPesertaService(httpClient *http.Client) *PesertaService {
	return &PesertaService{http: httpClient}
}

// ByNIK searches PCare participant details by NIK.
func (s *PesertaService) ByNIK(ctx context.Context, nik string) (*PesertaResponse, error) {
	if strings.TrimSpace(nik) == "" {
		return nil, fmt.Errorf("nik cannot be empty")
	}

	path := fmt.Sprintf("peserta/nik/%s", nik)
	var resp PesertaResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// ByNoKartu searches PCare participant details by BPJS card number.
func (s *PesertaService) ByNoKartu(ctx context.Context, noKartu string) (*PesertaResponse, error) {
	if strings.TrimSpace(noKartu) == "" {
		return nil, fmt.Errorf("noKartu cannot be empty")
	}

	path := fmt.Sprintf("peserta/%s", noKartu)
	var resp PesertaResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
