package antrean

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// WaktuService handles queue timestamp updates (Task IDs 1-7).
type WaktuService struct {
	http *http.Client
}

// NewWaktuService creates a new WaktuService.
func NewWaktuService(httpClient *http.Client) *WaktuService {
	return &WaktuService{http: httpClient}
}

// Update submits a timestamp update for a specific task ID (1 through 7).
func (s *WaktuService) Update(ctx context.Context, req UpdateWaktuRequest) error {
	if strings.TrimSpace(req.KodeBooking) == "" {
		return fmt.Errorf("kodebooking is required")
	}
	if req.TaskID < 1 || req.TaskID > 7 {
		return fmt.Errorf("taskid must be between 1 and 7")
	}

	_, err := s.http.Post(ctx, "antrean/updatewaktu", req, nil)
	return err
}
