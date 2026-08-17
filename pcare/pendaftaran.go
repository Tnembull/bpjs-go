package pcare

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// PendaftaranService handles PCare patient registration.
type PendaftaranService struct {
	http *http.Client
}

// NewPendaftaranService creates a new PendaftaranService.
func NewPendaftaranService(httpClient *http.Client) *PendaftaranService {
	return &PendaftaranService{http: httpClient}
}

// Add creates a new patient registration in PCare.
func (s *PendaftaranService) Add(ctx context.Context, req PendaftaranRequest) (*PendaftaranResponse, error) {
	if strings.TrimSpace(req.NoKartu) == "" || strings.TrimSpace(req.KdPoli) == "" {
		return nil, fmt.Errorf("noKartu and kdPoli are required")
	}

	var resp PendaftaranResponse
	_, err := s.http.Post(ctx, "pendaftaran", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Delete cancels a patient registration.
func (s *PendaftaranService) Delete(ctx context.Context, noUrut, noKartu, tglDaftar, kdPoli string) error {
	if strings.TrimSpace(noUrut) == "" {
		return fmt.Errorf("noUrut is required")
	}

	path := fmt.Sprintf("pendaftaran/peserta/%s/tglDaftar/%s/noUrut/%s/kdPoli/%s", noKartu, tglDaftar, noUrut, kdPoli)
	_, err := s.http.Delete(ctx, path, nil, nil)
	return err
}

// ByNoUrut gets registration details by registration queue number.
func (s *PendaftaranService) ByNoUrut(ctx context.Context, noUrut, tglDaftar string) (*PendaftaranRequest, error) {
	path := fmt.Sprintf("pendaftaran/noUrut/%s/tglDaftar/%s", noUrut, tglDaftar)
	var resp PendaftaranRequest
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
