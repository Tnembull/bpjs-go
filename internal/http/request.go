package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/Tnembull/bpjs-go/internal/crypto"
	"github.com/Tnembull/bpjs-go/internal/middleware"
)

// RequestConfig holds parameters needed to build an authenticated BPJS HTTP request.
type RequestConfig struct {
	BaseURL     string
	Path        string
	Method      string
	Body        any
	ConsumerID  string
	SecretKey   string
	UserKey     string
	Signer      crypto.Signer
	Clock       crypto.Clock
	UserAgent   string
	ContentType string
}

// BuildRequest constructs an http.Request injected with all mandatory BPJS headers and context.
func BuildRequest(ctx context.Context, cfg RequestConfig) (*http.Request, string, error) {
	if cfg.Clock == nil {
		cfg.Clock = crypto.NewRealClock()
	}
	if cfg.Signer == nil {
		cfg.Signer = crypto.NewHMACSigner()
	}

	fullURL, err := buildFullURL(cfg.BaseURL, cfg.Path)
	if err != nil {
		return nil, "", fmt.Errorf("build url: %w", err)
	}

	var bodyReader io.Reader
	if cfg.Body != nil {
		switch v := cfg.Body.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		case io.Reader:
			bodyReader = v
		default:
			jsonData, err := json.Marshal(cfg.Body)
			if err != nil {
				return nil, "", fmt.Errorf("marshal request body: %w", err)
			}
			bodyReader = bytes.NewReader(jsonData)
		}
	}

	req, err := http.NewRequestWithContext(ctx, cfg.Method, fullURL, bodyReader)
	if err != nil {
		return nil, "", fmt.Errorf("create http request: %w", err)
	}

	timestamp := cfg.Clock.Timestamp()
	signature, err := cfg.Signer.Sign(cfg.ConsumerID, timestamp, cfg.SecretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate signature: %w", err)
	}

	contentType := cfg.ContentType
	if contentType == "" {
		if cfg.Method == http.MethodPost || cfg.Method == http.MethodPut {
			contentType = "application/x-www-form-urlencoded"
		} else {
			contentType = "application/json"
		}
	}

	reqID := middleware.RequestIDFromContext(ctx)

	// Inject BPJS headers
	req.Header.Set("X-cons-id", cfg.ConsumerID)
	req.Header.Set("X-timestamp", timestamp)
	req.Header.Set("X-signature", signature)
	req.Header.Set("user_key", cfg.UserKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", reqID)

	if cfg.UserAgent != "" {
		req.Header.Set("User-Agent", cfg.UserAgent)
	}

	return req, timestamp, nil
}

func buildFullURL(baseURL, targetPath string) (string, error) {
	if strings.HasPrefix(targetPath, "http://") || strings.HasPrefix(targetPath, "https://") {
		return targetPath, nil
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	u.Path = path.Join(u.Path, targetPath)
	return u.String(), nil
}
