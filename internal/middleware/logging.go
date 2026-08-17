package middleware

import (
	"net/http"
	"time"
)

// Loggable is an interface representing any logger compatible with the SDK.
type Loggable interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// SensitiveHeaders lists HTTP headers that MUST NEVER be logged.
var SensitiveHeaders = map[string]bool{
	"user_key":      true,
	"x-signature":   true,
	"x-cons-id":     true,
	"x-user-key":    true,
	"authorization": true,
}

// LogRequest logs safe details of an outgoing HTTP request.
func LogRequest(logger Loggable, req *http.Request, reqID string) {
	if logger == nil {
		return
	}
	logger.Debug("bpjs request started",
		"request_id", reqID,
		"method", req.Method,
		"url", req.URL.String(),
	)
}

// LogResponse logs safe details of an incoming HTTP response.
func LogResponse(logger Loggable, reqID string, statusCode int, duration time.Duration, err error) {
	if logger == nil {
		return
	}
	if err != nil {
		logger.Error("bpjs request failed",
			"request_id", reqID,
			"status_code", statusCode,
			"duration_ms", duration.Milliseconds(),
			"error", err.Error(),
		)
		return
	}
	logger.Debug("bpjs request completed",
		"request_id", reqID,
		"status_code", statusCode,
		"duration_ms", duration.Milliseconds(),
	)
}
