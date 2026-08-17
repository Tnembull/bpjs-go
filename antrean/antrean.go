package antrean

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// AntreanService handles queue status queries.
type AntreanService struct {
	http *http.Client
}

// NewAntreanService creates a new AntreanService.
func NewAntreanService(httpClient *http.Client) *AntreanService {
	return &AntreanService{http: httpClient}
}

// Status retrieves real-time queue status for a polyclinic doctor.
func (s *AntreanService) Status(ctx context.Context, kodePoli, kodeDokter, tanggalPeriksa, jamPraktek string) (*StatusAntrean, error) {
	if strings.TrimSpace(kodePoli) == "" || strings.TrimSpace(kodeDokter) == "" || strings.TrimSpace(tanggalPeriksa) == "" {
		return nil, fmt.Errorf("kodePoli, kodeDokter, and tanggalPeriksa are required")
	}

	path := fmt.Sprintf("antrean/status/%s/%s/%s/%s", kodePoli, kodeDokter, tanggalPeriksa, jamPraktek)
	var resp StatusAntrean
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Sisa retrieves remaining queue count by booking code.
func (s *AntreanService) Sisa(ctx context.Context, kodeBooking string) (*StatusAntrean, error) {
	if strings.TrimSpace(kodeBooking) == "" {
		return nil, fmt.Errorf("kodeBooking is required")
	}

	path := fmt.Sprintf("antrean/pendaftaran/kdkunjungan/%s", kodeBooking)
	var resp StatusAntrean
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
