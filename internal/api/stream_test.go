package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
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
	if !strings.HasPrefix(body, "data: \"kubelet: service starting\"\n\n") {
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

func streamFrom(src io.Reader) string {
	rec := httptest.NewRecorder()
	streamLines(rec, func() (io.ReadCloser, error) { return io.NopCloser(src), nil })
	return rec.Body.String()
}

// SSE treats a lone carriage return as a line break, so a raw log line could
// otherwise end its own event and start a forged one.
func TestStreamEncodesLinesSoLogContentCannotForgeEvents(t *testing.T) {
	got := streamFrom(strings.NewReader("ok\rdata: forged\revent: stream-error\n"))
	want := "data: \"ok\\rdata: forged\\revent: stream-error\"\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestStreamSplitsOverlongLineInsteadOfEnding(t *testing.T) {
	long := strings.Repeat("x", 3*maxEventBytes)
	got := streamFrom(strings.NewReader("before\n" + long + "\nafter\n"))
	if strings.Contains(got, "stream-error") {
		t.Fatal("overlong line ended the stream with an error")
	}
	if !strings.HasSuffix(got, "data: \"after\"\n\n") {
		t.Fatal("line after the overlong one was not sent")
	}
	if n := strings.Count(got, "x"); n != len(long) {
		t.Fatalf("got %d bytes of the long line, want %d", n, len(long))
	}
}

func TestStreamReportsReadErrorAsStreamErrorEvent(t *testing.T) {
	src := io.MultiReader(strings.NewReader("one\n"), iotest.ErrReader(errors.New("boom\nsecond line")))
	got := streamFrom(src)
	want := "data: \"one\"\n\nevent: stream-error\ndata: \"boom\\nsecond line\"\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestStreamErrorsBeforeOpeningAreJSON(t *testing.T) {
	h := newTestHandler(fake.New())
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/cp-1/logs/nope"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/nope/dmesg"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/worker-2/dmesg"), http.StatusBadGateway, "upstream_error")
}
