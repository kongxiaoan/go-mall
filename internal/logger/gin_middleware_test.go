package logger

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestGinLoggerWritesRequestLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zapcore.DebugLevel)
	oldLog := Log
	Log = zap.New(core)
	defer func() {
		Log = oldLog
	}()

	r := gin.New()
	r.Use(GinLogger())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusAccepted, "pong")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping?source=test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}

	entries := logs.FilterMessage("http_request_completed").All()
	if len(entries) != 1 {
		t.Fatalf("expected one request log, got %d", len(entries))
	}

	fields := entries[0].ContextMap()
	if fields["method"] != http.MethodGet {
		t.Fatalf("expected method %q, got %v", http.MethodGet, fields["method"])
	}
	if fields["path"] != "/ping" {
		t.Fatalf("expected path %q, got %v", "/ping", fields["path"])
	}
	if fields["query"] != "source=test" {
		t.Fatalf("expected query %q, got %v", "source=test", fields["query"])
	}
	if fields["status"] != int64(http.StatusAccepted) {
		t.Fatalf("expected status %d, got %v", http.StatusAccepted, fields["status"])
	}
}

func TestGinRecoveryLogsPanicAndReturnsInternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zapcore.DebugLevel)
	oldLog := Log
	Log = zap.New(core)
	defer func() {
		Log = oldLog
	}()

	r := gin.New()
	r.Use(GinRecovery())
	r.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	entries := logs.FilterMessage("http_request_panic").All()
	if len(entries) != 1 {
		t.Fatalf("expected one panic log, got %d", len(entries))
	}

	fields := entries[0].ContextMap()
	if fields["path"] != "/panic" {
		t.Fatalf("expected path %q, got %v", "/panic", fields["path"])
	}
	if fields["method"] != http.MethodGet {
		t.Fatalf("expected method %q, got %v", http.MethodGet, fields["method"])
	}
}
