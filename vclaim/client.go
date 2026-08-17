package vclaim

import "github.com/Tnembull/bpjs-go/internal/http"

// Client is the VClaim service client.
type Client struct {
	Peserta    *PesertaService
	Rujukan    *RujukanService
	SEP        *SEPService
	Monitoring *MonitoringService
	Referensi  *ReferensiService
}

// New creates a new VClaim Client instance.
func New(httpClient *http.Client) *Client {
	return &Client{
		Peserta:    NewPesertaService(httpClient),
		Rujukan:    NewRujukanService(httpClient),
		SEP:        NewSEPService(httpClient),
		Monitoring: NewMonitoringService(httpClient),
		Referensi:  NewReferensiService(httpClient),
	}
}
