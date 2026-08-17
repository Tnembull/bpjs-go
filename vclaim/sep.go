package vclaim

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/http"
)

// SEPService handles Surat Eligibilitas Peserta (SEP) operations.
type SEPService struct {
	http *http.Client
}

// NewSEPService creates a new SEPService.
func NewSEPService(httpClient *http.Client) *SEPService {
	return &SEPService{http: httpClient}
}

// Create generates a new SEP (VClaim 2.0).
func (s *SEPService) Create(ctx context.Context, req SEPRequest) (*SEPResponse, error) {
	if strings.TrimSpace(req.NoKartu) == "" {
		return nil, fmt.Errorf("noKartu is required")
	}

	payload := map[string]any{
		"request": map[string]any{
			"t_sep": req,
		},
	}

	var resp SEPResponse
	_, err := s.http.Post(ctx, "SEP/2.0/insert", payload, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Update modifies an existing SEP (VClaim 2.0).
func (s *SEPService) Update(ctx context.Context, req SEPUpdateRequest) (*SEPResponse, error) {
	if strings.TrimSpace(req.NoSep) == "" {
		return nil, fmt.Errorf("noSep is required")
	}

	payload := map[string]any{
		"request": map[string]any{
			"t_sep": req,
		},
	}

	var resp SEPResponse
	_, err := s.http.Put(ctx, "SEP/2.0/update", payload, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Delete removes an existing SEP.
func (s *SEPService) Delete(ctx context.Context, req SEPDeleteRequest) error {
	if strings.TrimSpace(req.NoSep) == "" {
		return fmt.Errorf("noSep is required")
	}

	payload := map[string]any{
		"request": map[string]any{
			"t_sep": req,
		},
	}

	_, err := s.http.Delete(ctx, "SEP/2.0/delete", payload, nil)
	return err
}

// Detail retrieves the details of a specific SEP by noSep.
func (s *SEPService) Detail(ctx context.Context, noSEP string) (*SEPResponse, error) {
	if strings.TrimSpace(noSEP) == "" {
		return nil, fmt.Errorf("noSEP cannot be empty")
	}

	path := fmt.Sprintf("SEP/%s", noSEP)
	var resp SEPResponse
	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// SuplesiJasaRaharja searches potential Jasa Raharja suplesi SEPs.
func (s *SEPService) SuplesiJasaRaharja(ctx context.Context, noKartu, tglPelayanan string) ([]SepDetail, error) {
	if strings.TrimSpace(noKartu) == "" || strings.TrimSpace(tglPelayanan) == "" {
		return nil, fmt.Errorf("noKartu and tglPelayanan are required")
	}

	path := fmt.Sprintf("sep/JasaRaharja/Suplesi/%s/tglPelayanan/%s", noKartu, tglPelayanan)
	var resp struct {
		Jaminan []SepDetail `json:"jaminan"`
	}

	_, err := s.http.Get(ctx, path, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Jaminan, nil
}
