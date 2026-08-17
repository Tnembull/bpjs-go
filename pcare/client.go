package pcare

import "github.com/Tnembull/bpjs-go/internal/http"

// Client is the PCare (Primary Care) service client.
type Client struct {
	Peserta     *PesertaService
	Pendaftaran *PendaftaranService
	Pelayanan   *PelayananService
	Referensi   *ReferensiService
}

// New creates a new PCare Client instance.
func New(httpClient *http.Client) *Client {
	return &Client{
		Peserta:     NewPesertaService(httpClient),
		Pendaftaran: NewPendaftaranService(httpClient),
		Pelayanan:   NewPelayananService(httpClient),
		Referensi:   NewReferensiService(httpClient),
	}
}
