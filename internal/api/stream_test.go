package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos/fake"
)

func getStream(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		req := httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx)
		newTestHandler(fake.New()).ServeHTTP(rec, req)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("stream handler did not return after the request was cancelled")
	}
	return rec
}

func TestLogsStream(t *testing.T) {
	rec := getStream(t, "/api/v1/contexts/demo/nodes/cp-1/logs/kubelet")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	body := rec.Body.String()
	if got := strings.Count(body, "data: "); got != 3 {
		t.Errorf("got %d events, want 3; body %q", got, body)
	}
	if !strings.HasPrefix(body, "data: kubelet: service starting\n\n") {
		t.Errorf("unexpected first event; body %q", body)
	}
	if !rec.Flushed {
		t.Error("events were not flushed")
	}
}

func TestDmesgStream(t *testing.T) {
	rec := getStream(t, "/api/v1/contexts/demo/nodes/cp-1/dmesg")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.Count(rec.Body.String(), "data: "); got != 3 {
		t.Errorf("got %d events, want 3", got)
	}
}

func TestStreamErrorsBeforeOpeningAreJSON(t *testing.T) {
	h := newTestHandler(fake.New())
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/cp-1/logs/nope"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/nope/dmesg"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/worker-2/dmesg"), http.StatusBadGateway, "upstream_error")
}
