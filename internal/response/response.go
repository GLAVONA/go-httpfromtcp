package response

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/glavona/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusCode200 StatusCode = 200
	StatusCode400 StatusCode = 400
	StatusCode500 StatusCode = 500
)

type Headers = headers.Headers

type writerState int
type Writer struct {
	w     io.Writer
	state writerState
}

const (
	writerStateStatusLine writerState = iota
	writerStateHeaders
	writerStateBody
)

const crlf = "\r\n"

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		w:     w,
		state: writerStateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != writerStateStatusLine {
		return errors.New("cannot write status line: already written")
	}

	err := WriteStatusLine(w.w, statusCode)
	if err != nil {
		return err
	}

	w.state = writerStateHeaders
	return nil
}

func (w *Writer) WriteHeaders(headers Headers) error {
	if w.state != writerStateHeaders {
		if w.state == writerStateStatusLine {
			return errors.New("cannot write headers: must write status line first")
		}
		return errors.New("cannot write headers: already written")
	}

	err := WriteHeaders(w.w, headers)
	if err != nil {
		return err
	}

	w.state = writerStateBody
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != writerStateBody {
		if w.state == writerStateStatusLine {
			return 0, errors.New("cannot write body: must write status line first")
		}
		if w.state == writerStateHeaders {
			return 0, errors.New("cannot write body: must write headers first")
		}
	}

	return w.w.Write(p)
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	var reasonPhrase string
	switch statusCode {
	case StatusCode200:
		reasonPhrase = "OK"
	case StatusCode400:
		reasonPhrase = "Bad Request"
	case StatusCode500:
		reasonPhrase = "Internal Server Error"
	default:
		reasonPhrase = ""
	}

	_, err := fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", statusCode, reasonPhrase)
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")

	return h
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, val := range headers {
		_, err := fmt.Fprintf(w, "%s: %s\r\n", key, val)
		if err != nil {
			return err
		}
	}

	// Write the blank line that separates headers from body
	_, err := fmt.Fprint(w, "\r\n")
	return err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != writerStateBody {
		if w.state == writerStateStatusLine {
			return 0, errors.New("cannot write chunked body: must write status line first")
		}
		return 0, errors.New("cannot write chunked body: must write headers first")
	}

	_, err := fmt.Fprintf(w.w, "%x"+crlf, len(p))
	if err != nil {
		return 0, err
	}

	n, err := w.w.Write(p)
	if err != nil {
		return n, err
	}

	_, err = w.w.Write([]byte(crlf))
	if err != nil {
		return n, err
	}

	return n, nil
}
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != writerStateBody {
		if w.state == writerStateStatusLine {
			return 0, errors.New("cannot write chunked body done: must write status line first")
		}
		return 0, errors.New("cannot write chunked body done: must write headers first")
	}

	n, err := w.w.Write([]byte("0" + crlf + crlf))
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.state != writerStateBody {
		return errors.New("cannot write trailers: must be in body state")
	}

	_, err := w.w.Write([]byte("0" + crlf))
	if err != nil {
		return err
	}

	for key, val := range h {
		_, err := fmt.Fprintf(w.w, "%s: %s\r\n", key, val)
		if err != nil {
			return err
		}
	}

	_, err = w.w.Write([]byte(crlf))
	return err
}
