package aplicares

import "github.com/Tnembull/bpjs-go/internal/http"

// Client is the Aplicares (Bed Management) service client.
type Client struct {
	Kamar *KamarService
}

// New creates a new Aplicares Client instance.
func New(httpClient *http.Client) *Client {
	return &Client{
		Kamar: NewKamarService(httpClient),
	}
}
