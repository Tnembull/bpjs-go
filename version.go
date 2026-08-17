package bpjs

import "fmt"

const (
	// Version is the current version of the BPJS Go SDK.
	Version = "0.1.0"
	// SDKName is the name identifier of the SDK.
	SDKName = "bpjs-go"
)

// UserAgent returns the standard User-Agent header value for SDK HTTP requests.
func UserAgent() string {
	return fmt.Sprintf("%s/%s", SDKName, Version)
}
