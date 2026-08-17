package pcare

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// PelayananService handles medical encounters and procedures in PCare.
type PelayananService struct {
	http *http.Client
}

// NewPelayananService creates a new PelayananService.
func NewPelayananService(httpClient *http.Client) *PelayananService {
	return &PelayananService{http: httpClient}
}

// Add submits a medical encounter record.
func (s *PelayananService) Add(ctx context.Context, req PelayananRequest) (*PelayananResponse, error) {
	if strings.TrimSpace(req.NoKartu) == "" {
		return nil, fmt.Errorf("noKartu is required")
	}

	var resp PelayananResponse
	_, err := s.http.Post(ctx, "pelayanan", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Update modifies an existing medical encounter record.
func (s *PelayananService) Update(ctx context.Context, req PelayananRequest) (*PelayananResponse, error) {
	if strings.TrimSpace(req.NoKunjungan) == "" {
		return nil, fmt.Errorf("noKunjungan is required")
	}

	var resp PelayananResponse
	_, err := s.http.Put(ctx, "pelayanan", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Delete removes a medical encounter by visit number.
func (s *PelayananService) Delete(ctx context.Context, noKunjungan string) error {
	if strings.TrimSpace(noKunjungan) == "" {
		return fmt.Errorf("noKunjungan is required")
	}

	path := fmt.Sprintf("pelayanan/%s", noKunjungan)
	_, err := s.http.Delete(ctx, path, nil, nil)
	return err
}

// ByNoKunjungan retrieves encounter details by visit number.
func (s *PelayananService) ByNoKunjungan(ctx context.Context, noKunjungan string) (*PelayananRequest, error) {
	if strings.TrimSpace(noKunjungan) == "" {
		return nil, fmt.Errorf("noKunjungan is required")
	}

	path := fmt.Sprintf("pelayanan/kunjungan/%s", noKunjungan)
	var resp PelayananRequest
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
