package antrean

import "github.com/Tnembull/bpjs-go/internal/http"

// Client is the Antrean RS service client.
type Client struct {
	Pendaftaran *PendaftaranService
	Antrean     *AntreanService
	Waktu       *WaktuService
}

// New creates a new Antrean Client instance.
func New(httpClient *http.Client) *Client {
	return &Client{
		Pendaftaran: NewPendaftaranService(httpClient),
		Antrean:     NewAntreanService(httpClient),
		Waktu:       NewWaktuService(httpClient),
	}
}
