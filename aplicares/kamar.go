package aplicares

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// KamarService handles hospital bed availability (Aplicares).
type KamarService struct {
	http *http.Client
}

// NewKamarService creates a new KamarService.
func NewKamarService(httpClient *http.Client) *KamarService {
	return &KamarService{http: httpClient}
}

// List retrieves available rooms and beds for the healthcare provider.
func (s *KamarService) List(ctx context.Context, kodePPK string, start, limit int) ([]Kamar, error) {
	if strings.TrimSpace(kodePPK) == "" {
		return nil, fmt.Errorf("kodePPK is required")
	}

	path := fmt.Sprintf("rest/kamar/read/%s/%d/%d", kodePPK, start, limit)
	var resp struct {
		List []Kamar `json:"list"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}

// Create registers a new room / bed capacity.
func (s *KamarService) Create(ctx context.Context, kodePPK string, req KamarRequest) error {
	if strings.TrimSpace(kodePPK) == "" {
		return fmt.Errorf("kodePPK is required")
	}

	path := fmt.Sprintf("rest/kamar/create/%s", kodePPK)
	_, err := s.http.Post(ctx, path, req, nil)
	return err
}

// Update modifies bed availability.
func (s *KamarService) Update(ctx context.Context, kodePPK string, req KamarRequest) error {
	if strings.TrimSpace(kodePPK) == "" {
		return fmt.Errorf("kodePPK is required")
	}

	path := fmt.Sprintf("rest/kamar/update/%s", kodePPK)
	_, err := s.http.Post(ctx, path, req, nil)
	return err
}

// Delete removes a room from Aplicares.
func (s *KamarService) Delete(ctx context.Context, kodePPK string, req KamarDeleteRequest) error {
	if strings.TrimSpace(kodePPK) == "" {
		return fmt.Errorf("kodePPK is required")
	}

	path := fmt.Sprintf("rest/kamar/delete/%s", kodePPK)
	_, err := s.http.Post(ctx, path, req, nil)
	return err
}

// Referensi retrieves room class reference lists.
func (s *KamarService) Referensi(ctx context.Context) ([]ReferensiKamar, error) {
	var resp struct {
		List []ReferensiKamar `json:"list"`
	}

	_, err := s.http.Get(ctx, "rest/ref/kelas", &resp)
	if err != nil {
		return nil, err
	}

	return resp.List, nil
}
