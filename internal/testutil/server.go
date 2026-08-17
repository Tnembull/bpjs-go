package testutil

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tnembull/bpjs-go/internal/crypto"
)

// MockServer provides a simulated BPJS API server for unit and integration tests.
type MockServer struct {
	*httptest.Server
	ConsumerID string
	SecretKey  string
	UserKey    string
	Signer     crypto.Signer
}

// NewMockServer creates and starts a new MockServer with provided credentials.
func NewMockServer(t *testing.T, consID, secretKey, userKey string, handler http.HandlerFunc) *MockServer {
	ms := &MockServer{
		ConsumerID: consID,
		SecretKey:  secretKey,
		UserKey:    userKey,
		Signer:     crypto.NewHMACSigner(),
	}

	ms.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify required headers
		if r.Header.Get("X-cons-id") != consID {
			WriteErrorResponse(w, http.StatusUnauthorized, "401", "Invalid Cons ID")
			return
		}
		if r.Header.Get("user_key") != userKey {
			WriteErrorResponse(w, http.StatusUnauthorized, "401", "Invalid User Key")
			return
		}

		timestamp := r.Header.Get("X-timestamp")
		sig := r.Header.Get("X-signature")
		expectedSig, _ := ms.Signer.Sign(consID, timestamp, secretKey)
		if sig != expectedSig {
			WriteErrorResponse(w, http.StatusUnauthorized, "401", "Signature Mismatch")
			return
		}

		handler(w, r)
	}))

	t.Cleanup(func() {
		ms.Close()
	})

	return ms
}

// WriteEncryptedResponse writes an encrypted and compressed JSON payload in the standard BPJS envelope.
func WriteEncryptedResponse(w http.ResponseWriter, consID, secretKey, timestamp, jsonPayload string) {
	compressed := crypto.CompressToEncodedURIComponent(jsonPayload)
	key, iv := crypto.DeriveKeyAndIV(consID, secretKey, timestamp)
	cipherTextB64, err := crypto.Encrypt([]byte(compressed), key, iv)
	if err != nil {
		http.Error(w, fmt.Sprintf("encrypt failed: %v", err), http.StatusInternalServerError)
		return
	}

	resp := map[string]any{
		"metaData": map[string]any{
			"code":    "200",
			"message": "Sukses",
		},
		"response": cipherTextB64,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// WriteErrorResponse writes a standard BPJS error response envelope.
func WriteErrorResponse(w http.ResponseWriter, httpStatus int, code, message string) {
	resp := map[string]any{
		"metaData": map[string]any{
			"code":    code,
			"message": message,
		},
		"response": nil,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(resp)
}
