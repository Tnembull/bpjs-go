package common

import "encoding/json"

// Response represents a standard typed BPJS envelope response.
type Response[T any] struct {
	MetaData MetaData `json:"metaData"`
	Response T        `json:"response"`
}

// RawResponse represents an raw BPJS envelope before decryption or specialized parsing.
type RawResponse struct {
	MetaData MetaData        `json:"metaData"`
	Response json.RawMessage `json:"response"`
}

// EncryptedResponse represents the raw encrypted string in response envelope.
type EncryptedResponse struct {
	MetaData MetaData `json:"metaData"`
	Response string   `json:"response"`
}
