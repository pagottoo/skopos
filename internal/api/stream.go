package api

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// maxEventBytes is the most text sent in one event. A longer line is sent as
// several consecutive events rather than ending the stream.
const maxEventBytes = 64 << 10

// streamLines sends each line read from the source as one Server-Sent Event,
// until the source ends or the client disconnects.
//
// The data of every event is a JSON string. Raw text is never written to the
// stream: SSE treats a lone carriage return as a line break, so a raw log line
// could end its own event and forge another.
//
// open must use the request context, so that a client disconnect closes the
// source. If open fails, nothing has been sent yet and the error is returned
// as normal JSON. After that, a read error is reported as a "stream-error"
// event, because the status code has already gone out. (The name "error" is
// taken by EventSource for connection failures.)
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

	send := func(prefix, text string) error {
		payload, _ := json.Marshal(text) // marshalling a string cannot fail
		if _, err := fmt.Fprintf(w, "%sdata: %s\n\n", prefix, payload); err != nil {
			return err
		}
		return flusher.Flush()
	}

	lines := bufio.NewReaderSize(src, maxEventBytes)
	for {
		// ReadLine returns an overlong line in pieces; each piece is its own event.
		line, _, err := lines.ReadLine()
		if err != nil {
			if err != io.EOF {
				_ = send("event: stream-error\n", err.Error())
			}
			return
		}
		if err := send("", string(line)); err != nil {
			return
		}
	}
}
