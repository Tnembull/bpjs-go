package pcare

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// ReferensiService handles PCare reference queries.
type ReferensiService struct {
	http *http.Client
}

// NewReferensiService creates a new ReferensiService.
func NewReferensiService(httpClient *http.Client) *ReferensiService {
	return &ReferensiService{http: httpClient}
}

// Diagnosa searches ICD-10 diagnosis in PCare.
func (s *ReferensiService) Diagnosa(ctx context.Context, query string, start, limit int) ([]ReferensiDiagnosa, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	path := fmt.Sprintf("diagnosa/%s/%d/%d", query, start, limit)
	var resp struct {
		List []ReferensiDiagnosa `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Poli lists clinics available in PCare.
func (s *ReferensiService) Poli(ctx context.Context, start, limit int) ([]ReferensiPoli, error) {
	path := fmt.Sprintf("poli/fktp/%d/%d", start, limit)
	var resp struct {
		List []ReferensiPoli `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Dokter lists doctors registered in PCare.
func (s *ReferensiService) Dokter(ctx context.Context) ([]ReferensiDokter, error) {
	path := "dokter/1/100"
	var resp struct {
		List []ReferensiDokter `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Tindakan searches procedures in PCare.
func (s *ReferensiService) Tindakan(ctx context.Context, kdTkp string, start, limit int) ([]ReferensiTindakan, error) {
	path := fmt.Sprintf("tindakan/kdTkp/%s/%d/%d", kdTkp, start, limit)
	var resp struct {
		List []ReferensiTindakan `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}
