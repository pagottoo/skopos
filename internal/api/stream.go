package api

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
)

// streamLines sends each line read from the source as one Server-Sent Event,
// until the source ends or the client disconnects.
//
// open must use the request context, so that a client disconnect closes the
// source. If open fails, nothing has been sent yet and the error is returned
// as normal JSON. After that, a read error is reported as an "error" event,
// because the status code has already gone out.
func streamLines(w http.ResponseWriter, open func() (io.ReadCloser, error)) {
	src, err := open()
	if err != nil {
		writeReaderError(w, err)
		return
	}
	defer src.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher := http.NewResponseController(w)
	_ = flusher.Flush()

	lines := bufio.NewScanner(src)
	lines.Buffer(make([]byte, 64<<10), 1<<20) // allow log lines up to 1 MiB
	for lines.Scan() {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", lines.Text()); err != nil {
			return
		}
		if err := flusher.Flush(); err != nil {
			return
		}
	}
	if err := lines.Err(); err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", err)
		_ = flusher.Flush()
	}
}
