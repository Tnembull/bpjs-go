package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Tnembull/bpjs-go/common"
	"github.com/Tnembull/bpjs-go/internal/crypto"
)

// ParseResponse processes the HTTP response, handles error codes, performs decryption/decompression if needed,
// and unmarshals the payload into target.
func ParseResponse(
	resp *http.Response,
	consumerID, secretKey, timestamp, requestID string,
	target any,
) (*common.MetaData, error) {
	if resp == nil {
		return nil, fmt.Errorf("response is nil")
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	// Handle HTTP level error codes (non-2xx)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var raw common.RawResponse
		if jsonErr := json.Unmarshal(bodyBytes, &raw); jsonErr == nil && raw.MetaData.Message != "" {
			return &raw.MetaData, &APIErrorWrapper{
				StatusCode: resp.StatusCode,
				Code:       raw.MetaData.Code,
				Message:    raw.MetaData.Message,
				RequestID:  requestID,
			}
		}
		return nil, &APIErrorWrapper{
			StatusCode: resp.StatusCode,
			Code:       fmt.Sprintf("%d", resp.StatusCode),
			Message:    strings.TrimSpace(string(bodyBytes)),
			RequestID:  requestID,
		}
	}

	// Parse JSON envelope
	var raw common.RawResponse
	if err := json.Unmarshal(bodyBytes, &raw); err != nil {
		return nil, fmt.Errorf("unmarshal envelope: %w (body: %s)", err, string(bodyBytes))
	}

	// If metadata indicates failure from BPJS
	if !raw.MetaData.IsSuccess() && raw.MetaData.Code != "" {
		return &raw.MetaData, &APIErrorWrapper{
			StatusCode: resp.StatusCode,
			Code:       raw.MetaData.Code,
			Message:    raw.MetaData.Message,
			RequestID:  requestID,
		}
	}

	if target == nil {
		return &raw.MetaData, nil
	}

	// Check if the response field is an encrypted string or plain json
	var rawJSONBytes []byte
	responseField := strings.TrimSpace(string(raw.Response))

	if strings.HasPrefix(responseField, "\"") && strings.HasSuffix(responseField, "\"") {
		// Response is a JSON string (encrypted ciphertext)
		var cipherText string
		if err := json.Unmarshal(raw.Response, &cipherText); err != nil {
			return &raw.MetaData, fmt.Errorf("unmarshal ciphertext: %w", err)
		}

		decrypted, err := crypto.DecryptAndDecompress(cipherText, consumerID, secretKey, timestamp)
		if err != nil {
			return &raw.MetaData, fmt.Errorf("decrypt response: %w", err)
		}
		rawJSONBytes = decrypted
	} else if len(raw.Response) > 0 && string(raw.Response) != "null" {
		// Response is already plain JSON object/array
		rawJSONBytes = raw.Response
	}

	if len(rawJSONBytes) > 0 && string(rawJSONBytes) != "null" {
		if err := json.Unmarshal(rawJSONBytes, target); err != nil {
			return &raw.MetaData, fmt.Errorf("unmarshal decrypted payload: %w (payload: %s)", err, string(rawJSONBytes))
		}
	}

	return &raw.MetaData, nil
}

// APIErrorWrapper is internal error representation converted to bpjs.APIError in public client.
type APIErrorWrapper struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
}

func (e *APIErrorWrapper) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("bpjs api error (status=%d, code=%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("bpjs http error (status=%d): %s", e.StatusCode, e.Message)
}
