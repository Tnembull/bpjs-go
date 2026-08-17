package middleware_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Tnembull/bpjs-go/internal/middleware"
)

type testLogger struct {
	logs []string
}

func (l *testLogger) Debug(msg string, args ...any) {
	l.logs = append(l.logs, msg)
}
func (l *testLogger) Info(msg string, args ...any) {
	l.logs = append(l.logs, msg)
}
func (l *testLogger) Warn(msg string, args ...any) {
	l.logs = append(l.logs, msg)
}
func (l *testLogger) Error(msg string, args ...any) {
	l.logs = append(l.logs, msg)
}

func TestRequestID(t *testing.T) {
	reqID := middleware.GenerateRequestID()
	if len(reqID) != 16 {
		t.Fatalf("expected 16-char hex, got %s", reqID)
	}

	ctx := context.Background()
	extracted := middleware.RequestIDFromContext(ctx)
	if len(extracted) != 16 {
		t.Fatalf("expected generated ID from empty context, got %s", extracted)
	}

	ctxWithID := middleware.WithRequestID(ctx, "custom-request-id")
	if middleware.RequestIDFromContext(ctxWithID) != "custom-request-id" {
		t.Fatalf("expected 'custom-request-id', got %s", middleware.RequestIDFromContext(ctxWithID))
	}
}

func TestLoggingMiddleware(t *testing.T) {
	logger := &testLogger{}
	req, _ := http.NewRequest(http.MethodGet, "https://api.bpjs.go.id/test", nil)

	middleware.LogRequest(logger, req, "req-123")
	middleware.LogResponse(logger, "req-123", http.StatusOK, 100*time.Millisecond, nil)

	if len(logger.logs) != 2 {
		t.Fatalf("expected 2 log entries, got %d", len(logger.logs))
	}
}
