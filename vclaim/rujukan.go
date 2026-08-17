package vclaim

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// RujukanService handles referral (Rujukan) operations.
type RujukanService struct {
	http *http.Client
}

// NewRujukanService creates a new RujukanService.
func NewRujukanService(httpClient *http.Client) *RujukanService {
	return &RujukanService{http: httpClient}
}

// ByNoRujukan searches referral details by referral number. Set isRS = true for RS / Faskes 2 referrals.
func (s *RujukanService) ByNoRujukan(ctx context.Context, noRujukan string, isRS bool) (*RujukanResponse, error) {
	if strings.TrimSpace(noRujukan) == "" {
		return nil, fmt.Errorf("noRujukan cannot be empty")
	}

	var path string
	if isRS {
		path = fmt.Sprintf("Rujukan/RS/%s", noRujukan)
	} else {
		path = fmt.Sprintf("Rujukan/%s", noRujukan)
	}

	var resp RujukanResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// ByNoKartu gets the latest referral by BPJS card number. Set isRS = true for RS referrals.
func (s *RujukanService) ByNoKartu(ctx context.Context, noKartu string, isRS bool) (*RujukanResponse, error) {
	if strings.TrimSpace(noKartu) == "" {
		return nil, fmt.Errorf("noKartu cannot be empty")
	}

	var path string
	if isRS {
		path = fmt.Sprintf("Rujukan/RS/Peserta/%s", noKartu)
	} else {
		path = fmt.Sprintf("Rujukan/Peserta/%s", noKartu)
	}

	var resp RujukanResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListByNoKartu gets the list of active referrals for a BPJS card number. Set isRS = true for RS referrals.
func (s *RujukanService) ListByNoKartu(ctx context.Context, noKartu string, isRS bool) (*RujukanListResponse, error) {
	if strings.TrimSpace(noKartu) == "" {
		return nil, fmt.Errorf("noKartu cannot be empty")
	}

	var path string
	if isRS {
		path = fmt.Sprintf("Rujukan/RS/List/Peserta/%s", noKartu)
	} else {
		path = fmt.Sprintf("Rujukan/List/Peserta/%s", noKartu)
	}

	var resp RujukanListResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// JumlahSEP retrieves the number of SEPs issued for a specific referral.
// jnsRujukan: 1 for FKTP, 2 for RS.
func (s *RujukanService) JumlahSEP(ctx context.Context, jnsRujukan int, noRujukan string) (*JumlahSEPResponse, error) {
	if strings.TrimSpace(noRujukan) == "" {
		return nil, fmt.Errorf("noRujukan cannot be empty")
	}

	path := fmt.Sprintf("Rujukan/JumlahSEP/%d/%s", jnsRujukan, noRujukan)
	var resp JumlahSEPResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
