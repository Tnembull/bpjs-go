package antrean

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// PendaftaranService handles appointment booking & cancellations in Antrean RS.
type PendaftaranService struct {
	http *http.Client
}

// NewPendaftaranService creates a new PendaftaranService.
func NewPendaftaranService(httpClient *http.Client) *PendaftaranService {
	return &PendaftaranService{http: httpClient}
}

// Booking creates an appointment reservation in BPJS Antrean.
func (s *PendaftaranService) Booking(ctx context.Context, req BookingRequest) (*BookingResponse, error) {
	if strings.TrimSpace(req.KodeBooking) == "" {
		return nil, fmt.Errorf("kodebooking is required")
	}

	var resp BookingResponse
	_, err := s.http.Post(ctx, "antrean/add", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Batal cancels an appointment reservation.
func (s *PendaftaranService) Batal(ctx context.Context, req BatalAntreanRequest) error {
	if strings.TrimSpace(req.KodeBooking) == "" {
		return fmt.Errorf("kodebooking is required")
	}

	_, err := s.http.Post(ctx, "antrean/batal", req, nil)
	return err
}
